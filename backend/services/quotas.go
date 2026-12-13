package services

import (
	"atenea/backend/dto"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type ClashroomQuotaService struct {
	db *sql.DB
}

func NewClashroomQuotaService(db *sql.DB) *ClashroomQuotaService {
	return &ClashroomQuotaService{
		db: db,
	}
}

// ------------------------------ Operaciones SQL ---------------------------------

func updateQuotaByID(ctx context.Context, tx *sql.Tx, id int, quotas int) error {
	query := `UPDATE "clashroom" SET "quotas" = ? WHERE "ID" = ?`

	res, err := tx.ExecContext(ctx, query, quotas, id)
	if err != nil {
		return fmt.Errorf("[Err_Update_Quota_By_ID]: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("[Err_RowsAffected_Quota]: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("[Err_Clashroom_Not_Found]: no existe aula con ID %d", id)
	}

	return nil
}

func updateQuotasByGrade(ctx context.Context, tx *sql.Tx, grade string, quotas int) (int64, error) {
	query := `UPDATE "clashroom" SET "quotas" = ? WHERE "grade" = ?`

	res, err := tx.ExecContext(ctx, query, quotas, grade)
	if err != nil {
		return 0, fmt.Errorf("[Err_Update_Quotas_By_Grade]: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("[Err_RowsAffected_Grade]: %w", err)
	}
	if rows == 0 {
		return 0, fmt.Errorf("[Err_Grade_Not_Found]: no existen aulas para el grado %q", grade)
	}

	return rows, nil
}

// ------------------------------- Principal --------------------------------------

func (s *ClashroomQuotaService) UpdateQuota(classroom dto.Classroom) (bool, error) {
	if classroom.ID <= 0 {
		return false, errors.New("[Err_Invalid_ID]: el ID del aula debe ser mayor a 0")
	}
	if classroom.Quotas < 0 {
		return false, errors.New("[Err_Invalid_Quotas]: la cuota no puede ser negativa")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("[Err_Begin_Tx]: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := updateQuotaByID(ctx, tx, classroom.ID, classroom.Quotas); err != nil {
		return false, err
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("[Err_Commit_Tx]: %w", err)
	}

	return true, nil
}

func (s *ClashroomQuotaService) UpdateQuotasByGrade(grade string, quotas int) (int64, error) {
	grade = strings.TrimSpace(grade)
	if grade == "" {
		return 0, errors.New("[Err_Invalid_Grade]: el grado no puede estar vacío")
	}
	if quotas < 0 {
		return 0, errors.New("[Err_Invalid_Quotas]: la cuota no puede ser negativa")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("[Err_Begin_Tx]: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := updateQuotasByGrade(ctx, tx, grade, quotas)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("[Err_Commit_Tx]: %w", err)
	}

	return rows, nil
}
