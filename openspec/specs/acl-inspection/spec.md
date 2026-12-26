# acl-inspection Specification

## Purpose

Let an operator inspect a file or directory's ownership and NFSv4 ACL from a terminal without changing either.

## Requirements

### Requirement: Inspect ownership for a single path

The CLI SHALL accept one file or directory path for inspection on FreeBSD and report the object's numeric owner UID and owning group GID along with any resolved names. Inspection SHALL leave ownership and the ACL unchanged.

#### Scenario: Inspect a file or directory

- **WHEN** an operator with read access to a file or directory inspects it and its NFSv4 ACL is readable
- **THEN** the output reports the object's owner UID and group GID with their names where available
- **AND** the object's ownership and ACL are unchanged

### Requirement: Display ordered ACL entries

The CLI SHALL show each NFSv4 ACL entry in stored order, preserving its principal kind and identity, entry type, permissions, and flags.

#### Scenario: Inspect an ACL with mixed entries

- **WHEN** the object has an ACL with multiple entries of different principal kinds, types, permissions, or flags
- **THEN** the output shows one entry for each stored entry in the same order
- **AND** it preserves those distinctions, including inheritance flags

### Requirement: Display principal identities with name annotations

The CLI SHALL retain stable principal identities and display resolved names beside numeric user and group IDs when available. It SHALL display `OWNER@` and `GROUP@` as special principals annotated with the object's owner and owning group, respectively.

#### Scenario: Annotate special principals

- **WHEN** the ACL contains `OWNER@` and `GROUP@` entries
- **THEN** the output preserves the special principal labels and annotates them using the object's UID and GID and any resolved names

#### Scenario: A numeric identity has no resolved name

- **WHEN** a user or group name lookup fails for a numeric identity
- **THEN** the output identifies it by its numeric ID and inspection can still succeed

### Requirement: Report inspection failures

The CLI SHALL report the path and the reason inspection failed and exit with a nonzero status if it cannot open the target for reading or read its ownership or NFSv4 ACL.

#### Scenario: The requested path is missing

- **WHEN** the requested path does not exist
- **THEN** the CLI identifies the path, reports the missing-path error, and exits with a nonzero status

#### Scenario: The NFSv4 ACL is unavailable

- **WHEN** ACL access is denied or the filesystem does not support NFSv4 ACLs
- **THEN** the CLI reports the path and the failure and exits with a nonzero status
- **AND** it does not present an empty ACL as a successful result

#### Scenario: The target cannot be opened for reading

- **WHEN** the operator lacks permission to open the target for reading, including when they can read the ACL through other means
- **THEN** the CLI reports the path and the open failure and exits with a nonzero status
