# Design

## Context

The FreeBSD inspection backend reads one object's numeric ownership and ACL entries in stored order. The access command evaluates that ordered representation for a particular credential set. Diff needs a structural comparison that callers can use independently of any user lookup or terminal formatting.

## Goals / Non-Goals

Compare live objects and expose reusable structured differences. Effective access comparisons remain the responsibility of the access command.

## Decisions

- Put exact comparison in the ACL package over two inspections. Return owner and group changes independently from exact ordered-entry equality. Keep entry type, principal kind and identity, permission mask, and flags in the comparison.
- Compute ordered entry details for the two-path report. Align exact entry matches deterministically and include one-based positions for affected entries on both sides. Reordering remains visible through the positions and edits. The exact comparison used by scan can run without aligning entry edits for each pair.
- Reuse the existing backend and permission vocabulary. Resolve names only for display after comparison. Distinguish the successful status for a difference from the status for an error so scripts can use the command without parsing text.
- Give the CLI a thin renderer over the comparison so a TUI can render the same data directly.

## Risks / Trade-offs

- Repeated entries can have more than one valid alignment. Fix a tie-breaking rule and test deterministic output across repeated comparisons.
- Identical symbolic entries can refer to different accounts on differently owned objects. Report numeric ownership independently alongside the ACL result.
