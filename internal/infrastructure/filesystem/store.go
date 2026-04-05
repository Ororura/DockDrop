package filesystem

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"share-qr/internal/domain"
	"share-qr/internal/usecase"
)

type Store struct {
	root string
}

type emptyReadSeekCloser struct{}

func (emptyReadSeekCloser) Read([]byte) (int, error)       { return 0, io.EOF }
func (emptyReadSeekCloser) Seek(int64, int) (int64, error) { return 0, nil }
func (emptyReadSeekCloser) Close() error                   { return nil }

func NewStore(root string) *Store {
	return &Store{root: filepath.Clean(root)}
}

func (s *Store) List(ctx context.Context, relativePath string) (domain.Directory, error) {
	target, err := s.resolveExisting(relativePath)
	if err != nil {
		return domain.Directory{}, err
	}

	entries, err := os.ReadDir(target)
	if err != nil {
		return domain.Directory{}, mapError(err)
	}

	result := domain.Directory{
		Path:       relativePath,
		ParentPath: domain.ParentPath(relativePath),
		Entries:    make([]domain.Entry, 0, len(entries)),
	}

	for _, item := range entries {
		if item.Type()&os.ModeSymlink != 0 {
			continue
		}

		info, err := item.Info()
		if err != nil {
			return domain.Directory{}, mapError(err)
		}

		childPath, err := domain.JoinRelative(relativePath, item.Name())
		if err != nil {
			return domain.Directory{}, err
		}
		result.Entries = append(result.Entries, domain.Entry{
			Name:         item.Name(),
			RelativePath: childPath,
			IsDir:        info.IsDir(),
			Size:         info.Size(),
			ModTime:      info.ModTime(),
		})
	}

	return result, nil
}

func (s *Store) Stat(ctx context.Context, relativePath string) (domain.Entry, error) {
	if relativePath == "" {
		info, err := os.Stat(s.root)
		if err != nil {
			return domain.Entry{}, mapError(err)
		}
		return domain.Entry{
			Name:         filepath.Base(s.root),
			RelativePath: "",
			IsDir:        info.IsDir(),
			Size:         info.Size(),
			ModTime:      info.ModTime(),
		}, nil
	}

	target, err := s.resolveExisting(relativePath)
	if err != nil {
		return domain.Entry{}, err
	}

	info, err := os.Stat(target)
	if err != nil {
		return domain.Entry{}, mapError(err)
	}

	return domain.Entry{
		Name:         filepath.Base(target),
		RelativePath: relativePath,
		IsDir:        info.IsDir(),
		Size:         info.Size(),
		ModTime:      info.ModTime(),
	}, nil
}

func (s *Store) Open(ctx context.Context, relativePath string) (usecase.DownloadResource, error) {
	target, err := s.resolveExisting(relativePath)
	if err != nil {
		return usecase.DownloadResource{}, err
	}

	file, err := os.Open(target)
	if err != nil {
		return usecase.DownloadResource{}, mapError(err)
	}

	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return usecase.DownloadResource{}, mapError(err)
	}

	return usecase.DownloadResource{
		Entry: domain.Entry{
			Name:         filepath.Base(target),
			RelativePath: relativePath,
			IsDir:        info.IsDir(),
			Size:         info.Size(),
			ModTime:      info.ModTime(),
		},
		Reader: func() usecase.ReadSeekCloser {
			if info.IsDir() {
				_ = file.Close()
				return emptyReadSeekCloser{}
			}
			return file
		}(),
	}, nil
}

func (s *Store) Save(ctx context.Context, relativePath string, src io.Reader) (domain.Entry, error) {
	parentDir, target, err := s.resolveForCreate(relativePath)
	if err != nil {
		return domain.Entry{}, err
	}

	if _, err := os.Lstat(target); err == nil {
		return domain.Entry{}, domain.ErrConflict
	} else if !errors.Is(err, fs.ErrNotExist) {
		return domain.Entry{}, mapError(err)
	}

	temp, err := os.CreateTemp(parentDir, ".upload-*")
	if err != nil {
		return domain.Entry{}, fmt.Errorf("create temp file: %w", err)
	}
	tempName := temp.Name()
	defer func() {
		_ = temp.Close()
		_ = os.Remove(tempName)
	}()

	if err := temp.Chmod(0o644); err != nil {
		return domain.Entry{}, fmt.Errorf("chmod temp file: %w", err)
	}

	if _, err := io.Copy(temp, &contextReader{ctx: ctx, r: src}); err != nil {
		return domain.Entry{}, mapError(err)
	}
	if err := temp.Sync(); err != nil {
		return domain.Entry{}, fmt.Errorf("sync temp file: %w", err)
	}
	if err := temp.Close(); err != nil {
		return domain.Entry{}, fmt.Errorf("close temp file: %w", err)
	}

	if err := os.Rename(tempName, target); err != nil {
		return domain.Entry{}, mapError(err)
	}

	info, err := os.Stat(target)
	if err != nil {
		return domain.Entry{}, mapError(err)
	}

	return domain.Entry{
		Name:         filepath.Base(target),
		RelativePath: relativePath,
		IsDir:        false,
		Size:         info.Size(),
		ModTime:      info.ModTime(),
	}, nil
}

