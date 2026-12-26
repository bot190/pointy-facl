# Design

## Context

The CLI reads one object's ownership and ACL through a FreeBSD file descriptor. The ACL package already translates native entries into ordered Go values with typed principals, permissions, and flags. The CLI resolves names and renders the terminal report separately. The FreeBSD cgo CI job enables the Go integration suite with `POINTY_FACL_FREEBSD_INTEGRATION=1`. The suite provisions temporary UFS filesystems with and without NFSv4 ACL support and registers their cleanup with `t.Cleanup`.

## Goals / Non-Goals

**Goals.** Use the same representation for export and import, retain the existing inspection invocation, and make ACL replacement reusable by future CLI and editor features.

**Non-goals.** ACL merging, descendant traversal, ownership changes, cross-host identity remapping, and additional platform backends are outside this change.

## Decisions

### Keep one versioned JSON contract

Encode and decode a dedicated version 1 document using the shared ACL entry model. Explicit field names and string tokens keep the format independent of terminal annotations, Go struct field names, and native bit assignments. Native `getfacl` text was considered for interoperability with FreeBSD tools. JSON gives this CLI a version marker and makes typed identities and optional source metadata explicit.

| Field | Version 1 contract |
| --- | --- |
| `version` | Required integer constant `1`. |
| `acl_type` | Required string constant `nfsv4`. |
| `ownership` | Exported source metadata. Optional on import. If present, contains exactly `uid` and `gid`, both unsigned 32-bit integers. |
| `entries` | Required array of entry objects. Preserve array order, including repeated entries. |
| `entries[].principal` | Required object. `kind` is `OWNER@`, `GROUP@`, `EVERYONE@`, `uid`, or `gid`. An unsigned 32-bit `id` is required for `uid` and `gid`, including when the ID is zero. Special principals have only `kind`. |
| `entries[].type` | Required string. Allowed values are `allow`, `deny`, `audit`, and `alarm`. |
| `entries[].permissions` | Required array of unique permission tokens. |
| `entries[].flags` | Required array of unique flag tokens. |

Permission tokens are `read_data`, `write_data`, `execute`, `append_data`, `delete_child`, `delete`, `read_attributes`, `write_attributes`, `read_named_attributes`, `write_named_attributes`, `read_acl`, `write_acl`, `write_owner`, and `synchronize`.

Flag tokens are `file_inherit`, `directory_inherit`, `inherit_only`, `no_propagate_inherit`, `successful_access`, `failed_access`, and `inherited`.

Export the token sets in the order listed above. The decoder accepts any token order and accepts empty sets as arrays. Version 1 rejects missing required fields, null in place of any defined value, unknown or duplicate object keys, invalid values, and extra JSON values after the document. Surrounding whitespace is allowed. Keep validation independent of filesystem access. The native backend determines whether a structurally valid ACL can be stored on the specific object. Source ownership is validated when present and is informational during apply.

### Preserve the inspection entry point

Add the format flag to root inspection and reserve `apply` as a subcommand, including when invoked with no further arguments. To inspect a path named `apply` in the current directory, pass `-- apply` or `./apply`. Use the existing dependency-injection pattern for tests and inject stdin for the new subcommand. JSON inspection writes one document to stdout. Successful apply is quiet, and usage or operation failures are reported on stderr.

### Replace the ACL through the destination descriptor

Expose a replacement operation that takes a path and an ordered slice of typed entries. After CLI input validation, open the destination using the same descriptor-based regular-file or directory checks as inspection. Build a complete native NFSv4 ACL in memory using the FreeBSD entry, permission, and flag mappings, then submit it in one call to `acl_set_fd_np`. The descriptor ties validation and replacement to one object when its path changes concurrently. Direct native translation keeps the operation independent of external commands and report formatting. Builds without the FreeBSD cgo backend return a clear unavailable error while retaining help.

## Risks / Trade-offs

- Native translation or filesystem handling can affect entry order, principal mapping, and inheritance flags. Extend the existing FreeBSD Go integration suite to exercise saved-file and stdin round trips. Compare stored results independently using numeric `getfacl -nq` output and cover rejected ACLs.
- A numeric ID can refer to different accounts on different hosts. Document that the destination interprets IDs in its own account namespace and resolves the special principals from its own ownership.
- The write path inherits the current backend's readable-descriptor requirement. Cover a permissions failure in the FreeBSD Go suite and document the requirement alongside the filesystem's ACL-write permission.
