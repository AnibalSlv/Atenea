package backend

import (
	"atenea/backend/services"
	"database/sql"
)

type BackendManager struct {
	Login       *services.LoginService
	Inscription *services.StudentInscriptionService
	Withdraw    *services.StudentWithdrawService
	Update      *services.StudentUpdateService
	Obtain      *services.StudentGetService
}

func NewBackendManager(db *sql.DB) *BackendManager {
	return &BackendManager{
		Login:       services.NewLoginService(db),
		Inscription: services.NewInscriptionService(db),
		Withdraw:    services.NewWithdrawService(db),
		Update:      services.NewUpdateService(db),
		Obtain:      services.NewGetService(db),
	}
}
