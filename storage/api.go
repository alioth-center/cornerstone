package storage

import (
	"bytes"
	"context"
)

type Storage interface {
	ReadFile(ctx context.Context, path string) (content *bytes.Buffer, err error)
	WriteFile(ctx context.Context, path string, content *bytes.Buffer) (err error)
	Exists(ctx context.Context, path string) (exist bool, err error)
	ListFiles(ctx context.Context, prefix string) (files []string, err error)
}
