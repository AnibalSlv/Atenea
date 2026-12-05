package services

import (
	"atenea/backend/database"
	"database/sql"
	"fmt"
)

type StudentUpdateService struct {
	db *sql.DB
}

func NewUpdateService(db *sql.DB) *StudentUpdateService {
	return &StudentUpdateService{
		db: db,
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
