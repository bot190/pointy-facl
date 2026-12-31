# Spec Delta

## ADDED Requirements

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
