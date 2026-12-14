package outbox

import (
	"context"

	"github.com/rvxt21/queueing-system/internal/domain"
)

type Repository interface {
	PublishOutboxMessages(
		ctx context.Context,
		limit int64,
		publishFn func(msg *domain.Outbox) error,
	) error
}

type Broker interface {
	Publish(ctx context.Context, msg *domain.Outbox) error
}
