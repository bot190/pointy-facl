# Tasks

## 1. Account credentials and ACL evaluation

- [x] 1.1 Add host username and group resolution with an injectable lookup. Verify primary GID inclusion, supplementary IDs, deduplication, and user and group lookup failures in unit tests.
- [x] 1.2 Evaluate ordered ACL entries by permission bit and retain each deciding entry's original position. Verify user and group matching, special principals, allow and deny precedence, no grant, ignored entry types and flags, and unsupported principals in unit tests.

## 2. Current access and replacement preview

- [x] 2.1 Register the access subcommand and render current access from the existing inspection backend. Verify argument validation, help, path disambiguation, report contents, and lookup and inspection errors through CLI tests.
- [x] 2.2 Add the file and stdin preview using the existing ACL input reader. Verify gains, losses, unchanged grants, identical decisions on repeated input, destination ownership overriding source ownership for principal matching, invalid input, and zero ACL write calls through CLI tests.
- [x] 2.3 Document current access and preview examples, the source of group membership, and the per-object scope in the README and help. Check the examples against the CLI tests and help output.
- [x] 2.4 Extend the existing native FreeBSD integration coverage with a group-based ACL report and a preview using an exported ACL. Verify that the live ACL before and after preview is identical and that applying the same export to the test fixture yields the projected ACL decisions.

## 3. Integration verification

- [x] 3.1 Run `task check` and verify the host tests and FreeBSD cross-build pass.
