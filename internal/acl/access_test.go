package acl

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestEvaluateAccess(t *testing.T) {
	owner := Principal{Kind: Owner}
	group := Principal{Kind: Group}
	everyone := Principal{Kind: Everyone}
	account := Principal{Kind: UID, ID: 1000}
	supplementary := Principal{Kind: GID, ID: 21}
	object := Inspection{UID: 1000, GID: 20, Entries: []Entry{
		{Principal: Principal{Kind: UID, ID: 1001}, Type: Deny, Permissions: ReadData},
		{Principal: Principal{Kind: GID, ID: 22}, Type: Deny, Permissions: ReadData},
		{Principal: supplementary, Type: Allow, Permissions: ReadData, Flags: Inherited},
		{Principal: account, Type: Deny, Permissions: ReadData | WriteData},
		{Principal: owner, Type: Allow, Permissions: ReadACL},
		{Principal: group, Type: Allow, Permissions: Execute},
		{Principal: everyone, Type: Allow, Permissions: AppendData},
		{Principal: everyone, Type: Allow, Permissions: WriteACL, Flags: InheritOnly},
		{Principal: everyone, Type: Audit, Permissions: Delete},
		{Principal: everyone, Type: Alarm, Permissions: WriteOwner},
	}}
	groups := map[uint32]struct{}{20: {}, 21: {}}
	want := map[Permissions]PermissionDecision{
		ReadData:   {3, supplementary, Allow},
		WriteData:  {4, account, Deny},
		ReadACL:    {5, owner, Allow},
		Execute:    {6, group, Allow},
		AppendData: {7, everyone, Allow},
	}
	got, err := EvaluateAccess(object, 1000, groups)
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("decisions = %+v, error = %v, want %+v", got, err, want)
	}

	slices.Reverse(object.Entries)
	got, err = EvaluateAccess(object, 1000, groups)
	if err != nil || got[ReadData] != (PermissionDecision{7, account, Deny}) {
		t.Fatalf("reversed read decision = %+v, error = %v", got[ReadData], err)
	}

	got, err = EvaluateAccess(object, 1002, nil)
	if err != nil || !maps.Equal(got, map[Permissions]PermissionDecision{AppendData: {4, everyone, Allow}}) {
		t.Fatalf("unrelated account decisions = %+v, error = %v", got, err)
	}
}

func TestEvaluateAccessUnsupportedPrincipal(t *testing.T) {
	object := Inspection{Entries: []Entry{{Principal: Principal{Kind: NFSGroup}, Type: Deny, Permissions: ReadData}}}
	got, err := EvaluateAccess(object, 1000, nil)
	if got != nil || err == nil || !strings.Contains(err.Error(), "entry 1: unsupported principal kind") {
		t.Fatalf("decisions = %+v, error = %v", got, err)
	}
}
