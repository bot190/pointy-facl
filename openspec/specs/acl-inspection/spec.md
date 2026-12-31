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

### Requirement: Export a versioned NFSv4 ACL document

The CLI SHALL support `pointy-facl --format=json PATH`. Successful export SHALL write one JSON document to stdout with `version: 1`, `acl_type: "nfsv4"`, numeric source ownership, and an ordered `entries` array. Each entry SHALL include its typed principal, entry type, permissions, and flags. Inspection without a format flag SHALL continue to produce the terminal report.

#### Scenario: Export an ACL for reuse

- **WHEN** an operator requests JSON inspection of a readable file or directory with an NFSv4 ACL
- **THEN** the output is a document accepted by the apply command's input validation
- **AND** the entries retain their stored order and their principal kinds, numeric IDs where applicable, types, permissions, and flags
- **AND** `OWNER@`, `GROUP@`, and `EVERYONE@` stay symbolic regardless of the source ownership or resolved display names

#### Scenario: Export fails

- **WHEN** the source cannot be inspected successfully
- **THEN** the CLI reports the source and the failure on stderr, exits nonzero, and emits no ACL document

#### Scenario: Inspect without a format flag

- **WHEN** an operator runs `pointy-facl PATH` with an unambiguous path operand
- **THEN** the CLI produces the existing human-readable report

### Requirement: Disambiguate the apply subcommand from a path

The CLI SHALL route bare `pointy-facl apply` to the apply subcommand and accept `pointy-facl -- apply` and `pointy-facl ./apply` for inspection.

#### Scenario: Select apply with no operands

- **WHEN** an operator runs `pointy-facl apply` with no further arguments
- **THEN** apply handles the missing arguments without running inspection

#### Scenario: Inspect a path named apply

- **WHEN** an operator runs `pointy-facl -- apply` or `pointy-facl ./apply`
- **THEN** the CLI inspects the path named `apply` in the current directory

### Requirement: Inspect ACL access for a FreeBSD account

The CLI SHALL accept `pointy-facl access --user USER PATH` for one existing regular file or directory and a username resolvable on the FreeBSD host. It SHALL evaluate the object's NFSv4 ACL using the account's UID, primary GID, and supplementary GIDs from the host account database. It SHALL leave the target unchanged.

#### Scenario: Resolve group and user principals

- **WHEN** the object's ACL includes entries for the selected account's UID, its primary or supplementary groups, or special principals
- **THEN** the command matches numeric users and groups by ID, `OWNER@` by the object's UID, `GROUP@` by membership in the object's GID, and `EVERYONE@` for every account
- **AND** the report identifies the path, account UID, and group IDs used in the calculation

### Requirement: Explain ordered ACL permission decisions

The CLI SHALL report each supported NFSv4 permission as allowed, explicitly denied, or lacking a grant. The first matching allow or deny entry that includes a permission determines its result. Evaluation SHALL use stored entry order and skip inherit-only, audit, and alarm entries. For each decided permission, the report SHALL identify the deciding entry by its one-based position and principal.

#### Scenario: Resolve overlapping user and group entries

- **WHEN** an earlier matching group allow grants read and a later matching user deny includes read and write
- **THEN** read is allowed by the group entry and write is explicitly denied by the user entry
- **AND** reversing the entries makes the user deny decide both permissions

#### Scenario: Distinguish effective and inheritance-only entries

- **WHEN** a permission appears only in inherit-only, audit, alarm, or nonmatching entries
- **THEN** the report shows no grant for that permission
- **AND** an inherited allow or deny entry can decide access if it matches and lacks the inherit-only flag

### Requirement: Preview an ACL replacement for a selected account

The CLI SHALL accept `access --user USER --from FILE PATH` and `--from -` for stdin, with the same JSON input validation as `apply`. It SHALL evaluate the saved entries in supplied order as the entire proposed ACL for the destination. Both evaluations SHALL use the destination's ownership and the same resolved account and groups. The preview SHALL leave the destination unchanged.

#### Scenario: Compare current and proposed access

