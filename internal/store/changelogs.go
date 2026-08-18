package store

import (
	"context"

	"campus-lost-found/internal/model"
)

func (r *repo) AppendChangeLogs(ctx context.Context, logs []model.ChangeLog) error {
	for _, l := range logs {
		if _, err := r.ex.ExecContext(ctx, `INSERT INTO changelogs
			(entity_type,entity_id,field,old_value,new_value,operation,operator_id,operator_name,reason,created_at)
			VALUES (?,?,?,?,?,?,?,?,?,?)`,
			l.EntityType, l.EntityID, l.Field, l.OldValue, l.NewValue, l.Operation,
			l.OperatorID, l.OperatorName, l.Reason, formatTime(l.CreatedAt)); err != nil {
			return err
		}
	}
	return nil
}

func (r *repo) ListChangeLogs(ctx context.Context, entityType string, entityID int64) ([]model.ChangeLog, error) {
	rows, err := r.ex.QueryContext(ctx, `SELECT id,entity_type,entity_id,field,old_value,new_value,operation,operator_id,operator_name,reason,created_at FROM changelogs WHERE entity_type=? AND entity_id=? ORDER BY id ASC`, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ChangeLog
	for rows.Next() {
		var l model.ChangeLog
		var createdAt string
		if err := rows.Scan(&l.ID, &l.EntityType, &l.EntityID, &l.Field, &l.OldValue, &l.NewValue,
			&l.Operation, &l.OperatorID, &l.OperatorName, &l.Reason, &createdAt); err != nil {
			return nil, err
		}
		l.CreatedAt = parseTime(createdAt)
		out = append(out, l)
	}
	return out, rows.Err()
}
