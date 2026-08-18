package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"strconv"
	"time"

	"campus-lost-found/internal/model"
)

// ExportChangeLogsCSV serializes an item's audit trail to CSV bytes.
// The first column set covers the changelog rows themselves.
func (s *Service) ExportChangeLogsCSV(ctx context.Context, itemID int64) ([]byte, error) {
	if _, err := s.store.GetItem(ctx, itemID); err != nil {
		return nil, mapErr(err, "item")
	}
	logs, err := s.store.ListChangeLogs(ctx, model.EntityItem, itemID)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	header := []string{"id", "entity_type", "entity_id", "field", "old_value", "new_value",
		"operation", "operator_id", "operator_name", "reason", "created_at"}
	if err := w.Write(header); err != nil {
		return nil, err
	}
	for _, l := range logs {
		row := []string{
			strconv.FormatInt(l.ID, 10),
			l.EntityType,
			strconv.FormatInt(l.EntityID, 10),
			l.Field,
			l.OldValue,
			l.NewValue,
			l.Operation,
			l.OperatorID,
			l.OperatorName,
			l.Reason,
			l.CreatedAt.UTC().Format(time.RFC3339),
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
