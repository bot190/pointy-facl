# Proposal

## Why

Operators can apply an exported ACL to one object today. Updating an existing tree requires invoking the command for each path and adapting directory inheritance flags for files.

## What Changes

- Add `pointy-facl apply --recursive --from FILE DIRECTORY` and support the existing stdin form with `--from -`.
- Replace ACLs on the root and its regular file and directory descendants. Preserve the ordered ACL on directories and derive a file-compatible ACL using the FreeBSD `setfacl -R` entry conversion rules.
- Prepare both native ACLs once before writing. Add a FreeBSD benchmark to measure end-to-end recursive throughput.
- Process children before their directory, skip symbolic links, and report partial failures with a nonzero status.

## Capabilities

### New Capabilities

### Modified Capabilities

- `acl-application` gains opt-in recursive replacement, file entry conversion, and reporting for partial results.

## Impact

The Cobra apply command gains one flag. The ACL backend gains a tree operation that reuses prepared native ACLs. The README and existing FreeBSD Go integration suite will cover recursive operation and its failure cases.
