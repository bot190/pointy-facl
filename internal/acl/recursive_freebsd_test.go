//go:build cgo

package acl

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestFreeBSDWalkTree(t *testing.T) {
	rootPath := t.TempDir()
	nested := filepath.Join(rootPath, "nested")
	if err := os.Mkdir(nested, 0700); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(nested, "child")
	sibling := filepath.Join(rootPath, "sibling")
	for _, path := range []string{child, sibling} {
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := syscall.Mkfifo(filepath.Join(nested, "fifo"), 0600); err != nil {
		t.Fatal(err)
	}

	t.Run("postorder and failure", func(t *testing.T) {
		root, err := os.Open(rootPath)
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		positions := make(map[string]int)
		var result TreeResult
		result.walkTree(context.Background(), root, true, func(file *os.File, _ bool) error {
			positions[file.Name()] = len(positions) + 1
			if file.Name() == child {
				return os.ErrPermission
			}
			return nil
		})
		if result.Written != 3 || len(result.Failures) != 1 {
			t.Fatalf("result = %+v", result)
		}
		var failure *os.PathError
		if !errors.As(result.Failures[0], &failure) || failure.Path != child || !errors.Is(failure, os.ErrPermission) {
			t.Fatalf("wrong failure: %v", result.Failures[0])
		}
		if len(positions) != 4 || positions[child] == 0 || positions[sibling] == 0 ||
			positions[child] >= positions[nested] || positions[nested] >= positions[rootPath] ||
			positions[sibling] >= positions[rootPath] {
			t.Fatalf("unexpected write order: %v", positions)
		}
	})

	t.Run("cancellation stops before parent write", func(t *testing.T) {
		root, err := os.Open(rootPath)
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var result TreeResult
		completed := result.walkTree(ctx, root, true, func(file *os.File, isDir bool) error {
			if isDir {
				t.Fatalf("unexpected directory write: %q", file.Name())
			}
			cancel()
			return nil
		})
		if completed || result.Written != 1 || len(result.Failures) != 1 || !errors.Is(result.Failures[0], context.Canceled) {
			t.Fatalf("completed = %t, result = %+v", completed, result)
		}
	})
}
