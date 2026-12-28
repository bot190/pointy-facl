package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bot190/pointy-facl/internal/acl"
)

func testAccessCredentials(name string) (accountCredentials, error) {
	if name != "alice" {
		return accountCredentials{}, errors.New("account not found")
	}
	return accountCredentials{uid: 1000, groups: map[uint32]struct{}{21: {}, 20: {}}}, nil
}

func TestAccessCurrent(t *testing.T) {
	var stdout, stderr bytes.Buffer
	backend := fakeBackend{inspect: func(_ context.Context, path string) (acl.Inspection, error) {
		if path != "target" {
			t.Fatalf("inspect path = %q", path)
		}
		return acl.Inspection{UID: 1000, GID: 20, Entries: []acl.Entry{
			{Principal: acl.Principal{Kind: acl.GID, ID: 21}, Type: acl.Allow, Permissions: acl.ReadData},
			{Principal: acl.Principal{Kind: acl.Everyone}, Type: acl.Deny, Permissions: acl.WriteData},
		}}, nil
	}}
	status := run([]string{"access", "--user", "alice", "target"}, nil, &stdout, &stderr, backend, nil, nil, testAccessCredentials)
	if status != 0 || stderr.Len() != 0 {
		t.Fatalf("exit = %d, stderr = %q", status, stderr.String())
	}
	for _, want := range []string{
		`NFSv4 ACL access for "target"`, "alice (UID 1000)", "Group IDs: [20 21]",
		"read_data allowed (entry 1, gid 21)", "write_data explicitly denied (entry 2, EVERYONE@)",
		"execute no grant",
	} {
		if !strings.Contains(strings.Join(strings.Fields(stdout.String()), " "), want) {
			t.Errorf("report missing %q:\n%s", want, stdout.String())
		}
	}
}

func TestAccessUsageAndFailures(t *testing.T) {
	for _, tc := range []struct {
		name       string
		args       []string
		status     int
		diagnostic string
		inspected  bool
	}{
		{"help", []string{"access", "--help"}, 0, "access --user USER [--from FILE] PATH", false},
		{"bare", []string{"access"}, 2, "accepts 1 arg", false},
		{"missing user", []string{"access", "target"}, 2, "expected a username", false},
		{"too many paths", []string{"access", "--user", "alice", "one", "two"}, 2, "accepts 1 arg", false},
		{"account error", []string{"access", "--user", "unknown", "target"}, 1, "account not found", false},
		{"inspection error", []string{"access", "--user", "alice", "target"}, 1, `"target": inspection failed`, true},
		{"escaped path", []string{"--", "access"}, 1, `"access": inspection failed`, true},
		{"explicit path", []string{"./access"}, 1, `"./access": inspection failed`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			inspected := false
			backend := fakeBackend{inspect: func(context.Context, string) (acl.Inspection, error) {
				inspected = true
				return acl.Inspection{}, errors.New("inspection failed")
			}}
			status := run(tc.args, nil, &stdout, &stderr, backend, nil, nil, testAccessCredentials)
			if status != tc.status || inspected != tc.inspected || stdout.Len() != 0 || !strings.Contains(stderr.String(), tc.diagnostic) {
				t.Fatalf("exit = %d, inspected = %t, stdout = %q, stderr = %q", status, inspected, stdout.String(), stderr.String())
			}
		})
	}
}

func TestAccessPreview(t *testing.T) {
	current := acl.Inspection{UID: 1000, GID: 20, Entries: []acl.Entry{
		{Principal: acl.Principal{Kind: acl.Owner}, Type: acl.Allow, Permissions: acl.ReadData | acl.ReadACL},
	}}
	proposed := acl.Inspection{UID: 9000, GID: 90, Entries: []acl.Entry{
		{Principal: acl.Principal{Kind: acl.Group}, Type: acl.Allow, Permissions: acl.WriteData},
		{Principal: acl.Principal{Kind: acl.Owner}, Type: acl.Allow, Permissions: acl.ReadACL},
	}}
	var export, same bytes.Buffer
	for result, out := range map[*acl.Inspection]*bytes.Buffer{&proposed: &export, &current: &same} {
		if err := encodeACL(out, *result); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(t.TempDir(), "acl.json")
	if err := os.WriteFile(file, export.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, from, input string
		want              []string
	}{
		{"file", file, "", []string{"read_data allowed (entry 1, OWNER@) no grant", "write_data no grant allowed (entry 1, GROUP@)", "read_acl allowed (entry 1, OWNER@) allowed (entry 2, OWNER@)", "Gained: write_data Lost: read_data"}},
		{"stdin", "-", export.String(), []string{"Gained: write_data Lost: read_data"}},
		{"same ACL", "-", same.String(), []string{"read_data allowed (entry 1, OWNER@) allowed (entry 1, OWNER@)", "Gained: none Lost: none"}},
		{"empty ACL", "-", `{"version":1,"acl_type":"nfsv4","entries":[]}`, []string{"Gained: none Lost: read_data, read_acl"}},
		{"invalid input", "-", `{"version":2,"acl_type":"nfsv4","entries":[]}`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			inspections := 0
			lookups := 0
			// The fake's write methods panic if called without a handler.
			backend := fakeBackend{inspect: func(_ context.Context, path string) (acl.Inspection, error) {
				inspections++
				if path != "target" {
					t.Fatalf("inspect path = %q", path)
				}
				return current, nil
			}}
			resolve := func(name string) (accountCredentials, error) {
				lookups++
				return testAccessCredentials(name)
			}
			status := run([]string{"access", "--user", "alice", "--from", tc.from, "target"}, strings.NewReader(tc.input),
				&stdout, &stderr, backend, nil, nil, resolve)
			if tc.want == nil {
				if status != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "unsupported ACL document version 2") {
					t.Fatalf("exit = %d, stdout = %q, stderr = %q", status, stdout.String(), stderr.String())
				}
				return
			}
			if status != 0 || stderr.Len() != 0 || inspections != 1 || lookups != 1 {
				t.Fatalf("exit = %d, stderr = %q, inspections = %d, lookups = %d", status, stderr.String(), inspections, lookups)
			}
			for _, want := range tc.want {
				if !strings.Contains(strings.Join(strings.Fields(stdout.String()), " "), want) {
					t.Errorf("report missing %q:\n%s", want, stdout.String())
				}
			}
		})
	}
}
