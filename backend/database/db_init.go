package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

func tableLogin(db *sql.DB, ctx context.Context) error {
	// sql.tx Agrupa todas las transacciones para ejecutarlas en un commit, asi si hay un error
	// falla todo
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("[Error_Conect_Db_Lg]: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	createTableSQL := `
		CREATE TABLE IF NOT EXISTS users (
			"ID"	INTEGER,
			"name"	TEXT NOT NULL UNIQUE,
			"password"	TEXT NOT NULL,
			"rol"	TEXT NOT NULL,
			PRIMARY KEY("ID" AUTOINCREMENT)
		);
		`

	_, err = tx.ExecContext(ctx, createTableSQL)
	if err != nil {
		return fmt.Errorf("[Err_Create_Table_Lg]: %w", err)
	}

	defaults := []struct {
		name     string
		password string
		rol      string
	}{
		{name: "director", password: "$2a$10$Sglgmv9oipzpR4vnlLDRUeAwBohw7LP/Fi5daF.PirWeIATOtmV4S", rol: "director"},
		{name: "secretario", password: "$2a$12$C6ZcqXcTslQ4ts01br4HUO6FpEzGMBv/2e/xS3DqdteSN7KviNSHW", rol: "secretario"},
		{name: "profesor", password: "$2a$12$bwR6M9kLB/.JdXJZCmPXG.xBSwvCsKY5Dyqkkpr9TldzXa7TxYCq2", rol: "profesor"},
	}

	insertSQL := `INSERT OR IGNORE INTO users (name, password, rol) VALUES (?,?,?);`
	for _, item := range defaults {
		_, err := tx.ExecContext(ctx, insertSQL, item.name, item.password, item.rol)
		if err != nil {
			return fmt.Errorf("[Err_Insert_Default_Data]: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("[Error_Confirm_Default_Data]: %w", err)
	}

	return nil
}

func tableStudent(db *sql.DB, ctx context.Context) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("[Err_Conect_Db_Ins]: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	createTable := `
		CREATE TABLE IF NOT EXISTS "students" (
			"ID_school"	INTEGER NOT NULL UNIQUE,
			"date" TEXT NOT NULL,
			"name"	TEXT NOT NULL,
			"last_name"	TEXT NOT NULL,
			"gender"	TEXT NOT NULL,
			"birth_place"	TEXT,
			"date_birth"	TEXT,
			"age"	INTEGER NOT NULL,
			"nationality"	TEXT,
			"address"	TEXT NOT NULL,
			"classroom"	INTEGER NOT NULL,
			"note"	TEXT,
			"right"	INTEGER,
			"left"	INTEGER,
			"institution_old"	TEXT,
			"assistance"	INTEGER,
			"absence"	INTEGER,
			"fever"	TEXT,
			"allergy"	TEXT,
			"diagnosis"	TEXT,
			"doctor"	TEXT,
			"doctor_telf"	TEXT,
			"support_team"	TEXT,
			"mother_fk"	INTEGER,
			"father_fk"	INTEGER,
			"representative_fk"	INTEGER,
			"couple_situation"	TEXT NOT NULL,
			"home_situation"	TEXT,
			"rooms"	INTEGER,
			"walls_material"	TEXT,
			"roof_material"	TEXT,
			"inhabitant_number"	INTEGER,
			"inhabitant_family"	INTEGER,
			"brothers_number"	INTEGER,
			"water"	INTEGER,
			"light"	INTEGER,
			"drain"	INTEGER,
			"telf"	INTEGER,
			"wifi"	INTEGER,
			"cleaning"	INTEGER,
			"water_drink"	TEXT,
			"gas"	INTEGER,
			"bathrooms"	INTEGER,
			"toilet"	INTEGER,
			"shower"	INTEGER,
			"sink"	INTEGER,
			"community_act"	INTEGER,
			"school_act"	INTEGER,
			"photo_breast_ID"	INTEGER,
			"photo_dad_ID"	INTEGER,
			"photo_children"	INTEGER,
			"photo_mom"	INTEGER,
			"birth_certificate"	INTEGER,
			"proof_healthy_child"	INTEGER,
			"inform_special_condition"	INTEGER,
			"uniform"	INTEGER,
			"proof_vaccine"	INTEGER,
			"school_suplies"	INTEGER,
			"state"	INTEGER,
			PRIMARY KEY("ID_school"),
			FOREIGN KEY("classroom") REFERENCES "clashroom"("ID"),
			FOREIGN KEY("father_fk") REFERENCES "parent"("CI"),
			FOREIGN KEY("mother_fk") REFERENCES "parent"("CI"),
			FOREIGN KEY("representative_fk") REFERENCES "parent"("CI")
	)`

	_, err = tx.ExecContext(ctx, createTable)
	if err != nil {
		return fmt.Errorf("[Err_Create_Table_Students]: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("[Error_Confirm_Create_Students]: %w", err)
	}
	return nil
}

func tableParent(db *sql.DB, ctx context.Context) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("[Err_Conect_Db_Ins]: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	createTable := `
		CREATE TABLE IF NOT EXISTS "parent" (
			"CI"	INTEGER NOT NULL UNIQUE,
			"Name"	TEXT NOT NULL,
			"level_instruction"	TEXT,
			"occupation"	TEXT,
			"workplace"	TEXT,
			"address_work"	TEXT,
			"telf"	TEXT,
			"email"	TEXT,
			"street_leader"	TEXT,
			"address_home"	TEXT,
			"address_vote"	TEXT,
			PRIMARY KEY("CI")
	)
	`

	_, err = tx.ExecContext(ctx, createTable)
	if err != nil {
		return fmt.Errorf("[Err_Create_Table_Parent]: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("[Error_Confirm_Table_Parent]: %w", err)
	}

	return nil
}

func tableAttendance(db *sql.DB, ctx context.Context) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("[Err_Conect_Db_Ins]: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	createTable := `
		CREATE TABLE IF NOT EXISTS "attendance" (
			"ID"	INTEGER,
			"student_fk"	INTEGER NOT NULL,
			"date"	TEXT NOT NULL,
			"status"	TEXT NOT NULL,
			PRIMARY KEY("ID" AUTOINCREMENT)
		)
	`

	_, err = tx.ExecContext(ctx, createTable)
	if err != nil {
		return fmt.Errorf("[Err_Create_Table_Attendance]: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("[Error_Confirm_Table_Attendance]: %w", err)
	}

	return nil
}

func tableWithdraw(db *sql.DB, ctx context.Context) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("[Err_Conect_Db_Ins]: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	createTable := `
		CREATE TABLE IF NOT EXISTS "withdraw" (
			"ID"	INTEGER,
			"student_fk"	INTEGER NOT NULL,
			"receiving_school"	TEXT NOT NULL,
			"acceptance_letter"	BLOB,
			"physical_letter"	INTEGER,
			"reason"	TEXT NOT NULL,
			"efective_date"	TEXT NOT NULL,
			"retention_date"	TEXT NOT NULL,
			PRIMARY KEY("ID" AUTOINCREMENT),
			FOREIGN KEY("student_fk") REFERENCES "students"("ID_school")
		)
	`

	_, err = tx.ExecContext(ctx, createTable)
	if err != nil {
		return fmt.Errorf("[Err_Create_Table_Withdraw]: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("[Error_Confirm_Table_Withdraw]: %w", err)
	}

	return nil
}

func tableClassroom(db *sql.DB, ctx context.Context) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("[Err_Conect_Db_Ins]: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	createTable := `
		CREATE TABLE IF NOT EXISTS "classroom" (
			"ID"	INTEGER,
			"grade"	TEXT NOT NULL,
			"section"	TEXT NOT NULL,
			"quotas"	INTEGER NOT NULL ,
			"quotas_max" INTEGER NOT NULL,
			PRIMARY KEY("ID" AUTOINCREMENT),
			UNIQUE(grade, section)
		)
	`

	_, err = tx.ExecContext(ctx, createTable)
	if err != nil {
		return fmt.Errorf("[Err_Create_Table_Clashroom]: %w", err)
	}

	defaults := []struct {
		grade     string
		section   string
		quotas    int
		quotasMax int
	}{
		{grade: "1ra Sala", section: "A", quotas: 30, quotasMax: 30},
		{grade: "1ra Sala", section: "B", quotas: 30, quotasMax: 30},
		{grade: "1ra Sala", section: "C", quotas: 30, quotasMax: 30},
		{grade: "1ra Sala", section: "D", quotas: 30, quotasMax: 30},

		{grade: "2da Sala", section: "A", quotas: 30, quotasMax: 30},
		{grade: "2da Sala", section: "B", quotas: 30, quotasMax: 30},
		{grade: "2da Sala", section: "C", quotas: 30, quotasMax: 30},
		{grade: "2da Sala", section: "D", quotas: 30, quotasMax: 30},

		{grade: "3ra Sala", section: "A", quotas: 30, quotasMax: 30},
		{grade: "3ra Sala", section: "B", quotas: 30, quotasMax: 30},
		{grade: "3ra Sala", section: "C", quotas: 30, quotasMax: 30},
		{grade: "3ra Sala", section: "D", quotas: 30, quotasMax: 30},

		{grade: "1er grado", section: "A", quotas: 30, quotasMax: 30},
		{grade: "1er grado", section: "B", quotas: 30, quotasMax: 30},
		{grade: "1er grado", section: "C", quotas: 30, quotasMax: 30},
		{grade: "1er grado", section: "D", quotas: 30, quotasMax: 30},

		{grade: "2do grado", section: "A", quotas: 30, quotasMax: 30},
		{grade: "2do grado", section: "B", quotas: 30, quotasMax: 30},
		{grade: "2do grado", section: "C", quotas: 30, quotasMax: 30},
		{grade: "2do grado", section: "D", quotas: 30, quotasMax: 30},

		{grade: "3er grado", section: "A", quotas: 30, quotasMax: 30},
		{grade: "3er grado", section: "B", quotas: 30, quotasMax: 30},
		{grade: "3er grado", section: "C", quotas: 30, quotasMax: 30},
		{grade: "3er grado", section: "D", quotas: 30, quotasMax: 30},

		{grade: "4to grado", section: "A", quotas: 30, quotasMax: 30},
		{grade: "4to grado", section: "B", quotas: 30, quotasMax: 30},
		{grade: "4to grado", section: "C", quotas: 30, quotasMax: 30},
		{grade: "4to grado", section: "D", quotas: 30, quotasMax: 30},

		{grade: "5to grado", section: "A", quotas: 30, quotasMax: 30},
		{grade: "5to grado", section: "B", quotas: 30, quotasMax: 30},
		{grade: "5to grado", section: "C", quotas: 30, quotasMax: 30},
		// 6to gra,quotasMax: 30do
		{grade: "5to grado", section: "D", quotas: 30, quotasMax: 30},

		{grade: "6to grado", section: "A", quotas: 30, quotasMax: 30},
		{grade: "6to grado", section: "B", quotas: 30, quotasMax: 30},
		{grade: "6to grado", section: "C", quotas: 30, quotasMax: 30},
		{grade: "6to grado", section: "D", quotas: 30, quotasMax: 30},
	}
	insertSQL := `INSERT OR IGNORE INTO classroom (grade, section, quotas, quotas_max) VALUES (?,?,?,?);`
	for _, item := range defaults {
		_, err := tx.ExecContext(ctx, insertSQL, item.grade, item.section, item.quotas, item.quotasMax)
		if err != nil {
			return fmt.Errorf("[Err_Insert_Default_Data]: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("[Error_Confirm_Table_Clashroom]: %w", err)
	}

	return nil
}

func InitSchema(db *sql.DB) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := tableLogin(db, ctx)
	if err != nil {
		return fmt.Errorf("[Error_Create_Table]: %w", err)
	}

	err = tableParent(db, ctx)
	if err != nil {
		return fmt.Errorf("[Error_Create_Table]: %w", err)
	}

	err = tableStudent(db, ctx)
	if err != nil {
		return fmt.Errorf("[Error_Create_Table]: %w", err)
	}

	err = tableAttendance(db, ctx)
	if err != nil {
		return fmt.Errorf("[Error_Create_Table]: %w", err)
	}

	err = tableWithdraw(db, ctx)
	if err != nil {
		return fmt.Errorf("[Error_Create_Table]: %w", err)
	}

	err = tableClassroom(db, ctx)
	if err != nil {
		return fmt.Errorf("[Error_Create_Table]: %w", err)
	}
	return nil
}
