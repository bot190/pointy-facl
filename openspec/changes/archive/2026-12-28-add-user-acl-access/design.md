# Design

## Context

The inspection backend returns numeric ownership and ordered ACL entries from one open descriptor. The existing name lookups in the inspection report add display annotations. The apply command already decodes version 1 input into ordered ACL entries and uses the destination's ownership when replacing the ACL. See [the proposal](proposal.md) for motivation.

## Goals / Non-Goals

The report answers which permission bits the target object's ACL grants for the resolved account. Parent-directory traversal, operation-specific kernel checks, privilege overrides, session-specific credentials, and recursive application are outside this calculation.

## Decisions

- Register `access` alongside `apply` in Cobra and require a single path plus a username. Keep the existing command escape for paths named `access`. Reuse the CLI's argument and operation error handling.
- Resolve the account by username through the FreeBSD host. Use Go's `os/user` account lookup and group enumeration through an injectable resolver. Include the account's primary GID explicitly, deduplicate group IDs, and use the numeric credentials for comparisons. Resolve this credential set once per invocation so both sides of a preview use the same membership.
- Evaluate stored entries in a pure Go function over the existing ACL representation. Record the first applicable decision for each permission bit and its entry position. Retain the ordinal from the input ACL when skipping an entry so that operators can locate the decision in an inspection report or export. Report an error if evaluation encounters an unsupported principal in an applicable allow or deny entry. [FreeBSD ACL evaluation](https://cgit.freebsd.org/src/tree/sys/kern/subr_acl_nfs4.c#n1539)
- Inspect the destination once and reuse its ownership for both evaluations. In preview mode, use the existing `readACLInput` helper so the same file and stdin inputs, validation, and diagnostics are available. Evaluate the decoded entries as one replacement ACL. The operator needs to be able to open the destination and read its ACL through the existing inspection backend.
- Produce a text report using the existing permission names from the JSON export. In preview mode, show current and projected decisions in the same permission order. A gain or loss is a change in whether the ACL grants a bit. A move between explicit denial and no grant remains visible in the detail without making it a gain or loss.

## Risks / Trade-offs

- Host account data can differ from the credentials used by an existing session or a remote client. Show the UID and GIDs used in the report and label the result as a per-object ACL calculation.
- The filesystem can enforce additional rules during an actual operation or reject a proposed ACL during replacement. Describe the preview as an ACL comparison and explain the scope in command help and the README.
- A membership lookup error can change the apparent outcome for both allow and deny entries. Return an error before emitting any report when credentials cannot be resolved.
