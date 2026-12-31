//go:build cgo

package acl

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestFreeBSDScanTraversal(t *testing.T) {
	root := scanFixture(t)
	if err := os.Symlink("b", filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "a/fifo"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "a/subtree"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a/subtree/leaf"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	var reads []string
	updates := make(map[string]ScanUpdate)
	failures := 0
	scanner := treeScanner{
		ctx:       context.Background(),
		openEntry: openFreeBSDTreeEntry,
		inspect: func(file *os.File, _ os.FileInfo) (Inspection, error) {
			relative, _ := filepath.Rel(root, file.Name())
			reads = append(reads, relative)
			switch relative {
			case "a":
				return Inspection{}, os.ErrPermission
			case "a/first", "a/subtree/leaf", "b/first":
				return Inspection{GID: 42}, nil
			default:
				return Inspection{}, nil
			}
		},
		emit: func(update ScanUpdate) {
			updates[update.RelativePath] = update
			if update.Err != nil {
				failures++
			}
		},
	}
	scanner.scan(root, openFreeBSDTreeRoot)
	if len(reads) != 9 || reads[1] != "a" || reads[2] != "b" {
		t.Fatalf("unexpected inspection order: %v", reads)
	}
	if failures != 1 || !updates["a/first"].Comparison.Unknown ||
		!updates["a/subtree/leaf"].Comparison.Group || updates["a/subtree/leaf"].Comparison.Unknown ||
		!updates["b/first"].Comparison.Group || !updates["."].Incomplete || updates["."].Pending {
		t.Fatalf("failures = %d, updates = %+v", failures, updates)
	}
}
