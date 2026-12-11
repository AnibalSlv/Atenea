package services

import (
	"atenea/backend/dto"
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
func (s *StudentWithdrawService) Withdraw(ctx context.Context, w dto.Withdraw) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Exige un PDF Valido
	if !w.PhysicalLetter && !isValidPDF(w.AcceptanceLetter) {
		return errors.New("[Error_Invalid_PDF]: el archivo no tiene cabecera PDF válida (%PDF-)")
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
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?);`

	_, err := s.db.ExecContext(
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

	return nil
}

func (s *StudentInscriptionService) upQuota(ctx context.Context, tx *sql.Tx, student dto.Student) error {

	updateClash := `UPDATE clashroom SET quotas = quotas - 1 WHERE ID = ? AND quotas > 0`

	_, err := tx.ExecContext(ctx, updateClash, student.Clashroom.ID)
	if err != nil {
		return fmt.Errorf("[Err_Update_Clashroom]: %w", err)
	}

	return nil
}

// -------------------------------- Funcion Principal ----------------------------------

func (s *StudentWithdrawService) DeleteStudent(withdrawn dto.Withdraw, physicalLetter bool, pdfLetter []byte) (bool, error) {
	ctx := context.Background()

	if !physicalLetter && !isValidPDF(pdfLetter) {
		return false, errors.New("[Error_Invalid_PDF]: el archivo no es un PDF válido")
	}

	withdrawn.PhysicalLetter = physicalLetter
	if len(pdfLetter) > 0 {
		withdrawn.AcceptanceLetter = pdfLetter
	}

	if err := s.Withdraw(ctx, withdrawn); err != nil {
		return false, err
	}

	// CONTINUAR CON LA LOGICA DE NEGOCIO:
	// - Actualizar estado del estudiante
	// - Mostrar cuanto falta para que se borren los datos

	return true, nil
}
