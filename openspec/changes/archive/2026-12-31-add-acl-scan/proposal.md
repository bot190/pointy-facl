# Proposal

## Why

Operators need to locate ownership and ACL differences across directory trees without opening and comparing every path. The planned TUI also needs to show useful results while deeper branches are still being scanned.

## What Changes

- Add read-only `pointy-facl scan ROOT` to compare each eligible descendant with its immediate parent and show a bounded tree of representative ACLs.
- Default to two levels below the root and up to four distinct ordered ACLs across the whole tree at each level. Operators can change both display limits.
- Distinguish inheritance-only ACL differences from changes to effective entries or their order. Report owner and group differences independently.
- Add `--progress` to show top-level results as they become available and update branch indicators during traversal. Keep incomplete branches visible.

## Capabilities

### New Capabilities

### Modified Capabilities

- `acl-inspection` gains recursive comparison with a bounded tree view and incremental branch results.

## Impact

Scan builds on the comparison introduced by `add-acl-diff`. A reusable scanner supplies updates to the CLI and later to the TUI.
