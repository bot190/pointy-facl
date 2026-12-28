# Spec Delta

## ADDED Requirements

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
