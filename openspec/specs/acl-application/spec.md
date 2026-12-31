# acl-application Specification

## Purpose

Let an operator replace the ordered NFSv4 ACL on a FreeBSD file or directory using a saved or piped ACL export.

## Requirements

### Requirement: Read an exported ACL from a file or stdin

The CLI SHALL accept `pointy-facl apply --from FILE DESTINATION` for a JSON input file and `pointy-facl apply --from - DESTINATION` for stdin. It SHALL require a single versioned NFSv4 ACL document and one existing regular file or directory destination.

#### Scenario: Apply a saved export

- **WHEN** the operator supplies a readable JSON export file and a supported destination
- **THEN** the command uses that document as the replacement ACL

#### Scenario: Apply a piped export

- **WHEN** the operator pipes a JSON inspection export into `apply --from - DESTINATION`
- **THEN** the command uses the document from stdin as the replacement ACL

### Requirement: Replace the destination ACL in supplied order

The CLI SHALL request replacement of the destination's entire ACL with the supplied entries in order. It SHALL preserve the destination's UID and GID and target only the specified object. Special principals SHALL retain their meaning on the destination, and numeric identities SHALL be applied by ID and kind.

#### Scenario: Replace a file ACL

- **WHEN** a valid document is applied to a file with a different ACL
- **THEN** the supplied ACL replaces the destination's previous entries in the supplied order
- **AND** the destination's UID and GID retain their previous values even if source ownership differs

#### Scenario: Replace a directory ACL

- **WHEN** a valid document with directory inheritance flags is applied to a directory
- **THEN** the destination directory receives those entries and inheritance flags
- **AND** no existing child is updated by the command

### Requirement: Validate the document before replacing the ACL

The CLI SHALL validate the complete JSON input against the supported version before attempting to change the destination. It SHALL report input failures on stderr and exit nonzero.

#### Scenario: Reject malformed or unsupported input

- **WHEN** the input cannot be read or contains malformed JSON, an unsupported version or ACL type, unknown fields, invalid entry fields, or additional JSON values
- **THEN** the command reports the input failure without attempting ACL replacement

### Requirement: Report destination failures

The CLI SHALL identify the destination and report the reason on stderr with a nonzero exit status if it cannot access the destination or complete the requested replacement. A successful replacement SHALL exit zero.

#### Scenario: Reject an ACL incompatible with the destination

- **WHEN** the filesystem rejects the supplied ACL or lacks NFSv4 ACL support
- **THEN** the command reports the failure and exits nonzero

#### Scenario: Replacement support is unavailable

- **WHEN** the binary was built without a native replacement backend
- **THEN** the command reports that replacement support is unavailable and exits nonzero
