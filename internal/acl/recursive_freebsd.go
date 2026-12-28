//go:build cgo

package acl

/*
#include <fcntl.h>
#include <stdlib.h>

static int open_tree_entry(int dirfd, const char *name, int flags) {
    return openat(dirfd, name, flags);
}
*/
import "C"

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

func (freeBSDBackend) ReplaceTree(ctx context.Context, path string, entries []Entry) (result TreeResult) {
	if err := ctx.Err(); err != nil {
		result.recordFailure("apply recursively", path, err)
		return result
	}

	// A trailing slash can force symlink resolution before O_NOFOLLOW applies.
	rootPath := strings.TrimRight(path, "/")
	if rootPath == "" && path != "" {
		rootPath = "/"
	}
	fd, err := syscall.Open(rootPath, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		result.recordFailure("open recursive root directory", path, err)
		return result
	}
	root := os.NewFile(uintptr(fd), path)
	defer root.Close()

	directory, regular, err := prepareFreeBSDTreeACLs(entries)
	if err != nil {
		result.recordFailure("apply recursively", path, err)
		return result
	}
	defer freeFreeBSDACL(directory)
	defer freeFreeBSDACL(regular)

	result.walkTree(ctx, root, true, func(file *os.File, isDir bool) error {
		if isDir {
			return writeFreeBSDACL(ctx, file, directory)
		}
		return writeFreeBSDACL(ctx, file, regular)
	})
	return result
}

func (r *TreeResult) recordFailure(op, path string, err error) {
	r.Failures = append(r.Failures, &os.PathError{Op: op, Path: path, Err: err})
}

// walkTree returns false when cancellation stops the walk.
func (r *TreeResult) walkTree(ctx context.Context, file *os.File, isDir bool, write func(*os.File, bool) error) bool {
	path := file.Name()
	if err := ctx.Err(); err != nil {
		r.recordFailure("apply recursively", path, err)
		return false
	}
	if isDir {
		for {
			names, err := file.Readdirnames(128)
			for _, name := range names {
				childPath := strings.TrimRight(path, "/") + "/" + name
				if err := ctx.Err(); err != nil {
					r.recordFailure("apply recursively", childPath, err)
					return false
				}
				if !r.walkChild(ctx, file, name, childPath, write) {
					return false
				}
			}
			if err != nil {
				if !errors.Is(err, io.EOF) {
					r.recordFailure("read directory", path, err)
				}
				break
			}
		}
	}

	if err := ctx.Err(); err != nil {
		r.recordFailure("apply recursively", path, err)
		return false
	}
	if err := write(file, isDir); err != nil {
		r.recordFailure("apply recursively", path, err)
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return false
		}
	} else {
		r.Written++
	}
	return true
}

func (r *TreeResult) walkChild(ctx context.Context, parent *os.File, name, path string, write func(*os.File, bool) error) bool {
	parentFD := parent.Fd()
	var stat syscall.Stat_t
	if err := syscall.Fstatat(int(parentFD), name, &stat, C.AT_SYMLINK_NOFOLLOW); err != nil {
		r.recordFailure("stat entry", path, err)
		return true
	}
	mode := stat.Mode & syscall.S_IFMT
	if mode != syscall.S_IFREG && mode != syscall.S_IFDIR {
		return true
	}

	flags := C.int(syscall.O_RDONLY | syscall.O_NONBLOCK | syscall.O_NOFOLLOW | syscall.O_CLOEXEC)
	if mode == syscall.S_IFDIR {
		flags |= syscall.O_DIRECTORY
	}
	cName := C.CString(name)
	fd, err := C.open_tree_entry(C.int(parentFD), cName, flags)
	C.free(unsafe.Pointer(cName))
	if fd < 0 {
		r.recordFailure("open entry", path, err)
		return true
	}
	child := os.NewFile(uintptr(fd), path)
	defer child.Close()
	if err := syscall.Fstat(int(fd), &stat); err != nil {
		r.recordFailure("stat opened entry", path, err)
		return true
	}

	switch stat.Mode & syscall.S_IFMT {
	case syscall.S_IFDIR:
		return r.walkTree(ctx, child, true, write)
	case syscall.S_IFREG:
		return r.walkTree(ctx, child, false, write)
	default:
		return true
	}
}
