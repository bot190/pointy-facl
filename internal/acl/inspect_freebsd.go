//go:build cgo

package acl

/*
#include <sys/types.h>
#include <sys/acl.h>
*/
import "C"

import (
	"context"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

type freeBSDBackend struct{}

// NewBackend selects the ACL backend for this build.
func NewBackend() Backend { return freeBSDBackend{} }

func (freeBSDBackend) Inspect(ctx context.Context, path string) (Inspection, error) {
	file, info, err := openACLTarget(ctx, path)
	if err != nil {
		return Inspection{}, err
	}
	defer file.Close()
	return inspectFreeBSDFile(file, info)
}

func inspectFreeBSDFile(file *os.File, info os.FileInfo) (Inspection, error) {
	native, err := C.acl_get_fd_np(C.int(file.Fd()), C.ACL_TYPE_NFS4)
	if native == nil {
		return Inspection{}, fmt.Errorf("read NFSv4 ACL: %w", err)
	}
	defer C.acl_free(unsafe.Pointer(native))

	stat := info.Sys().(*syscall.Stat_t)
	result := Inspection{UID: stat.Uid, GID: stat.Gid}
	var handle C.acl_entry_t
	for id := C.int(C.ACL_FIRST_ENTRY); ; id = C.ACL_NEXT_ENTRY {
		status, err := C.acl_get_entry(native, id, &handle)
		switch status {
		case 0:
			return result, nil
		case 1:
			entry, err := readFreeBSDEntry(handle)
			if err != nil {
				return Inspection{}, fmt.Errorf("read ACL entry %d: %w", len(result.Entries)+1, err)
			}
			result.Entries = append(result.Entries, entry)
		default:
			return Inspection{}, fmt.Errorf("iterate ACL entries: %w", err)
		}
	}
}

func openACLTarget(ctx context.Context, path string) (*os.File, os.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	// Nonblocking, read-only open avoids waiting for a writer on a FIFO.
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	if !info.Mode().IsRegular() && !info.IsDir() {
		file.Close()
		return nil, nil, fmt.Errorf("expected a regular file or directory")
	}
	return file, info, nil
}

var freeBSDEntryTypes = map[C.acl_entry_type_t]EntryType{
	C.ACL_ENTRY_TYPE_ALLOW: Allow,
	C.ACL_ENTRY_TYPE_DENY:  Deny,
	C.ACL_ENTRY_TYPE_AUDIT: Audit,
	C.ACL_ENTRY_TYPE_ALARM: Alarm,
}

var freeBSDPermissions = [...]struct {
	native C.acl_perm_t
	value  Permissions
}{
	{C.ACL_READ_DATA, ReadData},
	{C.ACL_WRITE_DATA, WriteData},
	{C.ACL_EXECUTE, Execute},
	{C.ACL_APPEND_DATA, AppendData},
	{C.ACL_DELETE_CHILD, DeleteChild},
	{C.ACL_DELETE, Delete},
	{C.ACL_READ_ATTRIBUTES, ReadAttributes},
	{C.ACL_WRITE_ATTRIBUTES, WriteAttributes},
	{C.ACL_READ_NAMED_ATTRS, ReadNamedAttributes},
	{C.ACL_WRITE_NAMED_ATTRS, WriteNamedAttributes},
	{C.ACL_READ_ACL, ReadACL},
	{C.ACL_WRITE_ACL, WriteACL},
	{C.ACL_WRITE_OWNER, WriteOwner},
	{C.ACL_SYNCHRONIZE, Synchronize},
}

var freeBSDFlags = [...]struct {
	native C.acl_flag_t
	value  Flags
}{
	{C.ACL_ENTRY_FILE_INHERIT, FileInherit},
	{C.ACL_ENTRY_DIRECTORY_INHERIT, DirectoryInherit},
	{C.ACL_ENTRY_INHERIT_ONLY, InheritOnly},
	{C.ACL_ENTRY_NO_PROPAGATE_INHERIT, NoPropagateInherit},
	{C.ACL_ENTRY_SUCCESSFUL_ACCESS, SuccessfulAccess},
	{C.ACL_ENTRY_FAILED_ACCESS, FailedAccess},
	{C.ACL_ENTRY_INHERITED, Inherited},
}

func readFreeBSDEntry(handle C.acl_entry_t) (Entry, error) {
	principal, err := freeBSDPrincipal(handle)
	if err != nil {
		return Entry{}, err
	}
	var nativeType C.acl_entry_type_t
	if status, err := C.acl_get_entry_type_np(handle, &nativeType); status != 0 {
		return Entry{}, fmt.Errorf("read entry type: %w", err)
	}
	entryType, ok := freeBSDEntryTypes[nativeType]
	if !ok {
		return Entry{}, fmt.Errorf("unknown FreeBSD ACL entry type %d", nativeType)
	}
	entry := Entry{Principal: principal, Type: entryType}
	var permissions C.acl_permset_t
	if status, err := C.acl_get_permset(handle, &permissions); status != 0 {
		return Entry{}, fmt.Errorf("read permissions: %w", err)
	}
	for _, permission := range freeBSDPermissions {
		set, err := C.acl_get_perm_np(permissions, permission.native)
		if set < 0 {
			return Entry{}, fmt.Errorf("read permission bit: %w", err)
		}
		if set == 1 {
			entry.Permissions |= permission.value
		}
	}
	var flags C.acl_flagset_t
	if status, err := C.acl_get_flagset_np(handle, &flags); status != 0 {
		return Entry{}, fmt.Errorf("read flags: %w", err)
	}
	for _, flag := range freeBSDFlags {
		set, err := C.acl_get_flag_np(flags, flag.native)
		if set < 0 {
			return Entry{}, fmt.Errorf("read flag bit: %w", err)
		}
		if set == 1 {
			entry.Flags |= flag.value
		}
	}
	return entry, nil
}

func freeBSDPrincipal(handle C.acl_entry_t) (Principal, error) {
	var tag C.acl_tag_t
	if status, err := C.acl_get_tag_type(handle, &tag); status != 0 {
		return Principal{}, fmt.Errorf("read principal kind: %w", err)
	}
	switch tag {
	case C.ACL_USER_OBJ:
		return Principal{Kind: Owner}, nil
	case C.ACL_GROUP_OBJ:
		return Principal{Kind: Group}, nil
	case C.ACL_EVERYONE:
		return Principal{Kind: Everyone}, nil
	case C.ACL_USER, C.ACL_GROUP:
		id, err := C.acl_get_qualifier(handle)
		if id == nil {
			return Principal{}, fmt.Errorf("read principal ID: %w", err)
		}
		defer C.acl_free(id)
		if tag == C.ACL_USER {
			return Principal{Kind: UID, ID: uint32(*(*C.uid_t)(id))}, nil
		}
		return Principal{Kind: GID, ID: uint32(*(*C.gid_t)(id))}, nil
	default:
		return Principal{}, fmt.Errorf("unknown FreeBSD ACL principal tag %d", tag)
	}
}
