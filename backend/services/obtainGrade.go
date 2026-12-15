package services

import (
	"atenea/backend/dto"
	"context"
	"database/sql"
	"fmt"
	"time"
)

type GradeService struct {
	db *sql.DB
}

func NewGradeService(db *sql.DB) *GradeService {
	return &GradeService{
		db: db,
	}
}

// ------------------------------ Operaciones SQL ---------------------------------

func getAllGrades(ctx context.Context, db *sql.DB) ([]dto.Classroom, error) {
	query := `
		SELECT "ID", "grade", "section", "quotas"
		FROM "classroom"
		ORDER BY "ID" ASC;`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("[Err_Query_Grades]: %w", err)
	}
	defer rows.Close()

	grades := make([]dto.Classroom, 0)
	for rows.Next() {
		var c dto.Classroom
		if err := rows.Scan(&c.ID, &c.Grade, &c.Section, &c.Quotas); err != nil {
			return nil, fmt.Errorf("[Err_Scan_Grade]: %w", err)
		}
		grades = append(grades, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[Err_Rows_Grades]: %w", err)
	}

	return grades, nil
}

func getclassroomsByGrade(ctx context.Context, db *sql.DB, grade string) ([]dto.Classroom, error) {
	query := `
		SELECT "ID", "grade", "section", "quotas"
		FROM "classroom"
		WHERE "grade" = ?
		ORDER BY "section" ASC;`

	rows, err := db.QueryContext(ctx, query, grade)
	if err != nil {
		return nil, fmt.Errorf("[Err_Query_Classrooms_By_Grade]: %w", err)
	}
	defer rows.Close()

	classrooms := make([]dto.Classroom, 0)
	for rows.Next() {
		var c dto.Classroom
		if err := rows.Scan(&c.ID, &c.Grade, &c.Section, &c.Quotas); err != nil {
			return nil, fmt.Errorf("[Err_Scan_Classroom]: %w", err)
		}
		classrooms = append(classrooms, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[Err_Rows_Classrooms_By_Grade]: %w", err)
	}

	return classrooms, nil
}

// ------------------------------- Principal --------------------------------------

// GetAllGrades devuelve todos los registros completos de grados/aulas.
func (s *GradeService) GetAllGrades() ([]dto.Classroom, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return getAllGrades(ctx, s.db)
}

// GetclassroomsByGrade devuelve las secciones y cupos de un grado específico.
func (s *GradeService) GetclassroomsByGrade(grade string) ([]dto.Classroom, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return getclassroomsByGrade(ctx, s.db, grade)
}
