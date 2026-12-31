package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"slices"

	"github.com/bot190/pointy-facl/internal/acl"
)

const (
	aclJSONVersion = 1
	aclJSONType    = "nfsv4"
)

type jsonOwnership struct {
	UID uint32 `json:"uid"`
	GID uint32 `json:"gid"`
}

type jsonPrincipal struct {
	Kind acl.PrincipalKind `json:"kind"`
	ID   *uint32           `json:"id,omitempty"`
}

type jsonEntry struct {
	Principal   jsonPrincipal `json:"principal"`
	Type        acl.EntryType `json:"type"`
	Permissions []string      `json:"permissions"`
	Flags       []string      `json:"flags"`
}

type jsonACL struct {
	Version   int           `json:"version"`
	ACLType   string        `json:"acl_type"`
	Ownership jsonOwnership `json:"ownership"`
	Entries   []jsonEntry   `json:"entries"`
}

// These token orders match the bit positions in the shared ACL model.
var permissionTokens = []string{
	"read_data", "write_data", "execute", "append_data", "delete_child", "delete",
	"read_attributes", "write_attributes", "read_named_attributes", "write_named_attributes",
	"read_acl", "write_acl", "write_owner", "synchronize",
}

var flagTokens = []string{
	"file_inherit", "directory_inherit", "inherit_only", "no_propagate_inherit",
	"successful_access", "failed_access", "inherited",
}

func encodeACL(w io.Writer, result acl.Inspection) error {
	document := jsonACL{
		Version: aclJSONVersion, ACLType: aclJSONType,
		Ownership: jsonOwnership{UID: result.UID, GID: result.GID},
		Entries:   make([]jsonEntry, 0, len(result.Entries)),
	}
	for i, entry := range result.Entries {
		encoded, err := encodeACLEntry(entry)
		if err != nil {
			return fmt.Errorf("entry %d: %w", i+1, err)
		}
		document.Entries = append(document.Entries, encoded)
	}
	return json.NewEncoder(w).Encode(document)
}

func encodeACLEntry(entry acl.Entry) (jsonEntry, error) {
	principal := jsonPrincipal{Kind: entry.Principal.Kind}
	switch principal.Kind {
	case acl.UID, acl.GID:
		principal.ID = &entry.Principal.ID
	case acl.Owner, acl.Group, acl.Everyone:
	default:
		return jsonEntry{}, fmt.Errorf("unsupported principal kind %q", principal.Kind)
	}
	if !supportedEntryType(entry.Type) {
		return jsonEntry{}, fmt.Errorf("unsupported entry type %q", entry.Type)
	}
	if uint16(entry.Permissions)>>len(permissionTokens) != 0 || uint16(entry.Flags)>>len(flagTokens) != 0 {
		return jsonEntry{}, fmt.Errorf("unsupported permission or flag bits")
	}
	return jsonEntry{
		Principal: principal, Type: entry.Type,
		Permissions: encodeTokens(uint16(entry.Permissions), permissionTokens),
		Flags:       encodeTokens(uint16(entry.Flags), flagTokens),
	}, nil
}

func encodeTokens(mask uint16, tokens []string) []string {
	names := make([]string, 0)
	for i, name := range tokens {
		if mask&(1<<i) != 0 {
			names = append(names, name)
		}
	}
	return names
}

