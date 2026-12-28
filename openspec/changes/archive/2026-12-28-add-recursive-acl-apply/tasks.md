# Tasks

## 1. Prepare and apply ACLs in the backend

- [x] 1.1 Extract reusable FreeBSD native ACL construction and write operations from single-object replacement. Derive the ordered file entries and build the two native ACLs once per recursive call before writing. Test conversion with repeated principals, mixed entry types, propagation flags, inherited markers, and unchanged input entries. Run the existing FreeBSD replacement tests to verify single-object behavior.
- [x] 1.2 Add serial tree replacement to the shared backend and its unavailable implementation. Open descendants relative to directory descriptors, reject a symbolic link as the root, skip symbolic links and other special entries in the tree, and write directories after their children. Verify traversal order, cancellation, and path-specific failure accounting, and run the cgo-disabled FreeBSD cross-build.

## 2. Expose recursive apply and verify it on FreeBSD

- [x] 2.1 Add `--recursive` to the Cobra apply command and document file and stdin usage, file conversion, and partial-result diagnostics. Use the existing input validation before calling the backend. Test dispatch for both input sources, malformed input, stderr diagnostics and exit codes, and the existing single-object default.
- [x] 2.2 Extend the FreeBSD Go integration suite with nested directories, regular files, a symbolic link to an out-of-tree target, a directory whose new ACL would impede descent, and a partial write failure. Use `getfacl -nq` and ownership checks to verify expected ordered entries, flags, and ownership. Run `task check` and the opt-in native FreeBSD suite.

## 3. Measure recursive throughput

- [x] 3.1 Add and run an end-to-end FreeBSD Go benchmark for recursive apply using representative flat and nested trees and more than one ACL size. Exclude fixture setup from timing, report objects per second and the filesystem and workload used, and record where follow-up optimization may help. Use the one-time preparation path for every benchmark case.
