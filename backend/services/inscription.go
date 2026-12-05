package services

import (
	"atenea/backend/database"
	"atenea/backend/dto"
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type StudentInscriptionService struct {
	db *sql.DB
}

func NewInscriptionService(db *sql.DB) *StudentInscriptionService {
	return &StudentInscriptionService{
		db: db,
	}
}

// ------------------------------ Operaciones SQL ---------------------------------

func (s *StudentInscriptionService) inscription() error {
	var student dto.Student

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	queryStudent := `
	INSERT INTO "students" (
		"ID_school",
		"name",
		"last_name",
		"birth_place",
		"date_birth",
		"age",
		"nationality",
		"address",
		"grade",
		"section",
		"note",
		"right",
		"left",
		"institution_old",
		"assistance",
		"absence",
		"fever",
		"allergy",
		"diagnosis",
		"doctor",
		"doctor_telf",
		"support_team",
		"mother_fk",
		"father_fk",
		"representative_fk",
		"couple_situation",
		"home_situation",
		"rooms",
		"walls_material",
		"roof_material",
		"inhabitant_number",
		"inhabitant_family",
		"brothers_number",
		"water",
		"light",
		"drain",
		"telf",
		"wifi",
		"cleaning",
		"water_drink",
		"gas",
		"bathrooms",
		"toilet",
		"shower",
		"sink",
		"community_act",
		"school_act",
		"photo_breast_ID",
		"photo_dad_ID",
		"photo_children",
		"photo_mom",
		"birth_certificate",
		"proof_healthy_child",
		"inform_special_condition",
		"uniform",
		"proof_vaccine",
		"school_suplies"
	) VALUES (
		?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
		?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
		?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
		?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
		?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
		?, ?, ?, ?, ?, ?, ?
	);`

	_, err := s.db.ExecContext(ctx, queryStudent,
		student.IDSchool,
		student.Name,
		student.LastName,
		student.BirthPlace,
		student.DateBirth,
		student.Age,
		student.Nationality,
		student.Address,
		student.Grade,
		student.Section,
		student.Note,
		student.Right,
		student.Left,
		student.InstitutionOld,
		student.Assistance,
		student.Absence,
		student.Fever,
		student.Allergy,
		student.Diagnosis,
		student.Doctor,
		student.DoctorTelf,
		student.SupportTeam,
		student.MotherFK,
		student.FatherFK,
		student.RepresentativeFK,
		student.CoupleSituation,
		student.HomeSituation,
		student.Rooms,
		student.WallsMaterial,
		student.RoofMaterial,
		student.InhabitantNumber,
		student.InhabitantFamily,
		student.BrothersNumber,
		student.Water,
		student.Light,
		student.Drain,
		student.Telf,
		student.Wifi,
		student.Cleaning,
		student.WaterDrink,
		student.Gas,
		student.Bathrooms,
		student.Toilet,
		student.Shower,
		student.Sink,
		student.CommunityAct,
		student.SchoolAct,
		student.PhotoBreastID,
		student.PhotoDadID,
		student.PhotoChildren,
		student.PhotoMom,
		student.BirthCertificate,
		student.ProofHealthyChild,
		student.InformSpecialCondition,
		student.Uniform,
		student.ProofVaccine,
		student.SchoolSuplies,
	)

	if err != nil {
		return fmt.Errorf("[Err_Inser_Data_Student]: %w", err)
	}

	return nil
}

// --------------------------------------------------------------------------------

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
