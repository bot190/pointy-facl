# Spec Delta

## ADDED Requirements

### Requirement: Summarize parent-to-child differences in one directory tree

The CLI SHALL accept `pointy-facl scan ROOT` for one existing FreeBSD directory. It SHALL compare each reachable regular file or directory below ROOT with its immediate parent, without changing either object. It SHALL skip symlinks and special files. The final report SHALL summarize differences in a bounded tree view and independently indicate owner, group, and ACL differences.

#### Scenario: A difference occurs below a matching directory

- **WHEN** a top-level directory matches the root and a nested file differs from its immediate parent
- **THEN** the branch indicators reflect the descendant difference and preserve the top-level match when the branch is shown

#### Scenario: Separate owner and group changes

- **WHEN** a child has different numeric ownership and the same stored ACL as its parent
- **THEN** the report indicates the differing ownership fields and shows no ACL difference for the pair

### Requirement: Distinguish inheritance-only and other ACL differences

The scan SHALL classify an ACL difference as inheritance-only if the ordered ACLs match after omitting inherit-only entries and ignoring file-inherit, directory-inherit, no-propagate-inherit, and inherited flags on the retained entries. Other differences SHALL be reported separately. Classification SHALL preserve order and duplicate entries.

#### Scenario: A file omits its parent's inheritance instructions

- **WHEN** the ACLs differ only by inheritance flags or by the presence of inherit-only entries
- **THEN** scan reports an inheritance-only ACL difference

#### Scenario: An entry changes applicability or permission

- **WHEN** a change to an inherit-only flag makes an entry apply to the current object, or a retained entry changes permissions, principal, type, or order
- **AND** the retained ordered ACL sequences differ after ignoring inheritance flags
- **THEN** scan reports an ACL difference beyond inheritance

### Requirement: Bound the final tree view by depth and distinct ACLs

The final report SHALL show ROOT at depth zero. The `--depth N` option SHALL set the maximum displayed depth and default to 2. The `--max-entries-per-depth M` option SHALL cap displayed representatives across the entire tree at each non-root depth and default to 4. Each displayed representative at a given depth SHALL have a distinct exact ordered ACL. Depth SHALL be nonnegative and the entry cap SHALL be positive.

#### Scenario: Deduplicate ACLs across sibling branches

- **WHEN** two entries at the same depth have the same ordered ACL, including flags, but are in different branches or have different owners
- **THEN** the report shows at most one representative of that ACL at that depth
- **AND** aggregate indicators retain any observed ownership differences

#### Scenario: Show inheritance-only ACL variants

- **WHEN** entries at the same depth have ACLs whose only differences are inheritance flags
- **THEN** they remain distinct candidates for display
- **AND** the report preserves the distinction between inheritance-only and other differences in each entry's comparison with its immediate parent

#### Scenario: Bound the visualization while scanning the whole tree

- **WHEN** entries fall below the display depth or there are more distinct ACLs at a depth than the entry cap
- **THEN** the report shows a deterministic selection within both limits and indicates that paths were omitted from the view
- **AND** remaining comparisons contribute to overall results and to descendant indicators of displayed ancestors
- **AND** the report distinguishes display omissions from incomplete scan coverage

#### Scenario: Display only the root

- **WHEN** the operator selects `--depth 0`
- **THEN** the report shows ROOT and the aggregate results without any descendant representatives

### Requirement: Publish top-level results and update branches during a scan

With `--progress`, scan SHALL publish each top-level comparison as it becomes available and prioritize those comparisons before descending deeper. It SHALL publish updates when newly scanned descendants change a branch's indicators or completeness. The report SHALL distinguish pending, complete, and incomplete branches and include a final summary.

#### Scenario: A nested file changes a branch indicator before completion

- **WHEN** the top-level directory matches its parent and the scanner later finds a differing descendant
- **THEN** progress first shows the top-level match with descendants still pending
- **AND** progress updates the same branch with the descendant difference without waiting for the rest of the tree
- **AND** the final tree view and overall summary agree with the accumulated results

### Requirement: Report incomplete scans

The CLI SHALL identify paths where inspection or traversal fails and continue with reachable work when possible. A comparison requiring unreadable data SHALL be reported as unknown. The affected branches and final report SHALL indicate incomplete coverage, and the CLI SHALL exit nonzero if required work fails.

#### Scenario: Inspecting one nested path fails

- **WHEN** a path cannot be inspected and a sibling remains reachable
- **THEN** the scan reports the failure, continues to the sibling, and marks the affected branch incomplete
- **AND** the incomplete branch is not reported as having no differences

### Requirement: Disambiguate the scan subcommand from a path

The CLI SHALL route bare `pointy-facl scan` to the scan subcommand and accept `pointy-facl -- scan` and `pointy-facl ./scan` for inspection.

#### Scenario: Inspect a path named scan

- **WHEN** the operator invokes `pointy-facl -- scan` or `pointy-facl ./scan`
- **THEN** the CLI inspects the path named `scan` in the current directory
