package database

import (
	"context"
	"database/sql"

	"github.com/rvxt21/queueing-system/internal/domain"
)

func (p *Postgres) PublishOutboxMessages(
	ctx context.Context,
	limit int64,
	publishFn func(msg *domain.Outbox) error,
) error {
	return p.withTx(ctx, func(tx *sql.Tx) error {
		msgs, err := lockOutboxes(ctx, tx, limit)
		if err != nil {
			return err
		}

		for i := range msgs {
			msg := &msgs[i]

			if pubErr := publishFn(msg); pubErr != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}

				return markOutboxFailed(ctx, tx, msg.ID, pubErr)
			}

			if err := markOutboxComplete(ctx, tx, msg.ID); err != nil {
				return err
			}
		}

		return nil
	})
}
