package main

import (
	"bytes"
	"context"
	"errors"
	"os/user"
	"slices"
	"strings"
	"testing"

	"github.com/bot190/pointy-facl/internal/acl"
)

func TestDiff(t *testing.T) {
	owner := acl.Entry{Principal: acl.Principal{Kind: acl.Owner}, Type: acl.Allow, Permissions: acl.ReadData}
	group := acl.Entry{Principal: acl.Principal{Kind: acl.Group}, Type: acl.Deny, Permissions: acl.WriteData, Flags: acl.Inherited}
	left := acl.Inspection{UID: 1000, GID: 100, Entries: []acl.Entry{owner, group}}
	for _, tt := range []struct {
		name, right string
		status      int
		want        []string
	}{
		{"equal", "equal", 0, []string{"Owner: same, alice (UID 1000)", "Group: same, GID 100", "ACL: same"}},
		{"owner only", "other-owner", 1, []string{"Owner: alice (UID 1000) -> bob (UID 1001)", "ACL: same"}},
		{"reordered", "reordered", 1, []string{"Owner: same", "ACL: differs", "- 1 OWNER@:r-------------:-------:allow", "+ 2 OWNER@:r-------------:-------:allow"}},
		{"changed flag", "other-flag", 1, []string{"- 2 GROUP@:-w------------:------I:deny", "+ 2 GROUP@:-w------------:-------:deny"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var inspected []string
			backend := fakeBackend{inspect: func(_ context.Context, path string) (acl.Inspection, error) {
				inspected = append(inspected, path)
				switch path {
				case "left", "equal":
					return left, nil
				case "other-owner":
					return acl.Inspection{UID: 1001, GID: left.GID, Entries: left.Entries}, nil
				case "reordered":
					return acl.Inspection{UID: left.UID, GID: left.GID, Entries: []acl.Entry{group, owner}}, nil
				case "other-flag":
					changed := group
					changed.Flags = 0
					return acl.Inspection{UID: left.UID, GID: left.GID, Entries: []acl.Entry{owner, changed}}, nil
				default:
					t.Fatalf("unexpected inspection of %q", path)
					return acl.Inspection{}, nil
				}
			}}
			lookupUser := func(id string) (*user.User, error) {
				names := map[string]string{"1000": "alice", "1001": "bob"}
				return &user.User{Username: names[id]}, nil
			}
			if got := run([]string{"diff", "left", tt.right}, nil, &stdout, &stderr, backend, lookupUser, nil, nil); got != tt.status || stderr.Len() != 0 {
				t.Fatalf("status = %d, stderr = %q, stdout = %q", got, stderr.String(), stdout.String())
			}
			if !slices.Equal(inspected, []string{"left", tt.right}) {
				t.Fatalf("inspected paths = %q", inspected)
			}
			for _, want := range tt.want {
				if !strings.Contains(stdout.String(), want) {
					t.Errorf("report missing %q:\n%s", want, stdout.String())
				}
			}
		})
	}
}

func TestDiffFailuresAndPathDisambiguation(t *testing.T) {
	for _, tt := range []struct {
		name        string
		args, paths []string
		status      int
		diagnostic  string
	}{
		{"bare", []string{"diff"}, nil, 2, "accepts 2 arg(s)"},
		{"left failure", []string{"diff", "missing", "right"}, []string{"missing"}, 2, `inspect left path "missing": read failed`},
		{"right failure", []string{"diff", "left", "missing"}, []string{"left", "missing"}, 2, `inspect right path "missing": read failed`},
		{"escaped path", []string{"--", "diff"}, []string{"diff"}, 1, `"diff": read failed`},
		{"explicit path", []string{"./diff"}, []string{"./diff"}, 1, `"./diff": read failed`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var paths []string
			backend := fakeBackend{inspect: func(_ context.Context, path string) (acl.Inspection, error) {
				paths = append(paths, path)
				if path == "left" {
					return acl.Inspection{}, nil
				}
				return acl.Inspection{}, errors.New("read failed")
			}}
			if got := run(tt.args, nil, &stdout, &stderr, backend, nil, nil, nil); got != tt.status || stdout.Len() != 0 ||
				!strings.Contains(stderr.String(), tt.diagnostic) || !slices.Equal(paths, tt.paths) {
				t.Fatalf("status = %d, paths = %q, stdout = %q, stderr = %q", got, paths, stdout.String(), stderr.String())
			}
		})
	}
}
