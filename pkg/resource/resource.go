package resource

import (
	"context"
)

type ReadHandler func(ctx context.Context) (any, error)

type Resource struct {
	URI string

	Name        string
	Description string

	ContentType string

	Meta map[string]any

	Read ReadHandler
}
