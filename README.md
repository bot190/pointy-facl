# Pointy FACL

Pointy FACL is a terminal tool for inspecting NFSv4 access control lists on FreeBSD file servers, including over SSH. Directory browsing and ACL editing are planned.

## Development

Use Go 1.26 or later and Task v3.

```sh
task check
task build
./bin/pointy-facl --help
```

`task check` checks Go formatting, runs `go vet` and `go test`, builds for the host, and cross-compiles for FreeBSD amd64 with cgo disabled. GitHub Actions also runs native Go integration tests on the latest FreeBSD 14 and 15 releases for amd64. To run those tests on FreeBSD as an ordinary user with noninteractive `sudo`, use:

```sh
POINTY_FACL_FREEBSD_INTEGRATION=1 CGO_ENABLED=1 go test -count=1 ./...
```

The native tests create and clean up temporary UFS filesystems with and without NFSv4 ACL support.

## Inspect an ACL

Download the `pointy-facl-freebsd-amd64-cgo-<version>` artifact for your FreeBSD release series from a successful CI run. Extract the ZIP, then run these commands on FreeBSD:

```sh
chmod +x pointy-facl
./pointy-facl /path/to/file-or-directory
```

The target must be readable and on a filesystem with NFSv4 ACLs enabled. The report shows numeric IDs alongside any names resolved by the FreeBSD host. To build locally on FreeBSD, run `CGO_ENABLED=1 task build`. The cgo-disabled `pointy-facl-freebsd-amd64` artifact supports the help command.

Use JSON to save an ACL for reuse:

```sh
./pointy-facl --format=json /path/to/source > acl.json
```

