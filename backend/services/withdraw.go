package services

import (
	"atenea/backend/dto"
	"atenea/backend/utils"
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type StudentWithdrawService struct {
	db *sql.DB
}

func NewWithdrawService(db *sql.DB) *StudentWithdrawService {
	return &StudentWithdrawService{
		db: db,
	}
}

func isValidPDF(data []byte) bool {
	return bytes.HasPrefix(data, []byte("%PDF-"))
}

func parseDBDate(raw string) (time.Time, bool) {
	val := strings.TrimSpace(raw)
	if val == "" {
		return time.Time{}, false
	}

	layouts := []string{
		"2006-01-02",
		"2006-01-02 15:04:05",
		time.RFC3339,
		"02/01/2006",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, val); err == nil {
			return t, true
		}
	}

	return time.Time{}, false
}

// --------------------------------- Operaciones SQL ----------------------------

func withdraw(ctx context.Context, tx *sql.Tx, w dto.Withdraw, student dto.Student) error {
	if !w.PhysicalLetter && !isValidPDF(w.AcceptanceLetter) {
		return errors.New("[Error_Invalid_PDF]: el archivo no tiene cabecera PDF válida (%PDF-) o no se cuenta con un archivo fisico")
	}

	query := `
		INSERT INTO "withdraw" (
			"student_fk",
			"receiving_school",
			"acceptance_letter",
			"physical_letter",
			"reason",
			"efective_date",
			"retention_date"
		) VALUES (?, ?, ?, ?, ?, ?, ?);`

	_, err := tx.ExecContext(
		ctx,
		query,
		student.IDSchool,
		w.ReveiningSchool,
		w.AcceptanceLetter,
		w.PhysicalLetter,
		w.Reason,
		w.EfectiveDate,
		w.RetentionDate,
	)
	if err != nil {
		return fmt.Errorf("[Error_Insert_Withdraw]: %w", err)
	}

	if err := changeStatus(ctx, tx, student, false); err != nil {
		return fmt.Errorf("%w", err)
	}

	if err := utils.UpQuota(ctx, tx, student); err != nil {
		return fmt.Errorf("%w", err)
	}

	return nil
}

func changeStatus(ctx context.Context, tx *sql.Tx, student dto.Student, newState bool) error {
	query := `UPDATE "students" SET "state" = ? WHERE "ID_school" = ?;`

	_, err := tx.ExecContext(ctx, query, newState, student.IDSchool)
	if err != nil {
		return fmt.Errorf("[Err_Update_Student]: %w", err)
	}
	return nil
}

func recoveryStudent(ctx context.Context, tx *sql.Tx, w dto.Withdraw, student dto.Student) error {
	query := `DELETE FROM "withdraw" WHERE "ID" = ?;`

	_, err := tx.ExecContext(ctx, query, w.ID)
	if err != nil {
		return fmt.Errorf("[Err_Delete_Withdraw]: %w", err)
	}

	if err := changeStatus(ctx, tx, student, true); err != nil {
		return fmt.Errorf("%w", err)
	}

	if err := utils.ReduceQuota(ctx, tx, student); err != nil {
		return fmt.Errorf("%w", err)
	}

	return nil
}

