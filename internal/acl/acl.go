// Package acl defines the read-only NFSv4 ACL inspection interface.
package acl

import (
	"context"
	"errors"
)

// Inspector returns ownership and ACL entries in the order reported by the
// filesystem. User and group display names are the caller's responsibility.
type Inspector interface {
	Inspect(ctx context.Context, path string) (Inspection, error)
}

type Inspection struct {
	UID     uint32
	GID     uint32
	Entries []Entry
}

type Entry struct {
	Principal   Principal
	Type        EntryType
	Permissions Permissions
	Flags       Flags
}

type Principal struct {
	Kind PrincipalKind
	ID   uint32 // Used by UID and GID, including ID zero.
	Name string // Used by NFSUser and NFSGroup.
}

type PrincipalKind string

const (
	Owner    PrincipalKind = "OWNER@"
	Group    PrincipalKind = "GROUP@"
	Everyone PrincipalKind = "EVERYONE@"
	UID      PrincipalKind = "uid"
	GID      PrincipalKind = "gid"
	NFSUser  PrincipalKind = "nfs-user"
	NFSGroup PrincipalKind = "nfs-group"
)

type EntryType string

const (
	Allow EntryType = "allow"
	Deny  EntryType = "deny"
	Audit EntryType = "audit"
	Alarm EntryType = "alarm"
)

type Permissions uint16

const (
	ReadData Permissions = 1 << iota
	WriteData
	Execute
	AppendData
	DeleteChild
	Delete
	ReadAttributes
	WriteAttributes
	ReadNamedAttributes
	WriteNamedAttributes
	ReadACL
	WriteACL
	WriteOwner
	Synchronize
)

type Flags uint8

const (
	FileInherit Flags = 1 << iota
	DirectoryInherit
	InheritOnly
	NoPropagateInherit
	SuccessfulAccess
	FailedAccess
	Inherited
)

var ErrUnavailable = errors.New("NFSv4 ACL inspection backend unavailable in this build")
