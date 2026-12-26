# Tasks

## 0. Native FreeBSD CI build

- [x] 0.1 Add a push and pull-request job using a FreeBSD amd64 guest on an Ubuntu runner. Verify in a GitHub Actions run that the guest executes `go test ./...` and builds with `CGO_ENABLED=1`, the built binary runs with `--help`, and the job uploads `pointy-facl-freebsd-amd64-cgo`.
- [x] 0.2 Document the native artifact in the README and verify its download name matches the name published by CI.

## 1. Shared backend and terminal command

- [x] 1.1 Define the read-only backend interface, ownership result, and ordered typed ACL entries. Verify that a pure Go fake can supply a result with numeric and special principals through the interface.
- [x] 1.2 Wire `pointy-facl PATH` to the inspector and format the result with name resolution. Test against the fake backend for entry order, principal kinds, entry types, permissions, flags, special-principal annotations, and numeric fallback.
- [x] 1.3 Preserve help behavior and handle usage and inspection failures. Test that help works, extra paths are rejected, and backend errors identify the path and reason on standard error with a nonzero exit status and no success report.

## 2. Native FreeBSD backend

- [x] 2.1 Implement and select the FreeBSD cgo backend. Read ownership and the NFSv4 ACL through one read-only descriptor, translate entries, and release native resources on success and failure. Verify on FreeBSD that the backend can read a file and a directory with readable NFSv4 ACLs.
- [x] 2.2 Provide the unavailable backend for other build configurations and document command usage, the target read-access prerequisite, and the need for a cgo-enabled FreeBSD build. Verify the documented invocation on the native build and verify that a build without the native backend prints help and reports why inspection is unavailable.

## 3. End-to-end verification

- [x] 3.1 Provision an isolated NFSv4-ACL-enabled test filesystem in the FreeBSD CI guest. Run inspection as an ordinary user with read access and verify output against native ownership and ACL tools on fixtures with mixed principals, entry types, permissions, and inheritance flags. Confirm ownership and ACL contents are unchanged after inspection.
- [x] 3.2 In the FreeBSD CI guest, exercise a missing path, a target that cannot be opened for reading, and a filesystem without NFSv4 ACL support. Verify that each reports the path and reason, exits nonzero, and emits no successful ACL report.
- [x] 3.3 Verify the existing `task check` checks and the native FreeBSD CI job pass with the backend and integration tests in place.
