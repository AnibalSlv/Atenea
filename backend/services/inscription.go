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

type StudentInscriptionService struct {
	db *sql.DB
}

func NewInscriptionService(db *sql.DB) *StudentInscriptionService {
	return &StudentInscriptionService{
		db: db,
	}
}

// ------------------------------ Operaciones SQL ---------------------------------

func (s *StudentInscriptionService) addFather(ctx context.Context, tx *sql.Tx, student dto.Student) error {
	queryParent := `
		Insert INTO "parent"(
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
		) VALUES (?, ?, ?, ?, ? ,? , ?, ?, ? , ?, ?);`

	_, err := tx.ExecContext(ctx, queryParent,
		student.FatherFK.ID,
		student.FatherFK.Name,
		student.FatherFK.LevelInstruction,
		student.FatherFK.Occupation,
		student.FatherFK.Workplace,
		student.FatherFK.AddressWork,
		student.FatherFK.Telf,
		student.FatherFK.Email,
		student.FatherFK.StreetLeader,
		student.FatherFK.AddressHome,
		student.FatherFK.AddressVote)

	if err != nil {
		return fmt.Errorf("[Error_Insert_Parent]: %w", err)
	}

	return nil
}

func (s *StudentInscriptionService) addMother(ctx context.Context, tx *sql.Tx, student dto.Student) error {
	queryParent := `
		Insert INTO "parent"(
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
		) VALUES (?, ?, ?, ?, ? ,? , ?, ?, ? , ?, ?);`

	_, err := tx.ExecContext(ctx, queryParent,
		student.MotherFK.ID,
		student.MotherFK.Name,
		student.MotherFK.LevelInstruction,
		student.MotherFK.Occupation,
		student.MotherFK.Workplace,
		student.MotherFK.AddressWork,
		student.MotherFK.Telf,
		student.MotherFK.Email,
		student.MotherFK.StreetLeader,
		student.MotherFK.AddressHome,
		student.MotherFK.AddressVote)

	if err != nil {
		return fmt.Errorf("[Error_Insert_Mother]: %w", err)
	}

	return nil
}

func (s *StudentInscriptionService) addRepresentative(ctx context.Context, tx *sql.Tx, student dto.Student) error {
	queryParent := `
		Insert INTO "parent"(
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
		) VALUES (?, ?, ?, ?, ? ,? , ?, ?, ? , ?, ?);`

	_, err := tx.ExecContext(ctx, queryParent,
		student.RepresentativeFK.ID,
		student.RepresentativeFK.Name,
		student.RepresentativeFK.LevelInstruction,
		student.RepresentativeFK.Occupation,
		student.RepresentativeFK.Workplace,
		student.RepresentativeFK.AddressWork,
		student.RepresentativeFK.Telf,
		student.RepresentativeFK.Email,
		student.RepresentativeFK.StreetLeader,
		student.RepresentativeFK.AddressHome,
		student.RepresentativeFK.AddressVote)

	if err != nil {
		return fmt.Errorf("[Error_Insert_Representative]: %w", err)
	}

	return nil
}

