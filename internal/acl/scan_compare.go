package acl

import "slices"

// ScanDifferences can describe one comparison or summarize several comparisons.
type ScanDifferences struct {
	Owner           bool
	Group           bool
	InheritanceOnly bool
	OtherACL        bool
	Unknown         bool
}

func compareForScan(parent, child Inspection) ScanDifferences {
	exact := Compare(parent, child)
	result := ScanDifferences{Owner: exact.Owner, Group: exact.Group}
	if exact.ACL {
		result.InheritanceOnly = slices.Equal(withoutInheritance(parent.Entries), withoutInheritance(child.Entries))
		result.OtherACL = !result.InheritanceOnly
	}
	return result
}

func withoutInheritance(entries []Entry) []Entry {
	retained := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		if entry.Flags&InheritOnly == 0 {
			entry.Flags &^= FileInherit | DirectoryInherit | NoPropagateInherit | Inherited
			retained = append(retained, entry)
		}
	}
	return retained
}
