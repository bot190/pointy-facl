//go:build cgo

package acl

import "context"

func (freeBSDBackend) ScanTree(ctx context.Context, path string, emit func(ScanUpdate)) {
	treeScanner{ctx: ctx, openEntry: openFreeBSDTreeEntry, inspect: inspectFreeBSDFile, emit: emit}.scan(path, openFreeBSDTreeRoot)
}
