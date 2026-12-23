package admin

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tfi-yuvatha/backend/internal/auth"
	"tfi-yuvatha/backend/internal/moderation"
)

type Service struct {
	pool   *pgxpool.Pool
	filter *moderation.Filter
}

func NewService(pool *pgxpool.Pool, filter *moderation.Filter) *Service {
	if filter == nil {
		filter = moderation.DefaultFilter()
	}
	return &Service{pool: pool, filter: filter}
}

func writeAuditTx(ctx context.Context, tx pgx.Tx, adm *auth.User, action, entityType, entityID string, oldVal, newVal any, reason string) error {
	var oldJSON, newJSON []byte
	var err error
	if oldVal != nil {
		oldJSON, err = json.Marshal(oldVal)
		if err != nil {
			return err
		}
	}
	if newVal != nil {
		newJSON, err = json.Marshal(newVal)
		if err != nil {
			return err
		}
	}
	var rPtr *string
	if strings.TrimSpace(reason) != "" {
		r := strings.TrimSpace(reason)
		rPtr = &r
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO admin_audit_log (admin_id, admin_handle, action, entity_type, entity_id, old_value, new_value, reason)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8)
	`, adm.ID, adm.Handle, action, entityType, entityID, oldJSON, newJSON, rPtr)
	return err
}

func (s *Service) ListAudit(ctx context.Context, entityType string, limit int) ([]AuditLogItem, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	et := strings.TrimSpace(entityType)
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, admin_handle, action, entity_type, entity_id, old_value, new_value, reason, created_at
		FROM admin_audit_log
		WHERE ($1 = '' OR entity_type = $1)
		ORDER BY created_at DESC
		LIMIT $2
	`, et, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AuditLogItem, 0)
	for rows.Next() {
		var it AuditLogItem
		var oldRaw, newRaw []byte
		if err := rows.Scan(&it.ID, &it.AdminHandle, &it.Action, &it.EntityType, &it.EntityID, &oldRaw, &newRaw, &it.Reason, &it.CreatedAt); err != nil {
			return nil, err
		}
		if len(oldRaw) > 0 {
			_ = json.Unmarshal(oldRaw, &it.OldValue)
		}
		if len(newRaw) > 0 {
			_ = json.Unmarshal(newRaw, &it.NewValue)
		}
		out = append(out, it)
	}
	return out, rows.Err()
}