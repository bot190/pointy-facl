//go:build !freebsd || !cgo

package acl

import "context"

type unavailableBackend struct{}

// NewBackend selects the ACL backend for this build.
func NewBackend() Backend { return unavailableBackend{} }

func (unavailableBackend) Inspect(context.Context, string) (Inspection, error) {
	return Inspection{}, ErrUnavailable
}

func (unavailableBackend) Replace(context.Context, string, []Entry) error {
	return ErrReplacementUnavailable
}
