# Proposal

## Why

Comparing two inspection reports by hand makes ownership changes and reordered ACL entries easy to miss. A shared comparison also gives the planned directory browser a way to explain what differs between two objects.

## What Changes

- Add read-only `pointy-facl diff LEFT RIGHT` for two live paths.
- Report owner, owning group, and ordered NFSv4 ACL differences independently. Preserve evidence of entry reordering.
- Make the comparison available to the separate `add-acl-scan` change and the planned TUI.

## Capabilities

### New Capabilities

### Modified Capabilities

- `acl-inspection` gains a comparison of the stored ownership and ACL of two objects.

## Impact

The CLI gains a comparison command. The comparison uses the existing FreeBSD inspection backend and ACL types.
