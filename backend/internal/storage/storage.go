// Package storage saves uploaded files. LocalStorage writes under UPLOAD_DIR;
// files are served by the router at /uploads/<path>.
package storage

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// MaxFileSize is the maximum accepted upload size (8 MB).
const MaxFileSize = 8 << 20

// URLPrefix is the public path prefix of stored files.
const URLPrefix = "/uploads/"

// Errors returned by Save.
var (
	ErrTooLarge        = errors.New("storage: fișierul depășește 8 MB")
	ErrUnsupportedType = errors.New("storage: sunt acceptate doar imagini JPG, PNG sau WEBP")
	ErrInvalidPath     = errors.New("storage: invalid path")
)

// AllowedTypes maps accepted (sniffed) MIME types to file extensions.
var AllowedTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// Storage stores files. Save returns the public path ("/uploads/<dir>/<uuid>.<ext>"),
// which is what should be stored in DB url columns (serializers make it absolute).
type Storage interface {
	Save(ctx context.Context, dir, filename string, r io.Reader) (path string, err error)
	Delete(path string) error
}

// LocalStorage stores files on disk under Root.
type LocalStorage struct {
	Root string
}

// NewLocal creates the root directory and returns a LocalStorage.
func NewLocal(root string) (*LocalStorage, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("storage: %w", err)
	}
	return &LocalStorage{Root: root}, nil
}

// DetectType sniffs the content type of the first bytes of a file.
func DetectType(head []byte) string {
	ct := http.DetectContentType(head)
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = ct[:i]
	}
	return ct
}

// Save validates the content (jpg/png/webp by magic bytes, ≤ 8 MB) and writes it
// as <Root>/<dir>/<uuid><ext>. filename is only informative (the extension is
// derived from the sniffed type).
func (s *LocalStorage) Save(ctx context.Context, dir, filename string, r io.Reader) (string, error) {
	_ = filename
	dir = path.Clean("/" + filepath.ToSlash(dir))[1:]
	if strings.Contains(dir, "..") {
		return "", ErrInvalidPath
	}
	br := bufio.NewReaderSize(r, 512)
	head, err := br.Peek(512)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, bufio.ErrBufferFull) {
		return "", err
	}
	ext, ok := AllowedTypes[DetectType(head)]
	if !ok {
		return "", ErrUnsupportedType
	}
	rel := path.Join(dir, uuid.NewString()+ext)
	full := filepath.Join(s.Root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", err
	}
	f, err := os.Create(full)
	if err != nil {
		return "", err
	}
	n, err := io.Copy(f, io.LimitReader(br, MaxFileSize+1))
	cerr := f.Close()
	if err == nil {
		err = cerr
	}
	if err == nil && n > MaxFileSize {
		err = ErrTooLarge
	}
	if err == nil && ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		_ = os.Remove(full)
		return "", err
	}
	return URLPrefix + rel, nil
}

// Delete removes a file previously returned by Save (accepts "/uploads/x",
// "uploads/x" or "x"). Missing files and external URLs are ignored.
func (s *LocalStorage) Delete(p string) error {
	if p == "" || strings.Contains(p, "://") {
		return nil
	}
	p = strings.TrimPrefix(p, "/")
	p = strings.TrimPrefix(p, "uploads/")
	clean := path.Clean("/" + p)[1:]
	if clean == "" || strings.Contains(clean, "..") {
		return ErrInvalidPath
	}
	err := os.Remove(filepath.Join(s.Root, filepath.FromSlash(clean)))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// IsLocal reports whether url points to a file stored by LocalStorage.
func IsLocal(url string) bool { return strings.HasPrefix(url, URLPrefix) }
