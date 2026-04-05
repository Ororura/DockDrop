package usecase

import (
	"context"
	"io"
	"time"

	"share-qr/internal/domain"
)

type ReadSeekCloser interface {
	io.Reader
	io.Seeker
	io.Closer
}

type DownloadResource struct {
	Entry  domain.Entry
	Reader ReadSeekCloser
}

type FileStore interface {
	List(ctx context.Context, relativePath string) (domain.Directory, error)
	Stat(ctx context.Context, relativePath string) (domain.Entry, error)
	Open(ctx context.Context, relativePath string) (DownloadResource, error)
	Save(ctx context.Context, relativePath string, src io.Reader) (domain.Entry, error)
	CreateFolder(ctx context.Context, relativePath string) error
	Delete(ctx context.Context, relativePath string) error
	WriteZip(ctx context.Context, relativePath string, dst io.Writer) error
}

type ShareStore interface {
	Save(ctx context.Context, share domain.Share) error
	Get(ctx context.Context, token string) (domain.Share, error)
	Delete(ctx context.Context, token string) error
}

type TokenGenerator interface {
	NewToken(size int) (string, error)
}

type Clock interface {
	Now() time.Time
}
