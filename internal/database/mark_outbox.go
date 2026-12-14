package database

import (
	"context"
	"fmt"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/google/uuid"
	"github.com/rvxt21/queueing-system/internal/database/gen/queueing/ticketing/table"
)

func markOutboxComplete(ctx context.Context, db qrm.Executable, id uuid.UUID) error {
	stmt := table.Outbox.UPDATE().
		SET(table.Outbox.PublishedAt.SET(postgres.NOW())).
		WHERE(table.Outbox.ID.EQ(postgres.UUID(id)))

	if _, err := stmt.ExecContext(ctx, db); err != nil {
		return fmt.Errorf("%w: %w", ErrMarkOutbox, err)
	}

	return nil
}

func markOutboxFailed(ctx context.Context, db qrm.Executable, id uuid.UUID, publishErr error) error {
	stmt := table.Outbox.UPDATE().
		SET(
			table.Outbox.Attempts.SET(table.Outbox.Attempts.ADD(postgres.Int(1))),
			table.Outbox.LastError.SET(postgres.String(publishErr.Error())),
		).
		WHERE(table.Outbox.ID.EQ(postgres.UUID(id)))

	if _, err := stmt.ExecContext(ctx, db); err != nil {
		return fmt.Errorf("%w: %w", ErrMarkOutbox, err)
	}

	return nil
}
