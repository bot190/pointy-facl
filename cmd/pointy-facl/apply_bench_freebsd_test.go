//go:build cgo

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkFreeBSDACLApplyRecursive(b *testing.B) {
	if os.Getenv("POINTY_FACL_FREEBSD_INTEGRATION") != "1" {
		b.Skip("set POINTY_FACL_FREEBSD_INTEGRATION=1 to create a temporary UFS filesystem")
	}
	binary := filepath.Join(b.TempDir(), "pointy-facl")
	freeBSDCommand(b, "go", "build", "-o", binary, ".")

	for _, shape := range []string{"flat", "nested"} {
		for _, count := range []int{4, 32} {
			b.Run(fmt.Sprintf("%s/%d_entries", shape, count), func(b *testing.B) {
				root, sampleFile, objects := makeFreeBSDApplyBenchmarkTree(b, shape)
				// Use uniform mode bits so setfacl's synthesized ACL entries
				// are identical throughout the tree.
				freeBSDCommand(b, "chmod", "-R", "750", root)
				freeBSDCommand(b, "/bin/setfacl", "-b", root)
				var aclText strings.Builder
				aclText.WriteString(freeBSDCommand(b, "getfacl", "-nq", root))
				for i := 0; i < count-3; i++ {
					fmt.Fprintf(&aclText, "user:%d:r:fd:allow\n", 424242+i)
				}
				stockArgs := []string{"-R", "-P", "-b", "-n", "-M", "-", root}
				runFreeBSDApplyBenchmarkCommand(b, "/bin/setfacl", []byte(aclText.String()), stockArgs)
				wantDirectory := freeBSDCommand(b, "getfacl", "-nq", root)
				wantFile := freeBSDCommand(b, "getfacl", "-nq", sampleFile)
				for _, output := range []string{wantDirectory, wantFile} {
					if got := len(strings.Split(normalizeFreeBSDGetfacl(output), "\n")); got != count {
						b.Fatalf("stock setfacl produced %d entries, want %d:\n%s", got, count, output)
					}
				}
				document := []byte(freeBSDCommand(b, binary, "--format=json", root))

				for _, tool := range []struct {
					name, executable string
					input            []byte
					args             []string
				}{
					{"setfacl", "/bin/setfacl", []byte(aclText.String()), stockArgs},
					{"pointy-facl", binary, document, []string{"apply", "--recursive", "--from", "-", root}},
				} {
					b.Run(tool.name, func(b *testing.B) {
						apply := func() {
							runFreeBSDApplyBenchmarkCommand(b, tool.executable, tool.input, tool.args)
						}
						checkACLs := func() {
							for _, target := range []struct{ path, want string }{
								{root, wantDirectory},
								{sampleFile, wantFile},
							} {
								if got := freeBSDCommand(b, "getfacl", "-nq", target.path); got != target.want {
									b.Fatalf("%s ACL on %s:\n%s\nwant:\n%s", tool.name, target.path, got, target.want)
								}
							}
						}
						apply()
						checkACLs()
						for b.Loop() {
							apply()
						}
						checkACLs()
						b.ReportMetric(float64(objects), "objects/op")
						b.ReportMetric(float64(objects)*float64(b.N)/b.Elapsed().Seconds(), "objects/s")
					})
				}
			})
		}
	}
}

func runFreeBSDApplyBenchmarkCommand(b *testing.B, executable string, input []byte, args []string) {
	b.Helper()
	command := exec.Command(executable, args...)
	command.Stdin = bytes.NewReader(input)
	if output, err := command.CombinedOutput(); err != nil {
		b.Fatalf("%s %q: %v\n%s", executable, args, err, output)
	}
}

func makeFreeBSDApplyBenchmarkTree(b *testing.B, shape string) (root, sampleFile string, objects int) {
	b.Helper()
	root = freeBSDWritableFixture(b)
	if shape == "flat" {
		for i := range 256 {
			writeFreeBSDTestFile(b, filepath.Join(root, fmt.Sprintf("file-%03d", i)), nil)
		}
		return root, filepath.Join(root, "file-000"), 257
	}

	// Four branches, each with four leaf directories containing 16 files.
	for i := range 4 {
		for j := range 4 {
			leaf := filepath.Join(root, fmt.Sprintf("branch-%d", i), fmt.Sprintf("leaf-%d", j))
			if err := os.MkdirAll(leaf, 0750); err != nil {
				b.Fatal(err)
			}
			for k := range 16 {
				writeFreeBSDTestFile(b, filepath.Join(leaf, fmt.Sprintf("file-%02d", k)), nil)
			}
		}
	}
	return root, filepath.Join(root, "branch-0", "leaf-0", "file-00"), 277
}
