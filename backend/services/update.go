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

type StudentUpdateService struct {
	db *sql.DB
}

func NewUpdateService(db *sql.DB) *StudentUpdateService {
	return &StudentUpdateService{
		db: db,
	}
}

// ------------------------------ Operaciones SQL ---------------------------------

func upsertParent(ctx context.Context, tx *sql.Tx, p dto.Parent, label string) error {
	if p.ID <= 1000000 {
		return nil
	}

	// Si existe la CI en "parent", actualiza sus datos; si no, lo inserta.
	// Requiere que "CI" tenga índice o restricción UNIQUE en la tabla "parent".
	query := `
		INSERT INTO "parent" (
			"CI",
			"Name",
			"level_instruction",
			"occupation",
			"workplace",
			"address_work",
			"telf",
			"email",
			"street_leader",
			"address_home",
			"address_vote"
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT("CI") DO UPDATE SET
			"Name" = excluded."Name",
			"level_instruction" = excluded."level_instruction",
			"occupation" = excluded."occupation",
			"workplace" = excluded."workplace",
			"address_work" = excluded."address_work",
			"telf" = excluded."telf",
			"email" = excluded."email",
			"street_leader" = excluded."street_leader",
			"address_home" = excluded."address_home",
			"address_vote" = excluded."address_vote";`

	_, err := tx.ExecContext(ctx, query,
		p.ID,
		p.Name,
		p.LevelInstruction,
		p.Occupation,
		p.Workplace,
		p.AddressWork,
		p.Telf,
		p.Email,
		p.StreetLeader,
		p.AddressHome,
		p.AddressVote,
	)
	if err != nil {
		return fmt.Errorf("[Error_Upsert_%s]: %w", label, err)
	}

	return nil
}

func updateStudentRecord(ctx context.Context, tx *sql.Tx, student dto.Student) error {
	fatherFK := validateID(student.FatherFK.ID)
	motherFK := validateID(student.MotherFK.ID)
	repFK := validateID(student.RepresentativeFK.ID)

	query := `
	UPDATE "students" SET
		"name" = ?,
		"last_name" = ?,
		"birth_place" = ?,
		"date_birth" = ?,
		"age" = ?,
		"nationality" = ?,
		"address" = ?,
		"clashroom" = ?,
		"note" = ?,
		"right" = ?,
		"left" = ?,
		"institution_old" = ?,
		"assistance" = ?,
		"absence" = ?,
		"fever" = ?,
		"allergy" = ?,
		"diagnosis" = ?,
		"doctor" = ?,
		"doctor_telf" = ?,
		"support_team" = ?,
		"mother_fk" = ?,
		"father_fk" = ?,
		"representative_fk" = ?,
		"couple_situation" = ?,
		"home_situation" = ?,
		"rooms" = ?,
		"walls_material" = ?,
		"roof_material" = ?,
		"inhabitant_number" = ?,
		"inhabitant_family" = ?,
		"brothers_number" = ?,
		"water" = ?,
		"light" = ?,
		"drain" = ?,
		"telf" = ?,
		"wifi" = ?,
		"cleaning" = ?,
		"water_drink" = ?,
		"gas" = ?,
		"bathrooms" = ?,
		"toilet" = ?,
		"shower" = ?,
		"sink" = ?,
		"community_act" = ?,
		"school_act" = ?,
		"photo_breast_ID" = ?,
		"photo_dad_ID" = ?,
		"photo_children" = ?,
		"photo_mom" = ?,
		"birth_certificate" = ?,
		"proof_healthy_child" = ?,
		"inform_special_condition" = ?,
		"uniform" = ?,
		"proof_vaccine" = ?,
		"school_suplies" = ?,
		"state" = ?
	WHERE "ID_school" = ?;`

	res, err := tx.ExecContext(ctx, query,
		student.Name,
		student.LastName,
		student.BirthPlace,
		student.DateBirth,
		student.Age,
		student.Nationality,
		student.Address,
		student.ClassroomFK,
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
		motherFK,
		fatherFK,
		repFK,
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
		student.State,
		student.IDSchool, // <-- clave del WHERE
	)
	if err != nil {
		return fmt.Errorf("[Err_Update_Student]: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("[Err_RowsAffected_Student]: %w", err)
	}
	if rows == 0 {
		return errors.New("[Err_Student_Not_Found]: no se encontró el estudiante a actualizar")
	}

	return nil
}

// ------------------------------- Principal --------------------------------------

func (s *StudentUpdateService) UpdateStudent(student dto.Student) (bool, error) {
	if err := validateStudentForUpdate(student); err != nil {
		return false, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("[Err_Begin_Tx]: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := upsertParent(ctx, tx, student.FatherFK, "Father"); err != nil {
		return false, err
	}
	if err := upsertParent(ctx, tx, student.MotherFK, "Mother"); err != nil {
		return false, err
	}
	if err := upsertParent(ctx, tx, student.RepresentativeFK, "Representative"); err != nil {
		return false, err
	}

	if err := updateStudentRecord(ctx, tx, student); err != nil {
		return false, err
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("[Err_Commit_Tx]: %w", err)
	}

	return true, nil
}

func validateStudentForUpdate(student dto.Student) error {
	if student.IDSchool < 1000000 {
		return fmt.Errorf("falta el identificador del estudiante")
	}
	if strings.TrimSpace(student.Name) == "" {
		return fmt.Errorf("falta el nombre del alumno")
	}
	if strings.TrimSpace(student.LastName) == "" {
		return fmt.Errorf("falta el apellido del alumno")
	}
	if student.Age < 3 || student.Age > 17 {
		return fmt.Errorf("edad no válida")
	}
	if strings.TrimSpace(student.ClassroomFK.Grade) == "" {
		return fmt.Errorf("grado no válido")
	}
	if strings.TrimSpace(student.ClassroomFK.Section) == "" {
		return fmt.Errorf("sección no válida")
	}
	if student.InhabitantNumber <= 0 {
		return fmt.Errorf("número de habitantes no válido")
	}
	if student.InhabitantFamily <= 0 {
		return fmt.Errorf("número de familias no válido")
	}

	hasValidFather := strings.TrimSpace(student.FatherFK.Name) != "" && student.FatherFK.ID > 0
	hasValidMother := strings.TrimSpace(student.MotherFK.Name) != "" && student.MotherFK.ID > 0
	hasValidRep := strings.TrimSpace(student.RepresentativeFK.Name) != "" && student.RepresentativeFK.ID > 0

	if !hasValidFather && !hasValidMother && !hasValidRep {
		return fmt.Errorf("se requiere al menos un representante válido con nombre y cédula")
	}

	return nil
}
