package main

import (
	"bytes"
	"context"
	"errors"
	"os/user"
	"testing"

	"github.com/bot190/pointy-facl/internal/acl"
)

type fakeBackend struct {
	scan        func(context.Context, string, func(acl.ScanUpdate))
	inspect     func(context.Context, string) (acl.Inspection, error)
	replace     func(context.Context, string, []acl.Entry) error
	replaceTree func(context.Context, string, []acl.Entry) acl.TreeResult
}

func (backend fakeBackend) ScanTree(ctx context.Context, path string, emit func(acl.ScanUpdate)) {
	backend.scan(ctx, path, emit)
}

func (backend fakeBackend) Inspect(ctx context.Context, path string) (acl.Inspection, error) {
	return backend.inspect(ctx, path)
}

func (backend fakeBackend) Replace(ctx context.Context, path string, entries []acl.Entry) error {
	return backend.replace(ctx, path, entries)
}

func (backend fakeBackend) ReplaceTree(ctx context.Context, path string, entries []acl.Entry) acl.TreeResult {
	return backend.replaceTree(ctx, path, entries)
}

func TestInspect(t *testing.T) {
	var stdout, stderr bytes.Buffer
	backend := fakeBackend{inspect: func(_ context.Context, path string) (acl.Inspection, error) {
		if path != "-target" {
			t.Fatalf("inspect path = %q", path)
		}
		return acl.Inspection{UID: 1001, GID: 1001, Entries: []acl.Entry{
			{Principal: acl.Principal{Kind: acl.Owner}, Type: acl.Allow, Permissions: acl.ReadData | acl.ReadACL},
			{Principal: acl.Principal{Kind: acl.UID, ID: 1001}, Type: acl.Allow, Permissions: acl.AppendData},
			{Principal: acl.Principal{Kind: acl.Group}, Type: acl.Deny, Permissions: acl.WriteData, Flags: acl.FileInherit | acl.NoPropagateInherit},
			{Principal: acl.Principal{Kind: acl.GID, ID: 2000}, Type: acl.Audit, Flags: acl.FailedAccess},
			{Principal: acl.Principal{Kind: acl.NFSUser, Name: "alice@example.org"}, Type: acl.Alarm},
			{Principal: acl.Principal{Kind: acl.Everyone}, Type: acl.Allow, Permissions: acl.Execute},
		}}, nil
	}}
	userLookups := 0
	users := func(id string) (*user.User, error) {
		userLookups++
		if id != "1001" {
			t.Fatalf("user ID = %q", id)
		}
		return &user.User{Username: "alice", Name: "Alice Example"}, nil
	}
	groups := func(id string) (*user.Group, error) {
		if id == "1001" {
			return &user.Group{Name: "engineering"}, nil
		}
		return nil, errors.New("lookup failed")
	}
	status := run([]string{"--", "-target"}, nil, &stdout, &stderr, backend, users, groups, nil)
	want := "Owner: alice (UID 1001)\n" +
		"Group: engineering (GID 1001)\n" +
		"ACL:\n" +
		"OWNER@:r---------c---:-------:allow\talice (UID 1001)\n" +
		"user:1001:---p----------:-------:allow\talice\n" +
		"GROUP@:-w------------:f--n---:deny\tengineering (GID 1001)\n" +
		"group:2000:--------------:-----F-:audit\n" +
		"nfs-user:\"alice@example.org\":--------------:-------:alarm\n" +
		"EVERYONE@:--x-----------:-------:allow\n"
	if status != 0 || stderr.Len() != 0 || stdout.String() != want || userLookups != 1 {
		t.Fatalf("exit = %d, stderr = %q, user lookups = %d\nreport:\n%s\nwant:\n%s",
			status, stderr.String(), userLookups, stdout.String(), want)
	}
}

func TestHelpAndFailures(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		want int
		text string
	}{
		{"no path", nil, 0, "Usage:\n  pointy-facl [--] PATH"},
		{"help", []string{"--help"}, 0, "Usage:\n  pointy-facl [--] PATH"},
		{"unknown flag", []string{"--unknown"}, 2, "unknown flag: --unknown"},
		{"unknown format", []string{"--format=yaml", "target"}, 2, "unsupported output format"},
		{"too many paths", []string{"one", "two"}, 2, "expected one path"},
		{"flag after path", []string{"one", "--help"}, 2, "expected one path"},
		{"inspection failed", []string{"missing"}, 1, "\"missing\": read NFSv4 ACL failed"},
		{"JSON inspection failed", []string{"--format=json", "missing"}, 1, "\"missing\": read NFSv4 ACL failed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			backend := fakeBackend{inspect: func(context.Context, string) (acl.Inspection, error) {
				if test.want != 1 {
					t.Fatal("help or invalid usage reached the backend")
				}
				return acl.Inspection{}, errors.New("read NFSv4 ACL failed")
			}}
			if status := run(test.args, nil, &stdout, &stderr, backend, nil, nil, nil); status != test.want ||
				stdout.Len() != 0 || !bytes.Contains(stderr.Bytes(), []byte(test.text)) {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q", status, stdout.String(), stderr.String())
			}
		})
	}
}

func TestInspectJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	backend := fakeBackend{inspect: func(_ context.Context, path string) (acl.Inspection, error) {
		if path != "source" {
			t.Fatalf("inspect path = %q", path)
		}
		return acl.Inspection{UID: 1001, GID: 1002, Entries: []acl.Entry{
			{Principal: acl.Principal{Kind: acl.Owner}, Type: acl.Allow, Permissions: acl.ReadData},
		}}, nil
	}}
	status := run([]string{"--format=json", "source"}, nil, &stdout, &stderr, backend, nil, nil, nil)
	want := `{"version":1,"acl_type":"nfsv4","ownership":{"uid":1001,"gid":1002},"entries":[{"principal":{"kind":"OWNER@"},"type":"allow","permissions":["read_data"],"flags":[]}]}` + "\n"
	if status != 0 || stderr.Len() != 0 || stdout.String() != want {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q", status, stdout.String(), stderr.String())
	}
}