func (s *Store) CreateFolder(ctx context.Context, relativePath string) error {
	parentDir, target, err := s.resolveForCreate(relativePath)
	if err != nil {
		return err
	}

	if !s.withinRoot(parentDir) || !s.withinRoot(target) {
		return domain.ErrForbidden
	}

	if _, err := os.Lstat(target); err == nil {
		return domain.ErrConflict
	} else if !errors.Is(err, fs.ErrNotExist) {
		return mapError(err)
	}

	if err := os.Mkdir(target, 0o755); err != nil {
		return mapError(err)
	}
	return nil
}

func (s *Store) Delete(ctx context.Context, relativePath string) error {
	target, err := s.resolveExisting(relativePath)
	if err != nil {
		return err
	}
	if target == s.root {
		return domain.ErrInvalidOperation
	}
	if err := os.RemoveAll(target); err != nil {
		return mapError(err)
	}
	return nil
}

func (s *Store) WriteZip(ctx context.Context, relativePath string, dst io.Writer) error {
	target, err := s.resolveExisting(relativePath)
	if err != nil {
		return err
	}

	info, err := os.Stat(target)
	if err != nil {
		return mapError(err)
	}
	if !info.IsDir() {
		return domain.ErrNotDirectory
	}

	writer := zip.NewWriter(dst)
	defer writer.Close()

	walkRoot := filepath.Dir(target)
	return filepath.WalkDir(target, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return mapError(walkErr)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if entry.Type()&os.ModeSymlink != 0 {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return mapError(err)
		}

		relative, err := filepath.Rel(walkRoot, current)
		if err != nil {
			return fmt.Errorf("zip relative path: %w", err)
		}
		relative = filepath.ToSlash(relative)

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return fmt.Errorf("zip header: %w", err)
		}
		header.Name = relative
		if info.IsDir() && !strings.HasSuffix(header.Name, "/") {
			header.Name += "/"
		}
		header.Method = zip.Deflate

		out, err := writer.CreateHeader(header)
		if err != nil {
			return fmt.Errorf("zip create header: %w", err)
		}
		if info.IsDir() {
			return nil
		}

		file, err := os.Open(current)
		if err != nil {
			return mapError(err)
		}
		defer file.Close()

		if _, err := io.Copy(out, &contextReader{ctx: ctx, r: file}); err != nil {
			return mapError(err)
		}
		return nil
	})
}

func (s *Store) resolveExisting(relativePath string) (string, error) {
	if relativePath == "" {
		return s.root, nil
	}

	candidate, err := s.joinRelative(relativePath)
	if err != nil {
		return "", err
	}

	resolved, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", mapError(err)
	}
	if !s.withinRoot(resolved) {
		return "", domain.ErrForbidden
	}
	return resolved, nil
}

func (s *Store) resolveForCreate(relativePath string) (string, string, error) {
	cleaned, err := domain.CleanRelativePath(relativePath)
	if err != nil {
		return "", "", err
	}
	if cleaned == "" {
		return "", "", domain.ErrInvalidPath
	}

	parentPath := domain.ParentPath(cleaned)
	parentDir, err := s.resolveExisting(parentPath)
	if err != nil {
		return "", "", err
	}

	target := filepath.Join(parentDir, filepath.Base(filepath.FromSlash(cleaned)))
	target = filepath.Clean(target)
	if !s.withinRoot(target) {
		return "", "", domain.ErrForbidden
	}
	return parentDir, target, nil
}

func (s *Store) joinRelative(relativePath string) (string, error) {
	cleaned, err := domain.CleanRelativePath(relativePath)
	if err != nil {
		return "", err
	}
	target := filepath.Join(s.root, filepath.FromSlash(cleaned))
	target = filepath.Clean(target)
	if !s.withinRoot(target) {
		return "", domain.ErrForbidden
	}
	return target, nil
}

func (s *Store) withinRoot(target string) bool {
	if target == s.root {
		return true
	}
	return strings.HasPrefix(target, s.root+string(filepath.Separator))
}

func mapError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, domain.ErrConflict),
		errors.Is(err, domain.ErrExpired),
		errors.Is(err, domain.ErrForbidden),
		errors.Is(err, domain.ErrInvalidOperation),
		errors.Is(err, domain.ErrInvalidPath),
		errors.Is(err, domain.ErrNotDirectory):
		return err
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return err
	case errors.Is(err, fs.ErrNotExist):
		return domain.ErrNotFound
	case errors.Is(err, fs.ErrExist):
		return domain.ErrConflict
	case errors.Is(err, fs.ErrPermission):
		return domain.ErrForbidden
	case errors.Is(err, syscall.ENOTDIR):
		return domain.ErrNotDirectory
	default:
		return err
	}
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (c *contextReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}
