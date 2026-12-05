package services

import (
	"database/sql"
)

type StudentGetService struct {
	db *sql.DB
}

func NewGetService(db *sql.DB) *StudentGetService {
	return &StudentGetService{
		db: db,
	}
}
