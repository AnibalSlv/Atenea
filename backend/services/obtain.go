package services

import (
	"context"
	"database/sql"
)

type StudentGetService struct {
	db  *sql.DB
	ctx context.Context
}

func NewGetService(db *sql.DB, ctx context.Context) *StudentGetService {
	return &StudentGetService{
		db:  db,
		ctx: ctx,
	}
}