// Borra definitivamente el registro de retiro y el alumno asociado.
// Si deleteStudent es false, solo elimina el registro en "withdraw".
func permanentDeleteData(ctx context.Context, tx *sql.Tx, w dto.Withdraw, deleteStudent bool) error {
	if w.ID != 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM "withdraw" WHERE "ID" = ?;`, w.ID); err != nil {
			return fmt.Errorf("[Err_Delete_Withdraw_Permanent]: %w", err)
		}
	} else if w.StudentFK.IDSchool != 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM "withdraw" WHERE "student_fk" = ?;`, w.StudentFK.IDSchool); err != nil {
			return fmt.Errorf("[Err_Delete_Withdraw_By_Student]: %w", err)
		}
	}

	if deleteStudent && w.StudentFK.IDSchool != 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM "students" WHERE "ID_school" = ?;`, w.StudentFK.IDSchool); err != nil {
			return fmt.Errorf("[Err_Delete_Student_Permanent]: %w", err)
		}
	}

	return nil
}

// Busca retiros cuya retention_date (guardada como string) ya venció respecto a cutoff.
func purgeExpiredWithdraws(ctx context.Context, tx *sql.Tx, cutoff time.Time, deleteStudent bool) (int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT "ID", "student_fk", "retention_date" FROM "withdraw";`)
	if err != nil {
		return 0, fmt.Errorf("[Err_Query_Withdraw_Retention]: %w", err)
	}
	defer rows.Close()

	type expiredItem struct {
		id        int64
		studentFK sql.NullInt64
	}

	var expired []expiredItem
	for rows.Next() {
		var (
			id            int64
			studentFK     sql.NullInt64
			retentionDate sql.NullString
		)

		if err := rows.Scan(&id, &studentFK, &retentionDate); err != nil {
			return 0, fmt.Errorf("[Err_Scan_Withdraw_Retention]: %w", err)
		}

		parsed, ok := parseDBDate(retentionDate.String)
		if !ok {
			continue
		}

		// Vencido si la fecha de retención es anterior al día de corte
		if parsed.Before(cutoff) {
			expired = append(expired, expiredItem{
				id:        id,
				studentFK: studentFK,
			})
		}
	}

	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("[Err_Rows_Withdraw_Retention]: %w", err)
	}

	var deletedCount int64
	for _, item := range expired {
		if _, err := tx.ExecContext(ctx, `DELETE FROM "withdraw" WHERE "ID" = ?;`, item.id); err != nil {
			return deletedCount, fmt.Errorf("[Err_Purge_Withdraw]: %w", err)
		}

		if deleteStudent && item.studentFK.Valid && item.studentFK.Int64 != 0 {
			if _, err := tx.ExecContext(ctx, `DELETE FROM "students" WHERE "ID_school" = ?;`, item.studentFK.Int64); err != nil {
				return deletedCount, fmt.Errorf("[Err_Purge_Student]: %w", err)
			}
		}

		deletedCount++
	}

	return deletedCount, nil
}

// -------------------------------- Funciones Principales -------------------------------

func (s *StudentWithdrawService) DeleteStudent(student dto.Student, w dto.Withdraw, physicalLetter bool, pdfLetter []byte) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("[Err_Begin_Tx]: %w", err)
	}
	defer tx.Rollback()

	if !physicalLetter && !isValidPDF(pdfLetter) {
		return false, errors.New("[Error_Invalid_PDF]: el archivo no es un PDF válido")
	}

	w.PhysicalLetter = physicalLetter
	if len(pdfLetter) > 0 {
		w.AcceptanceLetter = pdfLetter
	}

	if err := withdraw(ctx, tx, w, student); err != nil {
		return false, fmt.Errorf("%w", err)
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("[Err_Commit_Tx]: %w", err)
	}

	return true, nil
}

func (s *StudentWithdrawService) RecoveryStudent(student dto.Student, w dto.Withdraw) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("[Err_Begin_Tx]: %w", err)
	}
	defer tx.Rollback()

	if err := recoveryStudent(ctx, tx, w, student); err != nil {
		return false, fmt.Errorf("%w", err)
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("[Err_Commit_Tx]: %w", err)
	}

	return true, nil
}

// Elimina definitivamente los datos del retiro y del alumno
func (s *StudentWithdrawService) DeletePermanently(w dto.Withdraw, deleteStudent bool) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("[Err_Begin_Tx]: %w", err)
	}
	defer tx.Rollback()

	if err := permanentDeleteData(ctx, tx, w, deleteStudent); err != nil {
		return false, fmt.Errorf("%w", err)
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("[Err_Commit_Tx]: %w", err)
	}

	return true, nil
}

// Purga retiros vencidos según retention_date en string
func (s *StudentWithdrawService) PurgeExpiredWithdraws(deleteStudent bool) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("[Err_Begin_Tx]: %w", err)
	}
	defer tx.Rollback()

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	deleted, err := purgeExpiredWithdraws(ctx, tx, today, deleteStudent)
	if err != nil {
		return 0, fmt.Errorf("%w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("[Err_Commit_Tx]: %w", err)
	}

	return deleted, nil
}
