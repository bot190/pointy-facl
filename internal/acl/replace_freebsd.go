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
	"unsafe"
)

func (freeBSDBackend) Replace(ctx context.Context, path string, entries []Entry) error {
	file, _, err := openACLTarget(ctx, path)
	if err != nil {
		return err
	}
	defer file.Close()

	native, err := buildFreeBSDACL(entries)
	if err != nil {
		return err
	}
	defer freeFreeBSDACL(native)
	return writeFreeBSDACL(ctx, file, native)
}

func prepareFreeBSDTreeACLs(entries []Entry) (directory, regular C.acl_t, err error) {
	directory, err = buildFreeBSDACL(entries)
	if err != nil {
		return nil, nil, fmt.Errorf("prepare directory ACL: %w", err)
	}
	regular, err = buildFreeBSDACL(fileEntries(entries))
	if err != nil {
		freeFreeBSDACL(directory)
		return nil, nil, fmt.Errorf("prepare file ACL: %w", err)
	}
	return directory, regular, nil
}

func buildFreeBSDACL(entries []Entry) (_ C.acl_t, err error) {
	if len(entries) > C.ACL_MAX_ENTRIES {
		return nil, fmt.Errorf("too many NFSv4 ACL entries: %d", len(entries))
	}
	native, err := C.acl_init(C.int(len(entries)))
	if native == nil {
		return nil, fmt.Errorf("allocate NFSv4 ACL: %w", err)
	}
	defer func() {
		if err != nil {
			freeFreeBSDACL(native)
		}
	}()

	for i, entry := range entries {
		var handle C.acl_entry_t
		if status, err := C.acl_create_entry(&native, &handle); status != 0 {
			return nil, fmt.Errorf("create ACL entry %d: %w", i+1, err)
		}
		if err := setFreeBSDEntry(handle, entry); err != nil {
			return nil, fmt.Errorf("write ACL entry %d: %w", i+1, err)
		}
	}
	return native, nil
}

func freeFreeBSDACL(native C.acl_t) {
	C.acl_free(unsafe.Pointer(native))
}

func writeFreeBSDACL(ctx context.Context, file *os.File, native C.acl_t) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if status, err := C.acl_set_fd_np(C.int(file.Fd()), native, C.ACL_TYPE_NFS4); status != 0 {
		return fmt.Errorf("replace NFSv4 ACL: %w", err)
	}
	return nil
}

func setFreeBSDEntry(handle C.acl_entry_t, entry Entry) error {
	var entryType C.acl_entry_type_t
	for native, kind := range freeBSDEntryTypes {
		if entry.Type == kind {
			entryType = native
			break
		}
	}
	if entryType == 0 {
		return fmt.Errorf("unsupported entry type %q", entry.Type)
	}
	if status, err := C.acl_set_entry_type_np(handle, entryType); status != 0 {
		return fmt.Errorf("set entry type: %w", err)
	}
	if err := setFreeBSDPrincipal(handle, entry.Principal); err != nil {
		return err
	}

	var permissions C.acl_permset_t
	if status, err := C.acl_get_permset(handle, &permissions); status != 0 {
		return fmt.Errorf("get permission set: %w", err)
	}
	for _, permission := range freeBSDPermissions {
		if entry.Permissions&permission.value == 0 {
			continue
		}
		if status, err := C.acl_add_perm(permissions, permission.native); status != 0 {
			return fmt.Errorf("add permission: %w", err)
		}
		entry.Permissions &^= permission.value
	}
	if entry.Permissions != 0 {
		return fmt.Errorf("unsupported permissions %#x", entry.Permissions)
	}

	var flags C.acl_flagset_t
	if status, err := C.acl_get_flagset_np(handle, &flags); status != 0 {
		return fmt.Errorf("get flag set: %w", err)
	}
	for _, flag := range freeBSDFlags {
		if entry.Flags&flag.value == 0 {
			continue
		}
		if status, err := C.acl_add_flag_np(flags, flag.native); status != 0 {
			return fmt.Errorf("add flag: %w", err)
		}
		entry.Flags &^= flag.value
	}
	if entry.Flags != 0 {
		return fmt.Errorf("unsupported flags %#x", entry.Flags)
	}
	return nil
}

func setFreeBSDPrincipal(handle C.acl_entry_t, principal Principal) error {
	var tag C.acl_tag_t
	switch principal.Kind {
	case Owner:
		tag = C.ACL_USER_OBJ
	case Group:
		tag = C.ACL_GROUP_OBJ
	case Everyone:
		tag = C.ACL_EVERYONE
	case UID:
		tag = C.ACL_USER
	case GID:
		tag = C.ACL_GROUP
	default:
		return fmt.Errorf("unsupported principal kind %q", principal.Kind)
	}
	if status, err := C.acl_set_tag_type(handle, tag); status != 0 {
		return fmt.Errorf("set principal tag: %w", err)
	}
	switch principal.Kind {
	case UID:
		id := C.uid_t(principal.ID)
		if status, err := C.acl_set_qualifier(handle, unsafe.Pointer(&id)); status != 0 {
			return fmt.Errorf("set user ID: %w", err)
		}
	case GID:
		id := C.gid_t(principal.ID)
		if status, err := C.acl_set_qualifier(handle, unsafe.Pointer(&id)); status != 0 {
			return fmt.Errorf("set group ID: %w", err)
		}
	}
	return nil
}
