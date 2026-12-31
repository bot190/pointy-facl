# Design

## Context

The README's editor goals call for comparing each object with its immediate parent and propagating differences up branches. Recursive apply already opens FreeBSD descendants relative to directory descriptors and skips symlinks and special files. Its postorder write traversal visits a branch deeply before inspecting its siblings. Scan depends on the exact comparison in the separate `add-acl-diff` change.

## Goals / Non-Goals

Produce useful partial results while inspecting a tree, with the same scanner usable by the CLI and TUI. Use a bounded final view to show how stored ACLs vary across depths. The scan compares stored metadata. It does not infer a required inheritance policy or calculate a user's effective access.

## Decisions

- Share descriptor-relative opening and descriptor-based ACL reads with the existing backend where practical. Use a scan-specific traversal order. Read the root and publish each immediate child's comparison before processing deeper descendants. Then descend one branch at a time. Keep open descriptors bounded by traversal depth and revalidate pending directory entries when opening them for descent.
- Use the exact comparison for every parent-child pair. If the ACL differs, compare the retained ACEs in order after dropping inherit-only entries and masking the four inheritance flags listed in the spec. Keep audit and alarm entries and their non-inheritance flags in that comparison. A branch can contain both inheritance-only differences and other ACL differences in different pairs.
- Emit structured updates during traversal with path, comparison result, and coverage state. Propagate descendant indicators to the relevant ancestor branches. Keep a node's own comparison separate from accumulated descendant indicators so the TUI can show both. A missing parent ACL makes the immediate comparison unknown. If the tree can still be traversed, a readable child ACL can serve as the baseline for the next level.
- Build the bounded final view from scan results independently of traversal. At each displayed depth, group readable nodes by exact ordered ACL, using the same entry equality as diff. Select the lexicographically first root-relative path per ACL, then take the first M representatives by path. Preserve entry order, duplicates, and flags in the key. Compare exact sequences to confirm equality if a fingerprint is used.
- Render root and selected paths as a tree. If an ancestor was omitted, include its path components on the compressed edge to the next representative. Label each representative with its comparison against its actual parent and with accumulated descendant indicators. Use the final summary to show differences and coverage across all scanned paths, and indicate when display limits or deduplication omit entries. An unreadable ACL has no representative key. Report its path and coverage failure separately.
- With `--progress`, emit short, append-only updates keyed by branch path. Write the initial comparison promptly and emit further lines when a branch gains a descendant indicator or changes coverage state. Final output uses the same bounded view with or without progress. The TUI can redraw branch rows in place from the structured updates.
- Test progress using a controlled traversal that pauses a deep read. Observe top-level results before releasing it, then observe a branch update while another deep read is still pending. Reconcile the final output with the same scan in summary mode.

## Risks / Trade-offs

- Live filesystem changes can affect the result between reads. Report observed failures as incomplete and describe the result as a live scan.
- A branch with no findings can still contain pending or unreadable paths. Keep coverage state separate from the difference indicators.
- Inheritance-only differences can matter for future descendants. Preserve the indicator even when the retained entries match.
