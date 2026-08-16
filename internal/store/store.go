package store

import (
	"context"
	"time"

	"github.com/example/linkhub/internal/model"
)

type LinkStore interface {
	Create(ctx context.Context, link *model.Link) error
	GetByID(ctx context.Context, id string) (*model.Link, error)
	GetByCode(ctx context.Context, code string) (*model.Link, error)
	Update(ctx context.Context, link *model.Link) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter model.LinkFilter) ([]*model.Link, error)
	Count(ctx context.Context, filter model.LinkFilter) (int, error)
	Stats(ctx context.Context) (*model.LinkStats, error)
	Close() error
}

// ClickStore manages click event records.
type ClickStore interface {
	Record(ctx context.Context, ev *model.ClickEvent) error
	List(ctx context.Context, f model.ClickFilter) ([]*model.ClickEvent, error)
	DeleteBefore(ctx context.Context, before time.Time) (int, error)
	Close() error
}
