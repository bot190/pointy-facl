// Package acl defines the backend for reading and replacing NFSv4 ACLs.
package acl

import (
	"context"
	"errors"
)

// Backend reads ownership and manages ordered NFSv4 ACLs.
type Backend interface {
	// Inspect returns ownership and ACL entries in filesystem order. The
	// caller resolves user and group display names.
	Inspect(ctx context.Context, path string) (Inspection, error)

	// ScanTree reports inspections and coverage updates for a directory tree.
	ScanTree(ctx context.Context, path string, emit func(ScanUpdate))

	// Replace replaces one object's ordered ACL while preserving its ownership.
	Replace(ctx context.Context, path string, entries []Entry) error

	// ReplaceTree replaces ordered ACLs on a directory and its eligible descendants.
	ReplaceTree(ctx context.Context, path string, entries []Entry) TreeResult
}

// TreeResult reports successful writes and path-specific errors from recursive replacement.
type TreeResult struct {
	Written  int
	Failures []error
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

var ErrReplacementUnavailable = errors.New("NFSv4 ACL replacement backend unavailable in this build")
