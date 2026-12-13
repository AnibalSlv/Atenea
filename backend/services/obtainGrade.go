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
		FROM "clashroom"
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

func getClashroomsByGrade(ctx context.Context, db *sql.DB, grade string) ([]dto.Classroom, error) {
	query := `
		SELECT "ID", "grade", "section", "quotas"
		FROM "clashroom"
		WHERE "grade" = ?
		ORDER BY "section" ASC;`

	rows, err := db.QueryContext(ctx, query, grade)
	if err != nil {
		return nil, fmt.Errorf("[Err_Query_Clashrooms_By_Grade]: %w", err)
	}
	defer rows.Close()

	clashrooms := make([]dto.Classroom, 0)
	for rows.Next() {
		var c dto.Classroom
		if err := rows.Scan(&c.ID, &c.Grade, &c.Section, &c.Quotas); err != nil {
			return nil, fmt.Errorf("[Err_Scan_Clashroom]: %w", err)
		}
		clashrooms = append(clashrooms, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[Err_Rows_Clashrooms_By_Grade]: %w", err)
	}

	return clashrooms, nil
}

// ------------------------------- Principal --------------------------------------

// GetAllGrades devuelve todos los registros completos de grados/aulas.
func (s *GradeService) GetAllGrades() ([]dto.Classroom, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return getAllGrades(ctx, s.db)
}

// GetClashroomsByGrade devuelve las secciones y cupos de un grado específico.
func (s *GradeService) GetClashroomsByGrade(grade string) ([]dto.Classroom, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return getClashroomsByGrade(ctx, s.db, grade)
}
