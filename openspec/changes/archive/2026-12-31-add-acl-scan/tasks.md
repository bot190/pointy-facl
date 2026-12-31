# Tasks

Reuse the comparison landed by `add-acl-diff`.

## 1. Comparison and traversal

- [x] 1.1 Reuse exact comparison and classify inheritance-only differences without reordering or deduplicating entries. Verify both classes with cases for each inheritance flag, inherit-only entry changes, permissions, principal, type, and entry order.
- [x] 1.2 Implement the read-only FreeBSD traversal and parent comparison. Verify that immediate children are inspected first, symlinks and special files are skipped, and a readable subtree can still be scanned after a comparison failure. Include a native fixture for filesystem behavior.
- [x] 1.3 Emit structured node and ancestor updates with independent difference indicators and coverage state. Verify with a gated test that top-level results arrive before descent and a descendant update arrives before scan completion.

## 2. CLI and documentation

- [x] 2.1 Register `scan ROOT` with `--depth` and `--max-entries-per-depth`. Verify defaults, overrides, invalid values, root-only display, exit behavior, and path disambiguation through CLI tests.
- [x] 2.2 Render a bounded tree of representative ACLs with overall difference and coverage indicators. Verify deterministic selection, deduplication across branches at the same depth, distinct inheritance-only variants, compressed paths for omitted ancestors, and propagation from deeper paths through CLI tests.
- [x] 2.3 Add `--progress` with promptly written branch updates followed by the bounded final report. Verify output is observable during the scan and that the final view agrees with summary mode.
- [x] 2.4 Document both modes, the display bounds, the inheritance-only comparison, and incomplete coverage. Check examples against help and CLI fixtures.

## 3. Integration verification

- [x] 3.1 Run `task check` and the native FreeBSD integration suite, including a scan spanning multiple top-level branches.
