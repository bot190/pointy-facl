//go:build !freebsd || !cgo

package acl

import (
	"context"
	"os"
)

type unavailableBackend struct{}

// NewBackend selects the ACL backend for this build.
func NewBackend() Backend { return unavailableBackend{} }

func (unavailableBackend) Inspect(context.Context, string) (Inspection, error) {
	return Inspection{}, ErrUnavailable
}

func (unavailableBackend) Replace(context.Context, string, []Entry) error {
	return ErrReplacementUnavailable
}

func (unavailableBackend) ReplaceTree(_ context.Context, path string, _ []Entry) TreeResult {
	return TreeResult{Failures: []error{&os.PathError{Op: "apply recursively", Path: path, Err: ErrReplacementUnavailable}}}
}

func (unavailableBackend) ScanTree(ctx context.Context, path string, emit func(ScanUpdate)) {
	treeScanner{ctx: ctx, emit: emit}.scan(path, func(string) (*os.File, error) {
		return nil, ErrUnavailable
	})
}
