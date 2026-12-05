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
}

// NewLoginService crea una nueva instancia del servicio
func NewLoginService(db *sql.DB) *LoginService {
	return &LoginService{
		db: db,
	}
}

// --------------------------- Operaciones SQL -----------------------

func (l *LoginService) getAllUser() ([]dto.User, error) {
	var results []dto.User

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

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
	listUser, err := l.getAllUser()
	if err != nil {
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
