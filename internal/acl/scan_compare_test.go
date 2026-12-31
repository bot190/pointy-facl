package acl

import "testing"

func TestCompareForScan(t *testing.T) {
	a := Entry{Principal: Principal{Kind: Owner}, Type: Allow, Permissions: ReadData}
	b := Entry{Principal: Principal{Kind: Group}, Type: Audit, Permissions: WriteData, Flags: SuccessfulAccess}
	withFlags := func(entry Entry, flags Flags) Entry {
		entry.Flags = flags
		return entry
	}
	for _, tc := range []struct {
		name    string
		entries []Entry
		want    ScanDifferences
	}{
		{"exact", []Entry{a, b, a}, ScanDifferences{}},
		{"file inherit", []Entry{withFlags(a, FileInherit), b, a}, ScanDifferences{InheritanceOnly: true}},
		{"directory inherit", []Entry{withFlags(a, DirectoryInherit), b, a}, ScanDifferences{InheritanceOnly: true}},
		{"no propagate", []Entry{withFlags(a, NoPropagateInherit), b, a}, ScanDifferences{InheritanceOnly: true}},
		{"inherited", []Entry{withFlags(a, Inherited), b, a}, ScanDifferences{InheritanceOnly: true}},
		{"extra inherit-only", []Entry{a, withFlags(a, InheritOnly), b, a}, ScanDifferences{InheritanceOnly: true}},
		{"changed applicability", []Entry{withFlags(a, InheritOnly), b, a}, ScanDifferences{OtherACL: true}},
		{"audit flags", []Entry{a, withFlags(b, FailedAccess), a}, ScanDifferences{OtherACL: true}},
		{"permission", []Entry{{Principal: a.Principal, Type: a.Type, Permissions: Execute}, b, a}, ScanDifferences{OtherACL: true}},
		{"principal", []Entry{{Principal: b.Principal, Type: a.Type, Permissions: a.Permissions}, b, a}, ScanDifferences{OtherACL: true}},
		{"type", []Entry{{Principal: a.Principal, Type: Deny, Permissions: a.Permissions}, b, a}, ScanDifferences{OtherACL: true}},
		{"order", []Entry{a, a, b}, ScanDifferences{OtherACL: true}},
		{"duplicate", []Entry{a, b}, ScanDifferences{OtherACL: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := compareForScan(Inspection{UID: 1, GID: 2, Entries: []Entry{a, b, a}}, Inspection{UID: 3, GID: 2, Entries: tc.entries})
			tc.want.Owner = true
			if got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
