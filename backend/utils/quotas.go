package utils

import (
	"atenea/backend/dto"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func ReduceQuota(ctx context.Context, tx *sql.Tx, student dto.Student) error {
	var quota int

	selectClash := `SELECT quotas FROM classroom WHERE ID = ?`
	err := tx.QueryRowContext(ctx, selectClash, student.ClassroomFK.ID).Scan(&quota)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("[Err_Classroom_Not_Found]: id %d", student.ClassroomFK.ID)
		}
		if student.ClassroomFK.ID <= 0 {
			return fmt.Errorf("aula no válida")
		}
		return fmt.Errorf("[Err_Query_Classroom]: %w", err)
	}

	if quota <= 0 {
		return fmt.Errorf("[Err_quota_limit]")
	}

	updateClash := `UPDATE classroom SET quotas = quotas - 1 WHERE ID = ? AND quotas > 0`

	res, err := tx.ExecContext(ctx, updateClash, student.ClassroomFK.ID)
	if err != nil {
		return fmt.Errorf("[Err_Update_classroom]: %w", err)
	}

	rows, err := res.RowsAffected()
	if err == nil && rows == 0 {
		return fmt.Errorf("[Err_quota_limit]")
	}

	return nil
}

func UpQuota(ctx context.Context, tx *sql.Tx, student dto.Student) error {

	updateClash := `UPDATE classroom SET quotas = quotas + 1 WHERE ID = ? AND quotas < quotas_max`

	_, err := tx.ExecContext(ctx, updateClash, student.ClassroomFK.ID)
	if err != nil {
		return fmt.Errorf("[Err_Update_classroom]: %w", err)
	}

	return nil
}
