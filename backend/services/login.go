package services

import (
	"atenea/backend/dto"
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
	// sql.tx Agrupa todas las transacciones para ejecutarlas en un commit, asi si hay un error
	// falla todo
	tx, err := l.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("[Error_Data_Default]: %w", err)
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
		return fmt.Errorf("[Err_Creat_Table_Login]: %w", err)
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

func (l *LoginService) getAllUser(ctx context.Context) ([]dto.User, error) {
	var results []dto.User

	query := `SELECT ID, name, password, rol FROM users`
	rows, err := l.db.QueryContext(ctx, query)

	if err != nil {
		return nil, fmt.Errorf("[Err_Acces_Data_1]: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var user dto.User

		err := rows.Scan(&user.ID, &user.Name, &user.Password, &user.Rol)
		if err != nil {
			return nil, fmt.Errorf("[Err_Acces_Data_2]: %w", err)
		}

		results = append(results, user)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("[Err_Acces_Data_3]: %w", rows.Err())
	}

	return results, nil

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

	listUser, err := l.getAllUser(ctx)
	if err != nil {
		fmt.Println("[Error_Db]: %w", err)
		return false
	}

	for _, u := range listUser {
		if u.Name == nameInput {

			// Compara la contrasena ingresada por el Hash guardado (la contrasena encriptada)
			match := checkPasswordHash(passwordInput, u.Password)

			return match
		}
	}

	return false
}
