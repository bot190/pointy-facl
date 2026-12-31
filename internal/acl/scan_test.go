package acl

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func scanFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"a", "b"} {
		if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
		for _, file := range []string{"first", "second"} {
			if err := os.WriteFile(filepath.Join(root, name, file), nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return root
}

func TestScanPublishesBeforeDescentAndCompletion(t *testing.T) {
	root := scanFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	release := make(chan struct{})
	reading := make(chan string)
	updates := make(chan ScanUpdate, 64)
	scanner := treeScanner{
		ctx: ctx,
		openEntry: func(_ *os.File, _, path string) (*os.File, os.FileInfo, error) {
			file, err := os.Open(path)
			if err != nil {
				return nil, nil, err
			}
			info, err := file.Stat()
			if err != nil {
				file.Close()
				return nil, nil, err
			}
			return file, info, nil
		},
		inspect: func(file *os.File, _ os.FileInfo) (Inspection, error) {
			relative, _ := filepath.Rel(root, file.Name())
			switch relative {
			case "a/first", "a/second":
				select {
				case reading <- relative:
				case <-ctx.Done():
					return Inspection{}, ctx.Err()
				}
				select {
				case <-release:
				case <-ctx.Done():
					return Inspection{}, ctx.Err()
				}
			}
			if relative == "a/first" {
				return Inspection{UID: 42}, nil
			}
			return Inspection{}, nil
		},
		emit: func(update ScanUpdate) { updates <- update },
	}
	go func() {
		defer close(updates)
		scanner.scan(root, os.Open)
	}()
	waitForRead := func(want string) {
		t.Helper()
		select {
		case got := <-reading:
			if got != want {
				t.Fatalf("reading %q, want %q", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("timed out waiting for %q", want)
		}
	}
	waitForRead("a/first")
	initial := make(map[string]ScanUpdate)
	for len(updates) > 0 {
		update := <-updates
		initial[update.RelativePath] = update
	}
	for _, branch := range []string{"a", "b"} {
		if update := initial[branch]; !update.Pending || update.Comparison != (ScanDifferences{}) {
			t.Fatalf("initial branch %s: %+v", branch, update)
		}
	}

	release <- struct{}{}
	waitForRead("a/second")
	var changed ScanUpdate
	for len(updates) > 0 {
		if update := <-updates; update.RelativePath == "a" {
			changed = update
		}
	}
	if !changed.Pending || !changed.Descendants.Owner || changed.Comparison.Owner {
		t.Fatalf("branch update during scan: %+v", changed)
	}
	release <- struct{}{}
	var final ScanUpdate
	for update := range updates {
		if update.RelativePath == "." {
			final = update
		}
	}
	if final.Pending || final.Incomplete || !final.Descendants.Owner {
		t.Fatalf("final root: %+v", final)
	}
}
