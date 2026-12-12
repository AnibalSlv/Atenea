package services

import (
	"atenea/backend/dto"
	"atenea/backend/utils"
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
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

// --------------------------------- Operaciones SQL ----------------------------
func withdraw(ctx context.Context, tx *sql.Tx, w dto.Withdraw, student dto.Student) error {
	// Exige un PDF Valido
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
		w.StudentFK.IDSchool,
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

	err = changeStatus(ctx, tx, student, false)
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	err = utils.UpQuota(ctx, tx, student)
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	return nil
}

func changeStatus(ctx context.Context, tx *sql.Tx, student dto.Student, newState bool) error {
	query := `UPDATE student SET status = ? WHERE ID = ?`

	_, err := tx.ExecContext(ctx, query, newState, student.IDSchool)
	if err != nil {
		return fmt.Errorf("[Err_Update_Student]: %w", err)
	}
	return nil
}

func recoveryStudent(ctx context.Context, tx *sql.Tx, withdraw dto.Withdraw, student dto.Student) error {
	query := `DELETE FROM withdraw WHERE ID = ?`

	_, err := tx.ExecContext(ctx, query, withdraw.ID)
	if err != nil {
		return fmt.Errorf("[Err_Delete_Withdraw]: %w", err)
	}

	err = changeStatus(ctx, tx, student, true)
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	err = utils.ReduceQuota(ctx, tx, student)
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	return nil
}

// -------------------------------- Funcion Principal ----------------------------------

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

	err = recoveryStudent(ctx, tx, w, student)
	if err != nil {
		return false, fmt.Errorf("%w", err)
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("[Err_Commit_Tx]: %w", err)
	}

	return true, nil
}
