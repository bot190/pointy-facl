# Design

## Context

The apply command decodes the complete JSON document and calls the shared ACL backend once for a path. The FreeBSD implementation opens the target, builds an ordered native ACL through cgo, and sets it through the descriptor. The existing FreeBSD Go integration suite provides isolated UFS fixtures and uses numeric `getfacl` to check the stored ACL.

## Goals / Non-Goals

**Goals.** Reuse the single-object replacement path's native translation, keep tree traversal in the shared backend, and measure the throughput of the resulting command on FreeBSD.

**Non-goals.** Parallel writes, skipping already-matching ACLs, simulated filesystem inheritance, ACL merging, and transactional rollback are outside this change.

## Decisions

### Prepare one directory ACL and one file ACL

Add a tree replacement operation to the existing `acl.Backend` contract. The CLI chooses that operation when `--recursive` is set and uses the existing input decoder. Keep native handle ownership and cleanup inside the FreeBSD backend. Give the cgo-disabled backend the same operation with its existing replacement-unavailable diagnostic.

Reuse the native ACL construction logic from single-object replacement. Prepare the directory ACL from the supplied entries and derive the file ACL with one ordered pass over those entries. Filter each entry independently so an inherit-only entry cannot remove an effective entry for the same principal and type. The resulting rules follow the intended file conversion in FreeBSD `setfacl -R`. [FreeBSD setfacl source](https://github.com/freebsd/freebsd-src/blob/releng/15.1/bin/setfacl/setfacl.c#L115-L156)

Build both native ACLs before the first write and free them on every exit path. Reuse the appropriate handle serially for each successful target open. Rebuilding the ACL for each path would repeat the allocation and per-entry cgo translation. The FreeBSD setter modifies the handle's iteration state, so a future parallel design would need separate handles or synchronization. [FreeBSD ACL setter](https://github.com/freebsd/freebsd-src/blob/releng/15.1/lib/libc/posix1e/acl_set.c#L98-L117)

### Traverse and apply using descriptors

Start from an opened directory root and use descriptor-relative operations that refuse to follow symbolic links for tree entries. Verify the type of the opened object before applying the ACL. Apply each directory after processing its children, since a directory ACL can affect access to its descendants. The walk must tolerate entries that disappear or become inaccessible and must keep processing reachable siblings after individual errors. Preserve the paths in diagnostics even though writes use descriptors.

Report successful writes and failures on partial completion. Check cancellation during traversal and before writes so interruption can stop new work. Retain a quiet success path and treat unsupported entries, such as symbolic links, as skips.

### Measure end-to-end throughput

Add a FreeBSD Go benchmark using the existing isolated UFS fixture, with filesystem setup and tree creation outside the timed region. Report elapsed time and objects per second for representative tree shapes and ACL sizes. Identify the filesystem and whether the timed workload starts from a different ACL or reapplies the same one. Treat the VM results as a repeatable baseline. Preparation is part of the design from the beginning, so the benchmark measures the recursive command without adding a rebuild-per-path variant.

## Risks / Trade-offs

- A traversal or write error can leave a partially updated tree. Report the affected path and counts to make partial completion visible.
- File conversion only removes inherit-only entries and clears propagation flags. Verify that retained permissions, entry order, and other flags match the input.
- Large directories and filesystem latency can dominate runtime. Use the throughput results to guide later decisions about traversal costs, bounded concurrency, or skipping equal ACLs.

## Benchmark results

FreeBSD 15.1 amd64 with Go 1.27.4 ran in a two-vCPU QEMU guest under software emulation. Each workload used a swap-backed UFS filesystem with NFSv4 ACLs enabled. The flat tree contained 256 files directly under the root. The nested tree contained 256 files in 16 leaf directories under four branches.

The benchmark compares stock FreeBSD `/bin/setfacl -R -P -b -n -M - ROOT` with `pointy-facl apply --recursive --from - ROOT`. The stock command strips the extended ACL entries and merges ACL text, while Pointy FACL decodes JSON and replaces the entire ACL using two native ACLs prepared once per invocation. [FreeBSD setfacl(1)](https://man.freebsd.org/cgi/man.cgi?apropos=0&manpath=FreeBSD+15.1-RELEASE&query=setfacl&sektion=1)

Both commands reapply the same ACL to the same tree using piped input. The fixtures use uniform mode bits so the stock command synthesizes the same base entries throughout the tree. The benchmark verifies identical, ordered ACLs on the root and a representative file before and after each timed sample. Timing includes process startup and input parsing for both binaries. It excludes binary compilation, filesystem and tree creation, seeding, and ACL verification.

```sh
POINTY_FACL_FREEBSD_INTEGRATION=1 CGO_ENABLED=1 go test -run '^$' \
  -bench '^BenchmarkFreeBSDACLApplyRecursive$' -benchtime=500ms -count=3 ./cmd/pointy-facl
```

| Tree | ACL entries | Objects per invocation | setfacl median ms | Pointy FACL median ms | setfacl median objects/s | Pointy FACL median objects/s |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Flat | 4 | 257 | 420.2 | 436.8 | 611.6 | 588.4 |
| Flat | 32 | 257 | 580.0 | 451.3 | 443.1 | 569.5 |
| Nested | 4 | 277 | 406.9 | 447.7 | 680.8 | 618.7 |
| Nested | 32 | 277 | 613.1 | 458.3 | 451.8 | 604.4 |

Pointy FACL took 4–10% longer on the 4-entry workloads and 22–25% less time on the 32-entry workloads. These medians describe steady-state reapplication on emulated UFS. Profiling process startup, descriptor-relative traversal, and per-object ACL writes on the target filesystem could identify where to improve the smaller workloads.
