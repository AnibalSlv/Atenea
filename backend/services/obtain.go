package services

import (
	"atenea/backend/dto"
	"context"
	"database/sql"
	"fmt"
	"time"
)

type StudentListService struct {
	db *sql.DB
}

func NewStudentListService(db *sql.DB) *StudentListService {
	return &StudentListService{
		db: db,
	}
}

// ------------------------------ Operaciones SQL ---------------------------------

func getAllStudents(ctx context.Context, db *sql.DB) ([]dto.Student, error) {
	query := `
		SELECT
			"ID_school",
			"date",
			"name",
			"last_name",
			"birth_place",
			"date_birth",
			"age",
			"nationality",
			"address",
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
			"street_leader",
			"address_home",
			"address_vote",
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
			"school_suplies",
			"state"
		FROM "students"
		ORDER BY "last_name" ASC, "name" ASC;`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("[Err_Query_Students]: %w", err)
	}
	defer rows.Close()

	students := make([]dto.Student, 0)
	for rows.Next() {
		var st dto.Student
		err := rows.Scan(
			&st.IDSchool,
			&st.Date,
			&st.Name,
			&st.LastName,
			&st.BirthPlace,
			&st.DateBirth,
			&st.Age,
			&st.Nationality,
			&st.Address,
			&st.Note,
			&st.Right,
			&st.Left,
			&st.InstitutionOld,
			&st.Assistance,
			&st.Absence,
			&st.Fever,
			&st.Allergy,
			&st.Diagnosis,
			&st.Doctor,
			&st.DoctorTelf,
			&st.SupportTeam,
			&st.StreetLeader,
			&st.AddressHome,
			&st.AddressVote,
			&st.CoupleSituation,
			&st.HomeSituation,
			&st.Rooms,
			&st.WallsMaterial,
			&st.RoofMaterial,
			&st.InhabitantNumber,
			&st.InhabitantFamily,
			&st.BrothersNumber,
			&st.Water,
			&st.Light,
			&st.Drain,
			&st.Telf,
			&st.Wifi,
			&st.Cleaning,
			&st.WaterDrink,
			&st.Gas,
			&st.Bathrooms,
			&st.Toilet,
			&st.Shower,
			&st.Sink,
			&st.CommunityAct,
			&st.SchoolAct,
			&st.PhotoBreastID,
			&st.PhotoDadID,
			&st.PhotoChildren,
			&st.PhotoMom,
			&st.BirthCertificate,
			&st.ProofHealthyChild,
			&st.InformSpecialCondition,
			&st.Uniform,
			&st.ProofVaccine,
			&st.SchoolSuplies,
			&st.State,
		)
		if err != nil {
			return nil, fmt.Errorf("[Err_Scan_Student]: %w", err)
		}

		students = append(students, st)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[Err_Rows_Students]: %w", err)
	}

	return students, nil
}

// ------------------------------- Principal --------------------------------------

func (s *StudentListService) GetAllStudents() ([]dto.Student, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	students, err := getAllStudents(ctx, s.db)
	if err != nil {
		return nil, err
	}

	return students, nil
}
