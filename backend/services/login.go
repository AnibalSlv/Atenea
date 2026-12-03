package services

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type LoginService struct {
	db *sql.DB

	// Aquí se podria inyectar una conexion a la base de datos local en el futuro
	// db *sql.DB
}

// NewLoginService crea una nueva instancia del servicio
func NewLoginService(db *sql.DB) *LoginService {
	return &LoginService{
		db: db,
	}
}

// --------------------------- Operaciones SQL -----------------------

func (l *LoginService) initTable(ctx context.Context) error {

	tx, err := l.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("[Error_Default_Data]: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	createTableSQL := `
		CREATE TABLE IF NOT EXISTS users (
			"ID"	INTEGER,
			"user"	TEXT NOT NULL UNIQUE,
			"password"	TEXT NOT NULL,
			"rol"	TEXT NOT NULL,
			PRIMARY KEY("ID" AUTOINCREMENT)
		);
		`

	_, err = tx.ExecContext(ctx, createTableSQL)
	if err != nil {
		return fmt.Errorf("[Err_Creat_Table_Login]: %w", err)
	}

	defaults := []struct {
		user     string
		password string
		rol      string
	}{
		{user: "director", password: "$2a$10$Sglgmv9oipzpR4vnlLDRUeAwBohw7LP/Fi5daF.PirWeIATOtmV4S", rol: "director"},
		{user: "secretario", password: "1111", rol: "secretario"},
		{user: "profesor", password: "2222", rol: "profesor"},
	}

	insertSQL := `INSERT OR IGNORE INTO users (user, password, rol) VALUES (?,?,?);`
	for _, item := range defaults {
		_, err := tx.ExecContext(ctx, insertSQL, item.user, item.password, item.rol)
		if err != nil {
			return fmt.Errorf("[Err_Insert_Default_Data]: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("[Error_Confirm_Default_Data]: %w", err)
	}

	return nil
}

// Verifica si la contraseña coincide con el hash
func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// -------- Funcion Principal --------

func (l *LoginService) Login(nameInput string, passwordInput string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := l.initTable(ctx); err != nil {
		fmt.Println("[DEBUG initTable error]:", err)
		return false
	}

	fmt.Println("[DEBUG initTable]: tabla verificada/creada OK")
	//listUser := l.db.GetAllUser()

	// for i := range listUser {
	// 	fmt.Printf("Usuario [%d]: %+v\n", i, listUser[i])
	// }

	// for _, u := range listUser {
	// 	if u.Name == nameInput {

	// 		// Compara la contrasena ingresada por el Hash guardado (la contrasena encriptada)
	// 		match := checkPasswordHash(passwordInput, u.Password)

	// 		return match
	// 	}
	// }

	return false
}