func decodeACL(r io.Reader) ([]acl.Entry, error) {
	fields, err := readJSONObject(r, []string{"version", "acl_type", "entries"}, "ownership")
	if err != nil {
		return nil, err
	}
	version, err := jsonField[int](fields, "version")
	if err != nil {
		return nil, err
	}
	if version != aclJSONVersion {
		return nil, fmt.Errorf("unsupported ACL document version %d", version)
	}
	aclType, err := jsonField[string](fields, "acl_type")
	if err != nil {
		return nil, err
	}
	if aclType != aclJSONType {
		return nil, fmt.Errorf("unsupported ACL type %q", aclType)
	}
	if ownership, present := fields["ownership"]; present {
		if err := validateJSONOwnership(ownership); err != nil {
			return nil, fmt.Errorf("ownership: %w", err)
		}
	}
	rawEntries, err := jsonField[[]json.RawMessage](fields, "entries")
	if err != nil {
		return nil, err
	}
	entries := make([]acl.Entry, 0, len(rawEntries))
	for i, raw := range rawEntries {
		entry, err := decodeACLEntry(raw)
		if err != nil {
			return nil, fmt.Errorf("entry %d: %w", i+1, err)
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func validateJSONOwnership(raw json.RawMessage) error {
	fields, err := readJSONObject(bytes.NewReader(raw), []string{"uid", "gid"})
	if err != nil {
		return err
	}
	for _, name := range []string{"uid", "gid"} {
		if _, err := jsonField[uint32](fields, name); err != nil {
			return err
		}
	}
	return nil
}

func decodeACLEntry(raw json.RawMessage) (acl.Entry, error) {
	fields, err := readJSONObject(bytes.NewReader(raw), []string{"principal", "type", "permissions", "flags"})
	if err != nil {
		return acl.Entry{}, err
	}
	principal, err := decodeJSONPrincipal(fields["principal"])
	if err != nil {
		return acl.Entry{}, fmt.Errorf("principal: %w", err)
	}
	entryType, err := jsonField[acl.EntryType](fields, "type")
	if err != nil {
		return acl.Entry{}, err
	}
	if !supportedEntryType(entryType) {
		return acl.Entry{}, fmt.Errorf("unsupported entry type %q", entryType)
	}
	permissions, err := decodeTokens(fields, "permissions", permissionTokens)
	if err != nil {
		return acl.Entry{}, err
	}
	flags, err := decodeTokens(fields, "flags", flagTokens)
	if err != nil {
		return acl.Entry{}, err
	}
	return acl.Entry{
		Principal: principal, Type: entryType,
		Permissions: acl.Permissions(permissions), Flags: acl.Flags(flags),
	}, nil
}

func decodeJSONPrincipal(raw json.RawMessage) (acl.Principal, error) {
	fields, err := readJSONObject(bytes.NewReader(raw), []string{"kind"}, "id")
	if err != nil {
		return acl.Principal{}, err
	}
	kind, err := jsonField[acl.PrincipalKind](fields, "kind")
	if err != nil {
		return acl.Principal{}, err
	}
	principal := acl.Principal{Kind: kind}
	switch kind {
	case acl.UID, acl.GID:
		if _, present := fields["id"]; !present {
			return acl.Principal{}, fmt.Errorf("missing field %q", "id")
		}
		principal.ID, err = jsonField[uint32](fields, "id")
		return principal, err
	case acl.Owner, acl.Group, acl.Everyone:
		if _, present := fields["id"]; present {
			return acl.Principal{}, fmt.Errorf("unexpected id for %s", kind)
		}
		return principal, nil
	default:
		return acl.Principal{}, fmt.Errorf("unsupported principal kind %q", kind)
	}
}

func supportedEntryType(entryType acl.EntryType) bool {
	switch entryType {
	case acl.Allow, acl.Deny, acl.Audit, acl.Alarm:
		return true
	default:
		return false
	}
}

func decodeTokens(fields map[string]json.RawMessage, field string, tokens []string) (uint16, error) {
	names, err := jsonField[[]string](fields, field)
	if err != nil {
		return 0, err
	}
	var mask uint16
	for _, name := range names {
		index := slices.Index(tokens, name)
		if index < 0 {
			return 0, fmt.Errorf("%s: unknown token %q", field, name)
		}
		bit := uint16(1) << index
		if mask&bit != 0 {
			return 0, fmt.Errorf("%s: duplicate token %q", field, name)
		}
		mask |= bit
	}
	return mask, nil
}

func readJSONObject(r io.Reader, required []string, optional ...string) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(r)
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	if token != json.Delim('{') {
		return nil, fmt.Errorf("expected a JSON object")
	}
	fields := make(map[string]json.RawMessage, len(required)+len(optional))
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		name := token.(string) // The decoder only accepts string keys inside an object.
		if _, present := fields[name]; present {
			return nil, fmt.Errorf("duplicate field %q", name)
		}
		if !slices.Contains(required, name) && !slices.Contains(optional, name) {
			return nil, fmt.Errorf("unknown field %q", name)
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		fields[name] = value
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err != nil {
			return nil, fmt.Errorf("after JSON object: %w", err)
		}
		return nil, fmt.Errorf("unexpected data after JSON object")
	}
	for _, name := range required {
		if _, present := fields[name]; !present {
			return nil, fmt.Errorf("missing field %q", name)
		}
	}
	return fields, nil
}

func jsonField[T any](fields map[string]json.RawMessage, name string) (T, error) {
	var value T
	if bytes.Equal(fields[name], []byte("null")) {
		return value, fmt.Errorf("%s: null is not allowed", name)
	}
	if err := json.Unmarshal(fields[name], &value); err != nil {
		return value, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}
