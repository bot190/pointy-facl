package main

import (
	"fmt"
	"os/user"
	"strconv"
	"strings"

	"github.com/bot190/pointy-facl/internal/acl"
)

func formatInspection(result acl.Inspection, lookupUser func(string) (*user.User, error), lookupGroup func(string) (*user.Group, error)) string {
	userName, groupName := nameResolvers(lookupUser, lookupGroup)
	var report strings.Builder
	fmt.Fprintf(&report, "Owner: %s\nGroup: %s\nACL:\n", identity("UID", result.UID, userName(result.UID)), identity("GID", result.GID, groupName(result.GID)))
	for _, entry := range result.Entries {
		writeACLEntry(&report, entry, result, userName, groupName)
	}
	return report.String()
}

func nameResolvers(lookupUser func(string) (*user.User, error), lookupGroup func(string) (*user.Group, error)) (func(uint32) string, func(uint32) string) {
	users := make(map[uint32]string)
	groups := make(map[uint32]string)
	userName := func(id uint32) string {
		if name, ok := users[id]; ok {
			return name
		}
		if lookupUser == nil {
			return ""
		}
		if account, err := lookupUser(strconv.FormatUint(uint64(id), 10)); err == nil {
			users[id] = account.Username
		} else {
			users[id] = ""
		}
		return users[id]
	}
	groupName := func(id uint32) string {
		if name, ok := groups[id]; ok {
			return name
		}
		if lookupGroup == nil {
			return ""
		}
		if group, err := lookupGroup(strconv.FormatUint(uint64(id), 10)); err == nil {
			groups[id] = group.Name
		} else {
			groups[id] = ""
		}
		return groups[id]
	}

	return userName, groupName
}

func writeACLEntry(report *strings.Builder, entry acl.Entry, result acl.Inspection, userName, groupName func(uint32) string) {
	var principal, annotation string
	switch who := entry.Principal; who.Kind {
	case acl.UID:
		principal = fmt.Sprintf("user:%d", who.ID)
		annotation = userName(who.ID)
	case acl.GID:
		principal = fmt.Sprintf("group:%d", who.ID)
		annotation = groupName(who.ID)
	case acl.Owner:
		principal, annotation = string(who.Kind), identity("UID", result.UID, userName(result.UID))
	case acl.Group:
		principal, annotation = string(who.Kind), identity("GID", result.GID, groupName(result.GID))
	case acl.NFSUser, acl.NFSGroup:
		principal = fmt.Sprintf("%s:%q", who.Kind, who.Name)
	default:
		principal = string(who.Kind)
	}
	fmt.Fprintf(report, "%s:%s:%s:%s", principal, compactMask(uint16(entry.Permissions), "rwxpDdaARWcCos"), compactMask(uint16(entry.Flags), "fdinSFI"), entry.Type)
	if annotation != "" {
		fmt.Fprintf(report, "\t%s", annotation)
	}
	report.WriteByte('\n')
}

func identity(kind string, id uint32, name string) string {
	if name == "" {
		return fmt.Sprintf("%s %d", kind, id)
	}
	return fmt.Sprintf("%s (%s %d)", name, kind, id)
}

func compactMask(mask uint16, letters string) string {
	result := []byte(letters)
	for i := range result {
		if mask&(1<<i) == 0 {
			result[i] = '-'
		}
	}
	return string(result)
}