Version 1 exports `version`, `acl_type` (`nfsv4`), `ownership` (the source's numeric `uid` and `gid`), and the ordered `entries` array. Each entry contains a typed `principal`, its `type`, and arrays of named `permissions` and `flags`. Numeric principals carry an `id`. `OWNER@`, `GROUP@`, and `EVERYONE@` are symbolic.

## Apply a saved ACL

```sh
./pointy-facl apply --from acl.json /path/to/destination
./pointy-facl --format=json /path/to/source | ./pointy-facl apply --from - /path/to/destination
```

Apply replaces the ACL on one existing, readable file or directory on an NFSv4 ACL-enabled filesystem. The caller needs permission to write that ACL. Applying to a directory updates its ACL, including inheritance flags, and leaves existing children alone. The destination keeps its owner and group. `OWNER@` and `GROUP@` refer to that owner and group, and explicit numeric IDs refer to identities on the destination host.

Use `--recursive` to update an existing directory and its regular file and directory descendants, including the root. The command skips symbolic links and other special files and updates each directory after its children.

```sh
./pointy-facl apply --recursive --from acl.json /path/to/directory
./pointy-facl --format=json /path/to/source | ./pointy-facl apply --recursive --from - /path/to/directory
```

Directories receive the supplied ACL in order. For regular files, apply omits entries with `inherit_only` and clears `file_inherit`, `directory_inherit`, and `no_propagate_inherit` on the remaining entries. It preserves their order and other fields, including the `inherited` flag.

A successful apply is quiet. If recursive apply encounters an error, it continues with reachable entries where possible, keeps successful writes, and exits with status 1. Standard error lists the affected paths and the counts of successful writes and failures.

Use `./pointy-facl -- apply` or `./pointy-facl ./apply` to inspect a path named `apply` in the current directory.

## Check a user's ACL access

```sh
./pointy-facl access --user alice /srv/shared
./pointy-facl access --user alice --from acl.json /srv/shared
```

The command reads one file or directory's NFSv4 ACL and resolves the named account's primary and supplementary groups on the FreeBSD host. It reports which entry grants or explicitly denies each permission and shows where there is no grant.

Use `--from FILE` or `--from -` for stdin to preview an ACL export. The report compares current and projected permissions and lists any gains or losses without writing to the destination. Both calculations use the destination's owner and group.

The report covers the target object's ACL. Actual operations can also depend on ancestor directory permissions, session credentials, and other kernel checks.

Use `./pointy-facl -- access` or `./pointy-facl ./access` to inspect a path named `access`.

## Compare ownership and ACLs

```sh
./pointy-facl diff /srv/shared/team-a /srv/shared/team-b
```

Diff reports the owner, owning group, and ordered NFSv4 ACL independently. ACL
differences show the affected entries with their original positions. A minus
sign identifies the left path and a plus sign identifies the right path.

Diff exits with status 0 if the paths compare equal, 1 if they differ, and 2 if
the comparison fails. Use `./pointy-facl -- diff` or `./pointy-facl ./diff`
to inspect a path named `diff`.

## Scan a directory tree

```sh
./pointy-facl scan /srv/shared
./pointy-facl scan --depth 0 /srv/shared
./pointy-facl scan --progress --depth 3 --max-entries-per-depth 6 /srv/shared
```

Scan compares each reachable regular file and directory with its immediate
parent on FreeBSD. It reads numeric ownership and stored NFSv4 ACLs, skips
symbolic links and special files, and makes no changes. The report identifies
owner and group differences independently. ACL differences are inheritance-only
when both ordered ACLs match after dropping inherit-only entries and ignoring
file-inherit, directory-inherit, no-propagate-inherit, and inherited flags on
the remaining entries. The comparison preserves entry order and duplicates.

The final view shows the root and defaults to two levels below it, with up
to four distinct ordered ACLs across the whole tree at each non-root depth.
For each ACL, the lexicographically first root-relative path is its
representative. The report shows representatives in path order within the
entry cap and includes any omitted ancestor components in their tree labels.
Use `--depth 0` for the root and aggregate results alone. All reachable
descendants contribute to the overall results and branch indicators,
including paths omitted from the display.

By default, scan prints the report after traversal. With `--progress`, scan
prints each top-level comparison before descending and updates branches as
their findings or coverage change. The same final report follows the progress
lines.

The scan continues after read or traversal failures where possible. It lists
the affected paths, marks comparisons that require unreadable data as unknown,
and reports incomplete coverage separately from display omissions. Filesystem
changes during a live scan can affect its results. A complete scan exits with
status 0 even when it finds differences. Incomplete scans exit with status 1.

Use `./pointy-facl -- scan` or `./pointy-facl ./scan` to inspect a path named `scan`.

## Editor goals

- Browse files and directories and show each selected object's owner, group, and ordered ACL. Edit individual entries and their order, preview the change, and reread the stored ACL after saving.
- Show user and group names beside their stable identities. Use the object's UID and GID to annotate `OWNER@` and `GROUP@` with the current owner and owning group while preserving the special principals in the ACL. Show the numeric ID when a name lookup fails.
- Scan directory trees recursively for differences in owner, group, and ACL. The initial comparison design is to compare each entry with its immediate parent and summarize differences on ancestor branches. A directory can then show that something differs deeper in the tree. Track each kind of difference independently, report incomplete scans, and compare ordered ACL entries by identity, type, permissions, and flags. The exact browser indicators are open.

## Architecture

- Use Go and plan the terminal UI around `tview` and `tcell`. Keep filesystem operations and ACL translation outside the UI so recursive scans and comparisons can be tested independently.
- Give the editor an ACL backend that reads and replaces an ordered set of access control entries. Keep principals typed so numeric UIDs and GIDs, NFS names, and special principals retain their meaning. Store resolved display names and file ownership alongside the ACL. The same `OWNER@` entry can apply to different people on two files, which the ownership comparison should show.
- On FreeBSD, use cgo to call `acl_get_fd_np` with `ACL_TYPE_NFS4`. Inspection reads ownership and the ACL through one descriptor. Future editing can use `acl_set_fd_np` on the same descriptor and verify round trips on an ACL-enabled filesystem, especially entry ordering and inheritance flags. Support for operators with ACL access only is deferred. [FreeBSD ACL API](https://man.freebsd.org/cgi/man.cgi?query=acl&sektion=3)
- A later Linux backend can use `nfs4_getfacl` and `nfs4_setfacl` on a supported NFSv4 mount. SMB support for Linux or Windows is a future option pending validation of how the server maps Windows security descriptors to native ACLs. [Linux NFSv4 ACL tools](https://man7.org/linux/man-pages/man1/nfs4_setfacl.1.html) · [Samba ZFS ACL mapping](https://man.freebsd.org/cgi/man.cgi?query=vfs_zfsacl&sektion=8)
