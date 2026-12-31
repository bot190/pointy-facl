# Spec Delta

## ADDED Requirements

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
