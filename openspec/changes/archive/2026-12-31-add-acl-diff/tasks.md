# Tasks

## 1. Shared comparison

- [x] 1.1 Implement exact ownership and ordered ACL comparison over two inspections. Verify owner and group independently, typed principals, entry type, permissions, flags, order, and duplicates in unit tests.
- [x] 1.2 Add deterministic ordered entry details with original positions. Verify insertions, removals, changed entries, reorderings, and stable alignment of repeated entries in unit tests.

## 2. CLI and documentation

- [x] 2.1 Register read-only `diff LEFT RIGHT` and render ownership and ACL differences. Verify equal, different, and failed comparisons exit with the specified statuses, path disambiguation works, and no write method is invoked.
- [x] 2.2 Add README and help examples and verify them with a FreeBSD ACL fixture that includes a reordered ACL and separately changed ownership.

## 3. Integration verification

- [x] 3.1 Run `task check` and the native FreeBSD integration suite.
