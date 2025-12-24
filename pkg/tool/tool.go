package tool

import (
	"context"

	"github.com/google/jsonschema-go/jsonschema"
)

type Provider interface {
	Tools(ctx context.Context) ([]Tool, error)
}

type Tool struct {
	Name        string
	Description string

	Schema *Schema

	Meta map[string]any

	Call CallHandler
}

type Schema = jsonschema.Schema

type CallHandler = func(ctx context.Context, args map[string]any) (any, error)
