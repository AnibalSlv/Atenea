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
		var (
			idSchool, name, lastName, address, coupleSituation string
			age, classroom                                     int

			birthPlace, dateBirth, nationality, note, institutionOld   sql.NullString
			fever, allergy, diagnosis, doctor, doctorTelf, supportTeam sql.NullString
			homeSituation, wallsMaterial, roofMaterial, waterDrink     sql.NullString

			right, left, assistance, absence                                     sql.NullInt64
			motherFK, fatherFK, representativeFK                                 sql.NullInt64
			rooms, inhabitantNumber, inhabitantFamily, brothersNumber            sql.NullInt64
			water, light, drain, telf, wifi, cleaning, gas                       sql.NullInt64
			bathrooms, toilet, shower, sink, communityAct, schoolAct             sql.NullInt64
			photoBreastID, photoDadID, photoChildren, photoMom                   sql.NullInt64
			birthCertificate, proofHealthyChild, informSpecialCondition, uniform sql.NullInt64
			proofVaccine, schoolSuplies, state                                   sql.NullInt64
		)

		err := rows.Scan(
			&idSchool,
			&name,
			&lastName,
			&birthPlace,
			&dateBirth,
			&age,
			&nationality,
			&address,
			&classroom,
			&note,
			&right,
			&left,
			&institutionOld,
			&assistance,
			&absence,
			&fever,
			&allergy,
			&diagnosis,
			&doctor,
			&doctorTelf,
			&supportTeam,
			&motherFK,
			&fatherFK,
			&representativeFK,
			&coupleSituation,
			&homeSituation,
			&rooms,
			&wallsMaterial,
			&roofMaterial,
			&inhabitantNumber,
			&inhabitantFamily,
			&brothersNumber,
			&water,
			&light,
			&drain,
			&telf,
			&wifi,
			&cleaning,
			&waterDrink,
			&gas,
			&bathrooms,
			&toilet,
			&shower,
			&sink,
			&communityAct,
			&schoolAct,
			&photoBreastID,
			&photoDadID,
			&photoChildren,
			&photoMom,
			&birthCertificate,
			&proofHealthyChild,
			&informSpecialCondition,
			&uniform,
			&proofVaccine,
			&schoolSuplies,
			&state,
		)
		if err != nil {
			return nil, fmt.Errorf("[Err_Scan_Student]: %w", err)
		}

		// Si ID_school en SQL es numérico, conviértelo aquí o cambia dto.Student.IDSchool a string.
		var idSchoolInt int
		fmt.Sscanf(idSchool, "%d", &idSchoolInt)

		st := dto.Student{
			IDSchool:               idSchoolInt,
			Name:                   name,
			LastName:               lastName,
			BirthPlace:             birthPlace.String,
			DateBirth:              dateBirth.String,
			Age:                    age,
			Nationality:            nationality.String,
			Address:                address,
			Note:                   note.String,
			Right:                  right.Int64 != 0,
			Left:                   left.Int64 != 0,
			InstitutionOld:         institutionOld.String,
			Assistance:             int(assistance.Int64),
			Absence:                int(absence.Int64),
			Fever:                  fever.String,
			Allergy:                allergy.String,
			Diagnosis:              diagnosis.String,
			Doctor:                 doctor.String,
			DoctorTelf:             doctorTelf.String,
			SupportTeam:            supportTeam.String,
			CoupleSituation:        coupleSituation,
			HomeSituation:          homeSituation.String,
			Rooms:                  int(rooms.Int64),
			WallsMaterial:          wallsMaterial.String,
			RoofMaterial:           roofMaterial.String,
			InhabitantNumber:       int(inhabitantNumber.Int64),
			InhabitantFamily:       int(inhabitantFamily.Int64),
			BrothersNumber:         int(brothersNumber.Int64),
			Water:                  water.Int64 != 0,
			Light:                  light.Int64 != 0,
			Drain:                  drain.Int64 != 0,
			Telf:                   telf.Int64 != 0,
			Wifi:                   wifi.Int64 != 0,
			Cleaning:               cleaning.Int64 != 0,
			WaterDrink:             waterDrink.String,
			Gas:                    gas.Int64 != 0,
			Bathrooms:              bathrooms.Int64 != 0,
			Toilet:                 toilet.Int64 != 0,
			Shower:                 shower.Int64 != 0,
			Sink:                   sink.Int64 != 0,
			CommunityAct:           communityAct.Int64 != 0,
			SchoolAct:              schoolAct.Int64 != 0,
			PhotoBreastID:          photoBreastID.Int64 != 0,
			PhotoDadID:             photoDadID.Int64 != 0,
			PhotoChildren:          photoChildren.Int64 != 0,
			PhotoMom:               photoMom.Int64 != 0,
			BirthCertificate:       birthCertificate.Int64 != 0,
			ProofHealthyChild:      proofHealthyChild.Int64 != 0,
			InformSpecialCondition: informSpecialCondition.Int64 != 0,
			Uniform:                uniform.Int64 != 0,
			ProofVaccine:           proofVaccine.Int64 != 0,
			SchoolSuplies:          schoolSuplies.Int64 != 0,
			State:                  state.Int64 != 0,
		}

		st.ClassroomFK.ID = classroom
		st.MotherFK.ID = motherFK.Int64
		st.FatherFK.ID = fatherFK.Int64
		st.RepresentativeFK.ID = representativeFK.Int64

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
