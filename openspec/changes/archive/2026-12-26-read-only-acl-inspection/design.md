# Design

## Context

The CLI is a Go scaffold, and the existing FreeBSD amd64 cross-build has cgo disabled. The first working backend will use the native FreeBSD ACL API. Operators are assumed to have read access to the target in addition to ACL access.

## Goals and boundaries

Keep platform-specific code behind one read-only Go interface. Retrieve ownership and the ACL from the same open object and make the command's formatting and failure handling testable on development hosts. Inspection reads filesystem metadata only. Support for operators with ACL-only access is deferred.

## Decisions

### Keep the backend contract small

Expose a single inspection operation that accepts a path and returns an ownership and ACL result or an error. The result holds numeric UID and GID values and a slice of typed entries in filesystem order. Preserve the distinction among numeric user and group principals, special principals, and named principals a future backend may supply. Keep entry types, permissions, and flags in shared Go types so callers can use them without native ACL handles or platform constants.

The CLI owns name resolution and rendering. It can format a result from a fake backend and test missing names without depending on a local account database. Passing native handles or formatted ACL text through the interface would tie callers to one backend or make them parse output.

### Read through one descriptor on FreeBSD

Open the selected file or directory read-only. Obtain UID and GID with descriptor-based stat and fetch the ACL with `acl_get_fd_np` and `ACL_TYPE_NFS4`. Translate entries in native iteration order and release the descriptor and native ACL allocation on all exit paths. Using two path-based lookups could pair one object's ownership with another object's ACL if the path is replaced during inspection. One descriptor ties both reads to the same object, though concurrent changes to that object's metadata can still occur between reads.

### Keep the command usable on development hosts

Use `pointy-facl PATH` for inspection and keep the help behavior for an invocation without a path. Write a complete report to standard output after a successful read. Send diagnostics to standard error and return a nonzero status on failure. Select the native backend only in a FreeBSD cgo build. Provide a backend that reports unavailable inspection capability for other builds so those builds retain help and the existing cross-build check remains meaningful.

### Build and test the native binary in CI

Add a GitHub Actions job on pushes and pull requests that boots a FreeBSD amd64 guest on an Ubuntu runner using [Cross Platform Actions](https://github.com/cross-platform-actions/action). Inside the guest, install a Go toolchain that satisfies `go.mod`, run `go test ./...` and `go build` with `CGO_ENABLED=1`, and run the resulting binary with `--help`. Copy the binary back to the runner for upload as `pointy-facl-freebsd-amd64-cgo`. The guest supplies the native compiler and libraries and can execute the binary it builds.

Once the backend is available, run inspection tests in the same job against an isolated guest filesystem with NFSv4 ACLs enabled. Run the inspection command with ordinary user permissions and give that user read access to the success fixtures.

## Risks and verification

- Native ACL translation could drop entries or lose permission and inheritance flags. Verify mixed file and directory ACLs on an ACL-enabled FreeBSD filesystem against the system ACL tool's output, checking order and each field.
- The guest's checkout filesystem may have a different ACL configuration from the target server. Provision the ACL test filesystem explicitly and fail the integration check if its fixture cannot be configured with NFSv4 ACLs.
