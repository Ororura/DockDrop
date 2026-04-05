package usecase

import (
	"context"
	"errors"
	"io"
	"sort"
	"strings"
	"time"

	"share-qr/internal/domain"
)

const defaultShareTTL = 24 * time.Hour

type Service struct {
	files  FileStore
	shares ShareStore
	tokens TokenGenerator
	clock  Clock
}

func NewService(files FileStore, shares ShareStore, tokens TokenGenerator, clock Clock) *Service {
	return &Service{
		files:  files,
		shares: shares,
		tokens: tokens,
		clock:  clock,
	}
}

func (s *Service) Browse(ctx context.Context, relativePath string) (domain.Directory, error) {
	cleaned, err := domain.CleanRelativePath(relativePath)
	if err != nil {
		return domain.Directory{}, err
	}

	dir, err := s.files.List(ctx, cleaned)
	if err != nil {
		return domain.Directory{}, err
	}

	sort.Slice(dir.Entries, func(i, j int) bool {
		left := dir.Entries[i]
		right := dir.Entries[j]
		if left.IsDir != right.IsDir {
			return left.IsDir
		}
		return strings.ToLower(left.Name) < strings.ToLower(right.Name)
	})

	return dir, nil
}

func (s *Service) GetEntry(ctx context.Context, relativePath string) (domain.Entry, error) {
	cleaned, err := domain.CleanRelativePath(relativePath)
	if err != nil {
		return domain.Entry{}, err
	}
	return s.files.Stat(ctx, cleaned)
}

func (s *Service) Download(ctx context.Context, relativePath string) (DownloadResource, error) {
	cleaned, err := domain.CleanRelativePath(relativePath)
	if err != nil {
		return DownloadResource{}, err
	}

	resource, err := s.files.Open(ctx, cleaned)
	if err != nil {
		return DownloadResource{}, err
	}
	if resource.Entry.IsDir {
		_ = resource.Reader.Close()
		return DownloadResource{}, domain.ErrIsDirectory
	}

	return resource, nil
}

func (s *Service) Upload(ctx context.Context, directoryPath, rawName string, src io.Reader) (domain.Entry, error) {
	dirPath, err := domain.CleanRelativePath(directoryPath)
	if err != nil {
		return domain.Entry{}, err
	}

	dirEntry, err := s.files.Stat(ctx, dirPath)
	if err != nil {
		return domain.Entry{}, err
	}
	if !dirEntry.IsDir {
		return domain.Entry{}, domain.ErrNotDirectory
	}

	name, err := domain.SanitizeUploadName(rawName)
	if err != nil {
		return domain.Entry{}, err
	}

	target, err := domain.JoinRelative(dirPath, name)
	if err != nil {
		return domain.Entry{}, err
	}

	return s.files.Save(ctx, target, src)
}

func (s *Service) CreateFolder(ctx context.Context, directoryPath, name string) error {
	dirPath, err := domain.CleanRelativePath(directoryPath)
	if err != nil {
		return err
	}

	dirEntry, err := s.files.Stat(ctx, dirPath)
	if err != nil {
		return err
	}
	if !dirEntry.IsDir {
		return domain.ErrNotDirectory
	}

	target, err := domain.JoinRelative(dirPath, strings.TrimSpace(name))
	if err != nil {
		return err
	}

	return s.files.CreateFolder(ctx, target)
}

func (s *Service) Delete(ctx context.Context, relativePath string) error {
	cleaned, err := domain.CleanRelativePath(relativePath)
	if err != nil {
		return err
	}
	if cleaned == "" {
		return domain.ErrInvalidOperation
	}
	return s.files.Delete(ctx, cleaned)
}

func (s *Service) CreateShare(ctx context.Context, relativePath string, ttl time.Duration) (domain.Share, error) {
	cleaned, err := domain.CleanRelativePath(relativePath)
	if err != nil {
		return domain.Share{}, err
	}
	if cleaned == "" {
		return domain.Share{}, domain.ErrInvalidOperation
	}

	if _, err := s.files.Stat(ctx, cleaned); err != nil {
		return domain.Share{}, err
	}

	if ttl <= 0 {
		ttl = defaultShareTTL
	}

	var lastErr error
	for range 5 {
		token, err := s.tokens.NewToken(18)
		if err != nil {
			return domain.Share{}, err
		}

		share := domain.Share{
			Token:        token,
			RelativePath: cleaned,
			ExpiresAt:    s.clock.Now().Add(ttl),
		}

		if err := s.shares.Save(ctx, share); err != nil {
			if errors.Is(err, domain.ErrConflict) {
				lastErr = err
				continue
			}
			return domain.Share{}, err
		}

		return share, nil
	}

	if lastErr == nil {
		lastErr = domain.ErrConflict
	}
	return domain.Share{}, lastErr
}

func (s *Service) ResolveShare(ctx context.Context, token string) (domain.Share, domain.Entry, error) {
	share, err := s.shares.Get(ctx, token)
	if err != nil {
		return domain.Share{}, domain.Entry{}, err
	}

	if share.Expired(s.clock.Now()) {
		_ = s.shares.Delete(ctx, token)
		return domain.Share{}, domain.Entry{}, domain.ErrExpired
	}

	entry, err := s.files.Stat(ctx, share.RelativePath)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			_ = s.shares.Delete(ctx, token)
		}
		return domain.Share{}, domain.Entry{}, err
	}

	return share, entry, nil
}

func (s *Service) DownloadShared(ctx context.Context, token string) (domain.Share, DownloadResource, error) {
	share, entry, err := s.ResolveShare(ctx, token)
	if err != nil {
		return domain.Share{}, DownloadResource{}, err
	}
	if entry.IsDir {
		return share, DownloadResource{}, domain.ErrIsDirectory
	}

	resource, err := s.files.Open(ctx, share.RelativePath)
	if err != nil {
		return domain.Share{}, DownloadResource{}, err
	}

	return share, resource, nil
}

func (s *Service) WriteZip(ctx context.Context, relativePath string, dst io.Writer) (string, error) {
	cleaned, err := domain.CleanRelativePath(relativePath)
	if err != nil {
		return "", err
	}
	if cleaned == "" {
		return "", domain.ErrInvalidOperation
	}

	entry, err := s.files.Stat(ctx, cleaned)
	if err != nil {
		return "", err
	}
	if !entry.IsDir {
		return "", domain.ErrNotDirectory
	}

	if err := s.files.WriteZip(ctx, cleaned, dst); err != nil {
		return "", err
	}

	name := domain.BaseName(cleaned)
	if name == "" {
		name = "archive"
	}
	return name + ".zip", nil
}

func (s *Service) WriteSharedZip(ctx context.Context, token string, dst io.Writer) (domain.Share, string, error) {
	share, entry, err := s.ResolveShare(ctx, token)
	if err != nil {
		return domain.Share{}, "", err
	}
	if !entry.IsDir {
		return domain.Share{}, "", domain.ErrNotDirectory
	}

	name, err := s.WriteZip(ctx, share.RelativePath, dst)
	if err != nil {
		return domain.Share{}, "", err
	}
	return share, name, nil
}
