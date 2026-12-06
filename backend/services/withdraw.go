package services

import (
	"atenea/backend/database"
	"database/sql"
)

type StudentWithdrawService struct {
	db *sql.DB
}

func NewWithdrawService(db *sql.DB) *StudentWithdrawService {
	return &StudentWithdrawService{
		db: db,
	}
}

func (u *StudentWithdrawService) DeleteStudent(student database.Student, acceptanceLetter bool) (bool, error) {
	// result := u.db.DeleteStudent(student)
	// if !result {
	// 	return false, fmt.Errorf("Estudiante no encontrado")
	// }

	// Necesita a los estudiantes
	// El representante

	// ------- Va a enviar ---------
	// Escuela Receptora
	// Fecha actual
	// Fecha para eliminar
	// Carta de aceptacion (Fisica o pdf)
	//
	return true, nil
}
