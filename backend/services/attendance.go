package services

import (
	"atenea/backend/dto"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type StudentAttendanceService struct {
	db *sql.DB
}

func NewAttendanceService(db *sql.DB) *StudentAttendanceService {
	return &StudentAttendanceService{
		db: db,
	}
}

// ------------------------------ Operaciones SQL ---------------------------------

func getStudentByIDSchool(ctx context.Context, tx *sql.Tx, idSchool int) (dto.Student, error) {
	query := `
		SELECT "ID_school", "name", "last_name", "assistance", "absence", "state"
		FROM "students"
		WHERE "ID_school" = ?
		LIMIT 1;`

	var s dto.Student
	err := tx.QueryRowContext(ctx, query, idSchool).Scan(
		&s.IDSchool,
		&s.Name,
		&s.LastName,
		&s.Assistance,
		&s.Absence,
		&s.State,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return dto.Student{}, fmt.Errorf("[Err_Student_Not_Found]: no existe alumno con ID_school %d", idSchool)
	}
	if err != nil {
		return dto.Student{}, fmt.Errorf("[Err_Get_Student_Attendance]: %w", err)
	}

	return s, nil
}

func updateStudentAttendance(ctx context.Context, tx *sql.Tx, idSchool int, present bool) error {
	var query string
	if present {
		query = `UPDATE "students" SET "assistance" = "assistance" + 1 WHERE "ID_school" = ?`
	} else {
		query = `UPDATE "students" SET "absence" = "absence" + 1 WHERE "ID_school" = ?`
	}

	res, err := tx.ExecContext(ctx, query, idSchool)
	if err != nil {
		return fmt.Errorf("[Err_Update_Attendance]: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("[Err_RowsAffected_Attendance]: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("[Err_Student_Not_Found]: no se actualizó ningún registro con ID_school %d", idSchool)
	}

	return nil
}

// ------------------------------- Principal --------------------------------------

func (s *StudentAttendanceService) RegisterAttendance(idSchool int, present bool) (dto.Student, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return dto.Student{}, fmt.Errorf("[Err_Begin_Tx]: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// 1. Accede a los datos del alumno por IDSchool
	student, err := getStudentByIDSchool(ctx, tx, idSchool)
	if err != nil {
		return dto.Student{}, err
	}

	// 2. Actualiza asistencia (+1) o inasistencia (+1)
	if err := updateStudentAttendance(ctx, tx, idSchool, present); err != nil {
		return dto.Student{}, err
	}

	if err := tx.Commit(); err != nil {
		return dto.Student{}, fmt.Errorf("[Err_Commit_Tx]: %w", err)
	}

	// Refleja el incremento en el struct retornado
	if present {
		student.Assistance++
	} else {
		student.Absence++
	}

	return student, nil
}
