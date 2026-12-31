# Spec Delta

## MODIFIED Requirements

### Requirement: Replace the destination ACL in supplied order

Without `--recursive`, the CLI SHALL request replacement of the specified object's entire ACL with the supplied entries in order. In all modes, it SHALL preserve each destination's UID and GID. Special principals SHALL retain their meaning on each destination, and numeric identities SHALL be applied by ID and kind.

#### Scenario: Replace a file ACL

- **WHEN** a valid document is applied without `--recursive` to a file with a different ACL
- **THEN** the supplied ACL replaces the destination's previous entries in the supplied order
- **AND** the destination's UID and GID retain their previous values even if source ownership differs

#### Scenario: Replace a directory ACL

- **WHEN** a valid document with directory inheritance flags is applied without `--recursive` to a directory
- **THEN** the destination directory receives those entries and inheritance flags
- **AND** no existing child is updated by the command

## ADDED Requirements

### Requirement: Replace ACLs under a directory recursively

The CLI SHALL accept `apply --recursive --from FILE DIRECTORY` and `apply --recursive --from - DIRECTORY`. It SHALL require an existing directory as the recursive root and apply to that directory and its existing regular file and directory descendants. It SHALL skip symbolic links and other special files and attempt each directory after its descendants.

#### Scenario: Replace ACLs in a directory tree

- **WHEN** a valid document is applied recursively to a directory containing files and nested directories
- **THEN** the command attempts every eligible descendant before the ACL write for its parent directory
- **AND** each directory, including the root, receives the supplied ordered ACL and flags

#### Scenario: Encounter a symbolic link

- **WHEN** a descendant is a symbolic link
- **THEN** the command skips the link and leaves its target untouched through that link

#### Scenario: Reject an invalid root

- **WHEN** the recursive destination is a file or a symbolic link, including a link to a directory
- **THEN** the command reports the invalid root on stderr and exits nonzero before writing any ACL

### Requirement: Derive a file ACL from the supplied entries

For regular files in recursive mode, the CLI SHALL replace the entire ACL with the supplied entries in order after omitting entries marked `inherit_only` and clearing `file_inherit`, `directory_inherit`, and `no_propagate_inherit` from remaining entries. It SHALL preserve all other entry fields.

#### Scenario: Convert entries independently

- **WHEN** the input contains both an inherit-only entry and an effective entry for the same principal and entry type
- **THEN** a regular file receives the effective entry and the other retained entries in their original relative order
- **AND** the inherit-only entry is absent and the remaining entries retain their permissions and any `inherited` marker

### Requirement: Report partial recursive application

The CLI SHALL report traversal and replacement failures with the affected path on stderr, continue with other reachable paths when possible, and exit nonzero if any required operation fails. It SHALL report counts of successful writes and failures when a recursive run encounters errors.

#### Scenario: A descendant cannot be updated

- **WHEN** the command can replace some ACLs and a descendant's ACL write fails
- **THEN** it reports the failed path and the partial result, preserves the writes that succeeded, and exits nonzero
