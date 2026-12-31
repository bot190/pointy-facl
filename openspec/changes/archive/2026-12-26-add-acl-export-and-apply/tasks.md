# Tasks

## 1. Versioned JSON export

- [x] 1.1 Implement the version 1 codec from the design. Test round trips with ordered mixed entries, zero-valued IDs, symbolic principals, empty token sets, and optional ownership. Verify rejection of malformed documents, unknown or duplicate keys, unsupported versions, invalid entry values, and trailing JSON.
- [x] 1.2 Wire `--format=json` into inspection and document export usage and the JSON fields in the README. Test JSON stdout, source failures, unknown formats, and the existing default report.

## 2. ACL replacement

- [x] 2.1 Add the replacement operation and the FreeBSD cgo implementation using a single destination descriptor. Translate the supplied ordered entries into a complete native ACL before setting it. Add the unavailable implementation for other builds and verify the native build and the cgo-disabled cross-build.
- [x] 2.2 Add `apply --from FILE DESTINATION` and `apply --from - DESTINATION`, update help, and document both workflows, numeric identities, destination ownership, required destination access, and explicit paths for inspecting an object named `apply`. Test both input sources, bare `apply` dispatch, inspection via `-- apply` and `./apply`, quiet success, input and destination diagnostics, and that invalid input never calls the replacement backend.

## 3. Integration verification

- [x] 3.1 Extend the FreeBSD Go integration suite to export and apply a file ACL from a saved document and a directory ACL through stdin. Compare stored entries in order with numeric `getfacl -nq`, including mixed entry types and inheritance flags. Verify replacement removes destination-only entries, ownership is preserved even when source ownership differs, and existing children retain their ACLs.
- [x] 3.2 Extend the FreeBSD Go suite to exercise malformed input, denied replacement, an incompatible ACL, and unsupported filesystem behavior. Check nonzero status and diagnostics, and use numeric `getfacl -nq` to compare the prior ACL on rejected cases with a readable destination that supports NFSv4 ACLs. Run `task check` and the native suite with `POINTY_FACL_FREEBSD_INTEGRATION=1 CGO_ENABLED=1 go test -count=1 ./...` in the FreeBSD guest.
