# Proposal

## Why

Operators can inspect an NFSv4 ACL or replace it from a saved export. Determining what a particular account can access requires resolving its group memberships and evaluating the ordered entries by hand, both before and after a proposed replacement.

## What Changes

- Add `pointy-facl access --user USER PATH` to explain the permissions the target object's ACL grants to a FreeBSD account, using its primary and supplementary groups.
- Add `--from FILE` and `--from -` to compare current permissions with the projected result of replacing the target's ACL from the same input used by `apply`.
- Show permission decisions and their deciding entries, highlighting gains and losses in preview mode.

## Capabilities

### New Capabilities

### Modified Capabilities

- `acl-inspection` gains a per-user ACL report and a read-only comparison against a proposed replacement.

## Impact

The CLI gains an `access` subcommand and account and group lookup for the selected user. The evaluator uses the existing FreeBSD inspection backend and ACL representation. Preview uses the existing ACL export decoder. User documentation and CLI tests cover both modes.
