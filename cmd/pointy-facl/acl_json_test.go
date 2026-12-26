package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/bot190/pointy-facl/internal/acl"
)

func TestACLJSONRoundTrip(t *testing.T) {
	entries := []acl.Entry{
		{Principal: acl.Principal{Kind: acl.UID}, Type: acl.Deny, Permissions: acl.WriteData},
		{Principal: acl.Principal{Kind: acl.Owner}, Type: acl.Allow},
		{Principal: acl.Principal{Kind: acl.GID, ID: 4294967295}, Type: acl.Allow, Permissions: acl.ReadData | acl.ReadACL, Flags: acl.FileInherit | acl.Inherited},
		{Principal: acl.Principal{Kind: acl.Group}, Type: acl.Audit, Flags: acl.SuccessfulAccess},
		{Principal: acl.Principal{Kind: acl.Everyone}, Type: acl.Alarm},
		{Principal: acl.Principal{Kind: acl.Owner}, Type: acl.Allow},
	}
	var output bytes.Buffer
	if err := encodeACL(&output, acl.Inspection{UID: 1001, GID: 1002, Entries: entries}); err != nil {
		t.Fatal(err)
	}
	text := output.String()
	for _, expected := range []string{
		`"version":1,"acl_type":"nfsv4","ownership":{"uid":1001,"gid":1002}`,
		`"principal":{"kind":"uid","id":0}`, `"principal":{"kind":"OWNER@"}`,
		`"permissions":[],"flags":[]`,
		`"permissions":["read_data","read_acl"],"flags":["file_inherit","inherited"]`,
	} {
		if !strings.Contains(text, expected) {
			t.Errorf("export does not contain %s: %s", expected, text)
		}
	}
	text = strings.Replace(text, `"ownership":{"uid":1001,"gid":1002},`, "", 1)
	text = strings.Replace(text, `"read_data","read_acl"`, `"read_acl","read_data"`, 1)
	decoded, err := decodeACL(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(decoded, entries) {
		t.Fatalf("decoded ACL = %+v; want %+v", decoded, entries)
	}
}

func TestACLJSONRejectsInvalidDocuments(t *testing.T) {
	const valid = `{"version":1,"acl_type":"nfsv4","ownership":{"uid":0,"gid":0},"entries":[{"principal":{"kind":"gid","id":0},"type":"allow","permissions":["read_data"],"flags":[]}]}`
	for _, tc := range []struct{ name, old, replacement, diagnostic string }{
		{"malformed", `"flags":[]`, `"flags":[}`, "invalid character"},
		{"duplicate root field", `"version":1`, `"version":1,"version":1`, "duplicate field"},
		{"duplicate nested field", `"id":0`, `"id":0,"id":0`, "duplicate field"},
		{"unknown case", `"version":1`, `"Version":1`, "unknown field"},
		{"version", `"version":1`, `"version":2`, "unsupported ACL document version"},
		{"ACL type", `"nfsv4"`, `"posix"`, "unsupported ACL type"},
		{"null ownership", `{"uid":0,"gid":0}`, `null`, "ownership"},
		{"null UID", `"uid":0`, `"uid":null`, "null is not allowed"},
		{"missing ID", `,"id":0`, "", "missing field"},
		{"bad ID", `"id":0`, `"id":4294967296`, "uint32"},
		{"symbolic ID", `"kind":"gid"`, `"kind":"OWNER@"`, "unexpected id"},
		{"entry type", `"type":"allow"`, `"type":"other"`, "unsupported entry type"},
		{"unknown permission", `["read_data"]`, `["other"]`, "unknown token"},
		{"duplicate permission", `["read_data"]`, `["read_data","read_data"]`, "duplicate token"},
		{"null token", `["read_data"]`, `[null]`, "unknown token"},
		{"null flags", `"flags":[]`, `"flags":null`, "null is not allowed"},
		{"missing flags", `,"flags":[]`, "", "missing field"},
		{"trailing document", valid, valid + ` {}`, "unexpected data"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			document := strings.Replace(valid, tc.old, tc.replacement, 1)
			if _, err := decodeACL(strings.NewReader(document)); err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("decodeACL error = %v; want %q", err, tc.diagnostic)
			}
		})
	}
}
