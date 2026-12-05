package services

import (
	"atenea/backend/database"
	"context"
	"database/sql"
	"fmt"
)

type StudentUpdateService struct {
	db  *sql.DB
	ctx context.Context
}

func NewUpdateService(db *sql.DB, ctx context.Context) *StudentUpdateService {
	return &StudentUpdateService{
		db:  db,
		ctx: ctx,
	}
}

func (u *StudentUpdateService) UpdateStudent(student database.Student) (bool, error) {
	fmt.Println("---- Verificando actualización del alumno ----")

	// Validamos también al actualizar para mantener la integridad de los datos
	// if err := u.validateStudent(student); err != nil {
	// 	return false, err
	// }

	//result := u.db.UpdateStudent(student, student.Id)
	//if !result {
	// 	return false, fmt.Errorf("estudiante no encontrado")
	// }
	return true, nil
}
