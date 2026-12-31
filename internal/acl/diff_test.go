package acl

import (
	"slices"
	"testing"
)

func TestCompare(t *testing.T) {
	entry := Entry{Principal: Principal{Kind: UID, ID: 42}, Type: Allow, Permissions: ReadData}
	other := Entry{Principal: Principal{Kind: NFSUser, Name: "alice@example.org"}, Type: Deny, Permissions: WriteData}
	left := Inspection{UID: 1000, GID: 100, Entries: []Entry{entry, other, entry}}

	for _, tt := range []struct {
		name  string
		right Inspection
		want  Differences
	}{
		{"equal", left, Differences{}},
		{"owner", Inspection{1001, 100, left.Entries}, Differences{Owner: true}},
		{"group", Inspection{1000, 101, left.Entries}, Differences{Group: true}},
		{"order", Inspection{1000, 100, []Entry{entry, entry, other}}, Differences{ACL: true}},
		{"duplicate", Inspection{1000, 100, []Entry{entry, other}}, Differences{ACL: true}},
		{"empty", Inspection{1000, 100, nil}, Differences{ACL: true}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := Compare(left, tt.right); got != tt.want {
				t.Errorf("Compare = %+v, want %+v", got, tt.want)
			}
		})
	}
	for _, tt := range []struct {
		name string
		edit func(*Entry)
	}{
		{"principal kind", func(e *Entry) { e.Principal.Kind = GID }},
		{"principal ID", func(e *Entry) { e.Principal.ID++ }},
		{"entry type", func(e *Entry) { e.Type = Deny }},
		{"permission", func(e *Entry) { e.Permissions |= WriteData }},
		{"flag", func(e *Entry) { e.Flags = Inherited }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			changed := entry
			tt.edit(&changed)
			right := Inspection{UID: left.UID, GID: left.GID, Entries: []Entry{changed, other, entry}}
			if got := Compare(left, right); got != (Differences{ACL: true}) {
				t.Errorf("Compare = %+v, want ACL difference only", got)
			}
		})
	}
	named := other
	named.Principal.Name = "bob@example.org"
	right := Inspection{UID: left.UID, GID: left.GID, Entries: []Entry{entry, named, entry}}
	if got := Compare(left, right); got != (Differences{ACL: true}) {
		t.Errorf("Compare with changed named principal = %+v", got)
	}
	if got := Compare(Inspection{}, Inspection{Entries: []Entry{}}); got != (Differences{}) {
		t.Errorf("Compare nil and empty ACL = %+v", got)
	}
}

func TestCompareEntries(t *testing.T) {
	first := Entry{Principal: Principal{Kind: Owner}, Type: Allow, Permissions: ReadData}
	second := Entry{Principal: Principal{Kind: Group}, Type: Deny, Permissions: WriteData}
	changed := second
	changed.Flags = Inherited

	for _, tt := range []struct {
		name        string
		left, right []Entry
		want        []EntryEdit
	}{
		{"equal", []Entry{first, second}, []Entry{first, second}, nil},
		{"insert", []Entry{first}, []Entry{second, first}, []EntryEdit{{Entry: second, RightPosition: 1}}},
		{"remove", []Entry{first, second}, []Entry{first}, []EntryEdit{{Entry: second, LeftPosition: 2}}},
		{"changed", []Entry{first, second}, []Entry{first, changed}, []EntryEdit{
			{Entry: second, LeftPosition: 2}, {Entry: changed, RightPosition: 2},
		}},
		{"reordered duplicates", []Entry{first, second, first}, []Entry{first, first, second}, []EntryEdit{
			{Entry: second, LeftPosition: 2}, {Entry: second, RightPosition: 3},
		}},
		{"empty left", nil, []Entry{first}, []EntryEdit{{Entry: first, RightPosition: 1}}},
		{"empty right", []Entry{second}, nil, []EntryEdit{{Entry: second, LeftPosition: 1}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := CompareEntries(tt.left, tt.right); !slices.Equal(got, tt.want) {
				t.Fatalf("CompareEntries = %+v, want %+v", got, tt.want)
			}
		})
	}
}
