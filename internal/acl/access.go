package acl

import "fmt"

// PermissionDecision records the first matching entry that allowed or denied a permission.
type PermissionDecision struct {
	EntryNumber int
	Principal   Principal
	Type        EntryType
}

// EvaluateAccess returns the decisions made by the object's ACL for the supplied
// credentials. Permissions absent from the result have no grant.
func EvaluateAccess(object Inspection, uid uint32, groups map[uint32]struct{}) (map[Permissions]PermissionDecision, error) {
	decisions := make(map[Permissions]PermissionDecision)
	var decided Permissions
	for index, entry := range object.Entries {
		if entry.Flags&InheritOnly != 0 || entry.Type == Audit || entry.Type == Alarm {
			continue
		}
		if entry.Type != Allow && entry.Type != Deny {
			return nil, fmt.Errorf("entry %d: unsupported type %q", index+1, entry.Type)
		}
		if entry.Permissions & ^(Synchronize|(Synchronize-1)) != 0 {
			return nil, fmt.Errorf("entry %d: unsupported permission bits", index+1)
		}

		var matches bool
		switch entry.Principal.Kind {
		case Owner:
			matches = uid == object.UID
		case UID:
			matches = uid == entry.Principal.ID
		case Group:
			_, matches = groups[object.GID]
		case GID:
			_, matches = groups[entry.Principal.ID]
		case Everyone:
			matches = true
		default:
			return nil, fmt.Errorf("entry %d: unsupported principal kind %q", index+1, entry.Principal.Kind)
		}
		if !matches {
			continue
		}
		undecided := entry.Permissions &^ decided
		for permission := ReadData; permission <= Synchronize; permission <<= 1 {
			if undecided&permission != 0 {
				decisions[permission] = PermissionDecision{
					EntryNumber: index + 1,
					Principal:   entry.Principal,
					Type:        entry.Type,
				}
			}
		}
		decided |= undecided
	}
	return decisions, nil
}
