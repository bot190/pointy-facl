# Proposal

## Why

Pointy FACL currently displays help. Inspecting one real object on FreeBSD gives operators a useful first command and gives the project a way to verify how native NFSv4 ACLs appear before building a browser or editor.

## What Changes

- Inspect one file or directory and display its owner, group, and ordered NFSv4 ACL in the terminal.
- Display resolved names alongside stable identities where available, and annotate `OWNER@` and `GROUP@` with the object's current owner and group.
- Keep ACL reads behind a read-only backend boundary so the CLI can use the FreeBSD implementation, test doubles, and later platform implementations through the same interface.
- Verify inspection on an ACL-enabled FreeBSD filesystem with an operator who has read access to the target as well as access to its ACL. Supporting operators with ACL-only access is deferred.
- Directory browsing, ACL editing, and recursive comparison are future increments.

## Capabilities

### New Capabilities

- `acl-inspection` — read and display ownership and the ordered NFSv4 ACL for one filesystem object.

### Modified Capabilities

## Impact

This change affects the Go CLI, shared ACL and ownership types, the FreeBSD backend, and native integration verification. The existing cgo-disabled FreeBSD cross-build covers the scaffold. Verifying the native backend requires a cgo-enabled FreeBSD build and an ACL-enabled filesystem.
