package services

import (
	"atenea/backend/database"
	"database/sql"
	"fmt"
	"strings"
)

type StudentInscriptionService struct {
	db *sql.DB
}

func NewInscriptionService(db *sql.DB) *StudentInscriptionService {
	return &StudentInscriptionService{
		db: db,
	}
}

func (u *StudentInscriptionService) validateStudent(student database.Student) error {
	if strings.TrimSpace(student.Name) == "" {
		return fmt.Errorf("falta el nombre del alumno")
	}
	if strings.TrimSpace(student.LastName) == "" {
		return fmt.Errorf("falta el apellido del alumno")
	}
	if student.Age < 3 || student.Age > 17 {
		return fmt.Errorf("edad no válida")
	}
	if strings.TrimSpace(student.Grade) == "" {
		return fmt.Errorf("grado no válido")
	}
	if strings.TrimSpace(student.Section) == "" {
		return fmt.Errorf("sección no válida")
	}
	if student.InhabitantNumber <= 0 {
		return fmt.Errorf("número de habitantes no válido")
	}
	if student.InhabitantFamily <= 0 {
		return fmt.Errorf("número de familias no válido")
	}

	// Validación de representante: Al menos uno debe tener nombre y cédula válida (> 0)
	hasValidFather := strings.TrimSpace(student.Father.Name) != "" && student.Father.Id > 0
	hasValidMother := strings.TrimSpace(student.Mother.Name) != "" && student.Mother.Id > 0
	hasValidRep := strings.TrimSpace(student.Representative.Name) != "" && student.Representative.Id > 0

	if !hasValidFather && !hasValidMother && !hasValidRep {
		return fmt.Errorf("se requiere al menos un representante válido con nombre y cédula")
	}

	return nil
}

func (u *StudentInscriptionService) AddStudent(student database.Student) (bool, error) {
	fmt.Println("---- Verificando datos del alumno ----")

	if err := u.validateStudent(student); err != nil {
		return false, err
	}

	//u.db.AddStudent(student)
	return true, nil
}
