package utils

import (
	"atenea/backend/dto"
	"context"
	"database/sql"
	"fmt"
)

func ReduceQuota(ctx context.Context, tx *sql.Tx, student dto.Student) error {
	var quota int

	selectClash := `SELECT quotas FROM clashroom WHERE ID ?`
	err := tx.QueryRowContext(ctx, selectClash, student.Clashroom.ID).Scan(&quota)

	if quota <= 0 {
		return fmt.Errorf("[Err_quota_limit]")
	}

	updateClash := `UPDATE clashroom SET quotas = quotas - 1 WHERE ID = ? AND quotas > 0`

	_, err = tx.ExecContext(ctx, updateClash, student.Clashroom.ID)
	if err != nil {
		return fmt.Errorf("[Err_Update_Clashroom]: %w", err)
	}

	return nil
}

func UpQuota(ctx context.Context, tx *sql.Tx, student dto.Student) error {

	updateClash := `UPDATE clashroom SET quotas = quotas + 1 WHERE ID = ? AND quotas < quotas_max`

	_, err := tx.ExecContext(ctx, updateClash, student.Clashroom.ID)
	if err != nil {
		return fmt.Errorf("[Err_Update_Clashroom]: %w", err)
	}

	return nil
}
