package storage

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var pngHeader = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00")

func TestLocalStorage(t *testing.T) {
	dir := t.TempDir()
	s, err := NewLocal(dir)
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Save(context.Background(), "listings/7", "x.png", bytes.NewReader(pngHeader))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(p, "/uploads/listings/7/") || !strings.HasSuffix(p, ".png") {
		t.Fatalf("path = %s", p)
	}
	full := filepath.Join(dir, strings.TrimPrefix(p, "/uploads/"))
	if _, err := os.Stat(full); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(p); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(full); !os.IsNotExist(err) {
		t.Fatal("file not deleted")
	}
	if _, err := s.Save(context.Background(), "x", "a.txt", strings.NewReader("hello world")); !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("expected unsupported type, got %v", err)
	}
	big := append(append([]byte{}, pngHeader...), make([]byte, MaxFileSize)...)
	if _, err := s.Save(context.Background(), "x", "a.png", bytes.NewReader(big)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("expected too large, got %v", err)
	}
}