- **WHEN** the proposed ACL grants a previously unavailable permission or removes an existing grant
- **THEN** the report shows current and projected decisions and identifies the permissions gained and lost
- **AND** the report identifies the deciding entry in each ACL when present

#### Scenario: Preview an export from a differently owned object

- **WHEN** the export records different ownership and contains `OWNER@` or `GROUP@`
- **THEN** the preview matches those principals against the destination's UID and GID

#### Scenario: Keep the same grants

- **WHEN** the ACL replacement would leave the set of granted permissions unchanged
- **THEN** the report shows that there are no gains or losses

### Requirement: Report access evaluation failures

The CLI SHALL report invalid arguments, account or group lookup failures, inspection failures, unsupported access evaluation data, and invalid preview input on stderr with a nonzero status. Lookup, inspection, and input failures SHALL produce no access report.

#### Scenario: Group membership is unavailable

- **WHEN** the host resolves the requested user but fails to retrieve the account's groups
- **THEN** the CLI identifies the account and lookup failure and exits nonzero

#### Scenario: The exported ACL is invalid

- **WHEN** the supplied document fails the input validation used by `apply`
- **THEN** the CLI identifies the input and exits nonzero without a preview

### Requirement: Disambiguate the access subcommand from a path

The CLI SHALL route bare `pointy-facl access` to the access subcommand and accept `pointy-facl -- access` and `pointy-facl ./access` for inspection.

#### Scenario: Invoke access without operands

- **WHEN** the operator invokes `pointy-facl access` without further arguments
- **THEN** the access subcommand handles the missing arguments

#### Scenario: Inspect a path named access

- **WHEN** the operator invokes `pointy-facl -- access` or `pointy-facl ./access`
- **THEN** the CLI inspects the path named `access` in the current directory

### Requirement: Compare ownership and ordered ACLs between paths

The CLI SHALL accept `pointy-facl diff LEFT RIGHT` for two existing FreeBSD files or directories with readable NFSv4 ACLs. It SHALL compare owner UID, owning GID, and ordered ACL entries independently. ACL comparison SHALL include principal identity and kind, entry type, permissions, and flags. The command SHALL leave both objects unchanged.

#### Scenario: Compare ownership independently of entries

- **WHEN** two objects have identical stored ACL entries but different owner UIDs or owning GIDs
- **THEN** the command reports the ownership differences and reports the ACL entries as equal
- **AND** resolved names serve as annotations and symbolic principals retain their labels

#### Scenario: Compare an ordered sequence with duplicate entries

- **WHEN** the ACLs contain the same entries with the same multiplicities in different order
- **THEN** the command reports an ACL difference and shows the order on each side for the affected entries

#### Scenario: Compare entries with different permissions or flags

- **WHEN** one side adds or removes an entry or changes its type, principal, permissions, or flags
- **THEN** the report identifies the affected entries and shows their details on the relevant side

### Requirement: Signal equality, differences, or failure for path comparison

The CLI SHALL exit zero when both objects compare equal, one when a successful comparison finds a difference, and two on invalid invocation or comparison failure. A comparison failure SHALL identify the affected operand and reason on stderr and emit no comparison report.

#### Scenario: Left path cannot be inspected

- **WHEN** inspection of the left operand fails
- **THEN** the command reports that path and the reason and exits with status two

#### Scenario: Compare equal objects

- **WHEN** the numeric ownership and ordered ACL entries are equal
- **THEN** the report indicates equality and the CLI exits zero

#### Scenario: Compare different objects

- **WHEN** the comparison succeeds and at least one value differs
- **THEN** the report shows the differences and the CLI exits with status one

### Requirement: Disambiguate the diff subcommand from a path

The CLI SHALL route bare `pointy-facl diff` to the diff subcommand and accept `pointy-facl -- diff` and `pointy-facl ./diff` for inspection.

#### Scenario: Inspect a path named diff

- **WHEN** the operator invokes `pointy-facl -- diff` or `pointy-facl ./diff`
- **THEN** the CLI inspects the path named `diff` in the current directory
