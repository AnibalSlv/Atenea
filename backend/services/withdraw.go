package services

import (
	"atenea/backend/database"
	"context"
	"database/sql"
)

type StudentWithdrawService struct {
	db  *sql.DB
	ctx context.Context
}

func NewWithdrawService(db *sql.DB, ctx context.Context) *StudentWithdrawService {
	return &StudentWithdrawService{
		db:  db,
		ctx: ctx,
	}
}

func (u *StudentWithdrawService) DeleteStudent(student database.Student, acceptanceLetter bool) (bool, error) {
	// result := u.db.DeleteStudent(student)
	// if !result {
	// 	return false, fmt.Errorf("Estudiante no encontrado")
	// }
	return true, nil
}
