package backend

import (
	"atenea/backend/services"
	"context"
	"database/sql"
)

type BackendManager struct {
	Login       *services.LoginService
	Inscription *services.StudentInscriptionService
	Withdraw    *services.StudentWithdrawService
	Update      *services.StudentUpdateService
	Obtain      *services.StudentGetService
}

func NewBackendManager(db *sql.DB, ctx context.Context) *BackendManager {
	return &BackendManager{
		Login:       services.NewLoginService(db, ctx),
		Inscription: services.NewInscriptionService(db, ctx),
		Withdraw:    services.NewWithdrawService(db, ctx),
		Update:      services.NewUpdateService(db, ctx),
		Obtain:      services.NewGetService(db, ctx),
	}
}
