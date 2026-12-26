# Pointy FACL

Pointy FACL is a planned terminal editor for NFSv4 access control lists. The first target is a FreeBSD file server, with the same editor accessible from a remote terminal over SSH. The current scaffold builds and displays command help. The browser and ACL operations are planned.

## Development

Use Go 1.26 or later and Task v3.

```sh
task check
task build
./bin/pointy-facl --help
```

`task check` checks Go formatting, runs `go vet` and `go test`, builds for the host, and cross-compiles for FreeBSD amd64. GitHub Actions runs the same checks on pushes and pull requests. The FreeBSD cross-build currently checks the Go scaffold with cgo disabled. The native ACL backend will need a cgo-enabled build and integration tests on FreeBSD.

Download `pointy-facl-freebsd-amd64` from **Artifacts** on a successful CI run. Extract the ZIP and run `chmod +x pointy-facl` before running the binary on FreeBSD.

## Editor goals

- Browse files and directories and show each selected object's owner, group, and ordered ACL. Edit individual entries and their order, preview the change, and reread the stored ACL after saving.
- Show user and group names beside their stable identities. Use the object's UID and GID to annotate `OWNER@` and `GROUP@` with the current owner and owning group while preserving the special principals in the ACL. Show the numeric ID when a name lookup fails.
- Scan directory trees recursively for differences in owner, group, and ACL. The initial comparison design is to compare each entry with its immediate parent and summarize differences on ancestor branches. A directory can then show that something differs deeper in the tree. Track each kind of difference independently, report incomplete scans, and compare ordered ACL entries by identity, type, permissions, and flags. The exact browser indicators are open.

## Architecture

- Use Go and plan the terminal UI around `tview` and `tcell`. Keep filesystem operations and ACL translation outside the UI so recursive scans and comparisons can be tested independently.
- Give the editor an ACL backend that reads and replaces an ordered set of access control entries. Keep principals typed so numeric UIDs and GIDs, NFS names, and special principals retain their meaning. Store resolved display names and file ownership alongside the ACL. The same `OWNER@` entry can apply to different people on two files, which the ownership comparison should show.
- On FreeBSD, use cgo to call the native `libc` ACL APIs with `ACL_TYPE_NFS4`. Prefer descriptor-based `acl_get_fd_np` and `acl_set_fd_np` so the read and write target the same filesystem object. Verify that the descriptor can be opened by users with ACL permissions on the target who lack permission to read file data. Verify round trips on an ACL-enabled filesystem, especially entry ordering and inheritance flags. [FreeBSD ACL API](https://man.freebsd.org/cgi/man.cgi?query=acl&sektion=3)
- A later Linux backend can use `nfs4_getfacl` and `nfs4_setfacl` on a supported NFSv4 mount. SMB support for Linux or Windows is a future option pending validation of how the server maps Windows security descriptors to native ACLs. [Linux NFSv4 ACL tools](https://man7.org/linux/man-pages/man1/nfs4_setfacl.1.html) · [Samba ZFS ACL mapping](https://man.freebsd.org/cgi/man.cgi?query=vfs_zfsacl&sektion=8)
