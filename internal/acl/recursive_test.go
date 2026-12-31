package acl

import (
	"slices"
	"testing"
)

func TestFileEntries(t *testing.T) {
	principal := Principal{Kind: UID, ID: 424242}
	entries := []Entry{
		{Principal: principal, Type: Allow, Permissions: Execute, Flags: InheritOnly | DirectoryInherit},
		{Principal: principal, Type: Deny, Permissions: WriteData, Flags: FileInherit | NoPropagateInherit},
		{Principal: principal, Type: Allow, Permissions: ReadData, Flags: FileInherit | DirectoryInherit | Inherited},
		{Principal: Principal{Kind: Everyone}, Type: Audit, Permissions: ReadACL, Flags: SuccessfulAccess | FailedAccess},
	}
	before := slices.Clone(entries)
	want := []Entry{
		{Principal: principal, Type: Deny, Permissions: WriteData},
		{Principal: principal, Type: Allow, Permissions: ReadData, Flags: Inherited},
		entries[3],
	}
	if got := fileEntries(entries); !slices.Equal(got, want) {
		t.Errorf("file entries = %+v, want %+v", got, want)
	}
	if !slices.Equal(entries, before) {
		t.Errorf("input entries changed to %+v", entries)
	}
}