func (s *StudentInscriptionService) inscription(ctx context.Context, tx *sql.Tx, student dto.Student) error {
	father_fk := validateID(student.FatherFK.ID)
	mother_fk := validateID(student.MotherFK.ID)
	representative_fk := validateID(student.RepresentativeFK.ID)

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
		"clashroom",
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
		"state"
	) VALUES (
		?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
		?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
		?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
		?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
		?, ?, ?, ?, ?, ?, ?, ?, ?, ?,
		?, ?, ?, ?, ?, ?, ?
	);`

	_, err := tx.ExecContext(ctx, queryStudent,
		student.IDSchool,
		student.Name,
		student.LastName,
		student.BirthPlace,
		student.DateBirth,
		student.Age,
		student.Nationality,
		student.Address,
		student.Clashroom,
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
		mother_fk,
		father_fk,
		representative_fk,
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
	)

	if err != nil {
		return fmt.Errorf("[Err_Insert_Student]: %w", err)
	}

	return nil
}

func (s *StudentInscriptionService) getIDParient(ctx context.Context, tx *sql.Tx, ci int64) (bool, error) {
	query := `
		SELECT CI FROM parent WHERE CI = ? LIMIT 1;`

	var exist int64
	err := tx.QueryRowContext(ctx, query, ci).Scan(&exist)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil // <- no esta en la tabla
	}

	if err != nil {
		return false, fmt.Errorf("[Err_Query_ID_Parient]: %w", err)
	}

	return true, nil
}

func (s *StudentInscriptionService) reduceQuota(ctx context.Context, tx *sql.Tx, student dto.Student) error {
	var quota int

	selectClash := `SELECT quotas FROM clashroom WHERE ID ?`
	err := tx.QueryRowContext(ctx, selectClash, student.Clashroom.ID).Scan(&quota)

	if quota <= 0 {
		return fmt.Errorf("[Err_quota_limit]")
	}

	updateClash := `UPDATE clashroom SET quotas = quotas - 1 WHERE ID = ? AND quotas > 0`

	_, err = tx.ExecContext(ctx, updateClash, student.Clashroom.ID)
	if err != nil {
		return fmt.Errorf("[Err_Update_Clashroom]: %w", err)
	}

	return nil
}

// -------------------------------- Auxiliar ---------------------------------------

func validateID(id int64) sql.NullInt64 {
	if id <= 1000000 {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: id, Valid: true}
}

func (u *StudentInscriptionService) validateStudent(student dto.Student) error {
	if strings.TrimSpace(student.Name) == "" {
		return fmt.Errorf("falta el nombre del alumno")
	}
	if strings.TrimSpace(student.LastName) == "" {
		return fmt.Errorf("falta el apellido del alumno")
	}
	if student.Age < 3 || student.Age > 17 {
		return fmt.Errorf("edad no válida")
	}
	if strings.TrimSpace(student.Clashroom.Grade) == "" {
		return fmt.Errorf("grado no válido")
	}
	if strings.TrimSpace(student.Clashroom.Section) == "" {
		return fmt.Errorf("sección no válida")
	}
	if student.InhabitantNumber <= 0 {
		return fmt.Errorf("número de habitantes no válido")
	}
	if student.InhabitantFamily <= 0 {
		return fmt.Errorf("número de familias no válido")
	}

	// Validación de representante: Al menos uno debe tener nombre y cédula válida (> 0)
	hasValidFather := strings.TrimSpace(student.FatherFK.Name) != "" && student.FatherFK.ID > 0
	hasValidMother := strings.TrimSpace(student.MotherFK.Name) != "" && student.MotherFK.ID > 0
	hasValidRep := strings.TrimSpace(student.RepresentativeFK.Name) != "" && student.RepresentativeFK.ID > 0

	if !hasValidFather && !hasValidMother && !hasValidRep {
		return fmt.Errorf("se requiere al menos un representante válido con nombre y cédula")
	}

	return nil
}

// ------------------------------- Principal --------------------------------------

func (u *StudentInscriptionService) AddStudent(student dto.Student) (bool, error) {
	fmt.Println("---- Verificando datos del alumno ----")

	student.State = true // El estudiante esta activo

	if err := u.validateStudent(student); err != nil {
		return false, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("[Err_Begin_Tx]: %w", err)
	}
	defer tx.Rollback()

	// Comprobacion de Cedulas y agregar representantes
	if student.FatherFK.ID > 1000000 {
		result, err := u.getIDParient(ctx, tx, student.FatherFK.ID)
		if err != nil {
			return false, fmt.Errorf("%w", err)
		}

		if !result {
			err := u.addFather(ctx, tx, student)
			if err != nil {
				return false, fmt.Errorf("%w", err)
			}
		}
	}

	if student.MotherFK.ID > 1000000 {
		result, err := u.getIDParient(ctx, tx, student.MotherFK.ID)
		if err != nil {
			return false, fmt.Errorf("%w", err)
		}

		if !result {
			err := u.addMother(ctx, tx, student)
			if err != nil {
				return false, fmt.Errorf("%w", err)
			}
		}
	}

	if student.RepresentativeFK.ID > 1000000 {
		result, err := u.getIDParient(ctx, tx, student.RepresentativeFK.ID)
		if err != nil {
			return false, fmt.Errorf("%w", err)
		}

		if !result {
			err := u.addRepresentative(ctx, tx, student)
			if err != nil {
				return false, fmt.Errorf("%w", err)
			}
		}
	}

	err = u.reduceQuota(ctx, tx, student)
	if err != nil {
		return false, fmt.Errorf("%w", err)
	}

	err = u.inscription(ctx, tx, student)
	if err != nil {
		return false, fmt.Errorf("%w", err)
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("[Err_Commit_Tx]: %w", err)
	}

	return true, nil
}
