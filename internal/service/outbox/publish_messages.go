package outbox

import (
	"context"
	"log/slog"

	"github.com/rvxt21/queueing-system/internal/domain"
)

func (w *Worker) publishMessages(ctx context.Context) {
	err := w.repo.PublishOutboxMessages(ctx, w.batchSize, func(msg *domain.Outbox) error {
		if err := w.br.Publish(ctx, msg); err != nil {
			w.log.Error("publish outbox event", slog.Any("id", msg.ID), slog.Any("err", err))
			return err
		}

		return nil
	})
	if err != nil && ctx.Err() == nil {
		w.log.Error("process outbox events", slog.Any("err", err))
	}
}
