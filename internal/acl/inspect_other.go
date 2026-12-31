//go:build !freebsd || !cgo

package acl

import "context"

type unavailableInspector struct{}

// NewInspector selects the backend for this build.
func NewInspector() Inspector { return unavailableInspector{} }

func (unavailableInspector) Inspect(context.Context, string) (Inspection, error) {
	return Inspection{}, ErrUnavailable
}
