package usecase

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"share-qr/internal/domain"
)

type fakeClock struct {
	now time.Time
}

func (f fakeClock) Now() time.Time { return f.now }

type fakeTokenGenerator struct {
	token string
	err   error
}

func (f fakeTokenGenerator) NewToken(size int) (string, error) {
	return f.token, f.err
}

type nopReadSeekCloser struct {
	*bytes.Reader
}

func (n nopReadSeekCloser) Close() error { return nil }

type fakeFileStore struct {
	entries map[string]domain.Entry
	saved   []string
	deleted []string
}

func (f *fakeFileStore) List(ctx context.Context, relativePath string) (domain.Directory, error) {
	entry, ok := f.entries[relativePath]
	if !ok {
		return domain.Directory{}, domain.ErrNotFound
	}
	if !entry.IsDir {
		return domain.Directory{}, domain.ErrNotDirectory
	}
	return domain.Directory{Path: relativePath}, nil
}

func (f *fakeFileStore) Stat(ctx context.Context, relativePath string) (domain.Entry, error) {
	entry, ok := f.entries[relativePath]
	if !ok {
		return domain.Entry{}, domain.ErrNotFound
	}
	return entry, nil
}

func (f *fakeFileStore) Open(ctx context.Context, relativePath string) (DownloadResource, error) {
	entry, err := f.Stat(ctx, relativePath)
	if err != nil {
		return DownloadResource{}, err
	}
	return DownloadResource{
		Entry:  entry,
		Reader: nopReadSeekCloser{Reader: bytes.NewReader([]byte("hello"))},
	}, nil
}

func (f *fakeFileStore) Save(ctx context.Context, relativePath string, src io.Reader) (domain.Entry, error) {
	body, err := io.ReadAll(src)
	if err != nil {
		return domain.Entry{}, err
	}
	entry := domain.Entry{Name: domain.BaseName(relativePath), RelativePath: relativePath, Size: int64(len(body))}
	f.entries[relativePath] = entry
	f.saved = append(f.saved, relativePath)
	return entry, nil
}

func (f *fakeFileStore) CreateFolder(ctx context.Context, relativePath string) error {
	f.entries[relativePath] = domain.Entry{Name: domain.BaseName(relativePath), RelativePath: relativePath, IsDir: true}
	return nil
}

func (f *fakeFileStore) Delete(ctx context.Context, relativePath string) error {
	f.deleted = append(f.deleted, relativePath)
	delete(f.entries, relativePath)
	return nil
}

func (f *fakeFileStore) WriteZip(ctx context.Context, relativePath string, dst io.Writer) error {
	_, err := dst.Write([]byte("zip"))
	return err
}

type fakeShareStore struct {
	items map[string]domain.Share
}

func (f *fakeShareStore) Save(ctx context.Context, share domain.Share) error {
	if _, exists := f.items[share.Token]; exists {
		return domain.ErrConflict
	}
	f.items[share.Token] = share
	return nil
}

func (f *fakeShareStore) Get(ctx context.Context, token string) (domain.Share, error) {
	share, ok := f.items[token]
	if !ok {
		return domain.Share{}, domain.ErrNotFound
	}
	return share, nil
}

func (f *fakeShareStore) Delete(ctx context.Context, token string) error {
	delete(f.items, token)
	return nil
}

func TestUploadSanitizesName(t *testing.T) {
	t.Parallel()

	files := &fakeFileStore{
		entries: map[string]domain.Entry{
			"": {IsDir: true},
		},
	}
	service := NewService(files, &fakeShareStore{items: map[string]domain.Share{}}, fakeTokenGenerator{token: "token"}, fakeClock{now: time.Now()})

	entry, err := service.Upload(context.Background(), "", `nested\photo.jpg`, strings.NewReader("data"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if entry.RelativePath != "photo.jpg" {
		t.Fatalf("got %q want %q", entry.RelativePath, "photo.jpg")
	}
}

func TestDeleteRootRejected(t *testing.T) {
	t.Parallel()

	service := NewService(&fakeFileStore{entries: map[string]domain.Entry{"": {IsDir: true}}}, &fakeShareStore{items: map[string]domain.Share{}}, fakeTokenGenerator{token: "token"}, fakeClock{now: time.Now()})
	err := service.Delete(context.Background(), "")
	if !errors.Is(err, domain.ErrInvalidOperation) {
		t.Fatalf("got %v want %v", err, domain.ErrInvalidOperation)
	}
}

func TestResolveShareExpires(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	files := &fakeFileStore{
		entries: map[string]domain.Entry{
			"file.txt": {Name: "file.txt", RelativePath: "file.txt"},
		},
	}
	shares := &fakeShareStore{
		items: map[string]domain.Share{
			"abc": {
				Token:        "abc",
				RelativePath: "file.txt",
				ExpiresAt:    now.Add(-time.Minute),
			},
		},
	}
	service := NewService(files, shares, fakeTokenGenerator{token: "token"}, fakeClock{now: now})

	_, _, err := service.ResolveShare(context.Background(), "abc")
	if !errors.Is(err, domain.ErrExpired) {
		t.Fatalf("got %v want %v", err, domain.ErrExpired)
	}
}
