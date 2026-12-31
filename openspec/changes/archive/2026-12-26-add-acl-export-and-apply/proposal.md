# Proposal

## Why

Operators can inspect a FreeBSD NFSv4 ACL today, but they need a machine-readable form to save it, pipe it to another command, or reuse it on another file or directory.

## What Changes

- Add `pointy-facl --format=json SOURCE` to export a versioned JSON document. Keep the existing terminal report as the default inspection output.
- Add `pointy-facl apply --from FILE DESTINATION` and `pointy-facl apply --from - DESTINATION` to replace the ordered ACL on one existing regular file or directory. Applying an ACL preserves the destination's owner and owning group and targets only the specified object.
- **BREAKING** `pointy-facl apply` selects the apply subcommand. Use `pointy-facl -- apply` or `pointy-facl ./apply` to inspect a file or directory named `apply` in the current directory.
- Validate the complete input before attempting replacement. Report unsupported documents, unavailable ACL support, and failed replacements through standard error and a nonzero exit status.

## Capabilities

### New Capabilities

- `acl-application` covers replacing one destination's NFSv4 ACL from a versioned document supplied by file or stdin.

### Modified Capabilities

- `acl-inspection` gains a machine-readable export that preserves ordered entries and source ownership.

## Impact

The Go CLI gains format selection and an apply command. The ACL package gains a replacement operation backed by the FreeBSD cgo implementation. The README and existing FreeBSD Go integration suite will cover file and stdin workflows. The suite will compare the stored ACLs against numeric `getfacl` output.
