package acl

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ScanUpdate describes a node at the time it is inspected or its subtree
// changes. The root has relative path ".". Err is set only on failure events.
type ScanUpdate struct {
	Path         string
	RelativePath string
	Depth        int
	Inspection   *Inspection
	Comparison   ScanDifferences
	Descendants  ScanDifferences
	Pending      bool
	Incomplete   bool
	Err          error
}

type scanNode struct {
	ScanUpdate
	parent *scanNode
}

type treeScanner struct {
	ctx       context.Context
	openEntry func(*os.File, string, string) (*os.File, os.FileInfo, error)
	inspect   func(*os.File, os.FileInfo) (Inspection, error)
	emit      func(ScanUpdate)
}

func (s treeScanner) scan(path string, openRoot func(string) (*os.File, error)) {
	root := &scanNode{ScanUpdate: ScanUpdate{Path: path, RelativePath: "."}}
	if s.ctx.Err() != nil {
		s.fail(root, s.ctx.Err())
		return
	}
	file, err := openRoot(path)
	if err != nil {
		s.fail(root, &os.PathError{Op: "open scan root directory", Path: path, Err: err})
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		s.fail(root, err)
		return
	}
	root.Pending = true
	s.read(root, file, info)
	s.walk(root, file)
}

func (s treeScanner) read(node *scanNode, file *os.File, info os.FileInfo) {
	inspection, err := s.inspect(file, info)
	if err != nil {
		s.fail(node, &os.PathError{Op: "inspect", Path: node.Path, Err: err})
		return
	}
	node.Inspection = &inspection
	if node.parent != nil {
		if node.parent.Inspection == nil {
			node.Comparison.Unknown = true
			node.Incomplete = true
		} else {
			node.Comparison = compareForScan(*node.parent.Inspection, inspection)
		}
	}
	s.publish(node, nil)
}

func (s treeScanner) fail(node *scanNode, err error) {
	node.Incomplete = true
	if node.Inspection == nil && node.parent != nil {
		node.Comparison.Unknown = true
	}
	s.publish(node, err)
}

func (s treeScanner) publish(node *scanNode, err error) {
	update := node.ScanUpdate
	update.Err = err
	s.emit(update)
	differences := node.Comparison
	differences.merge(node.Descendants)
	for parent := node.parent; parent != nil; parent = parent.parent {
		before, incomplete := parent.Descendants, parent.Incomplete
		parent.Descendants.merge(differences)
		parent.Incomplete = parent.Incomplete || node.Incomplete
		if before == parent.Descendants && incomplete == parent.Incomplete {
			break
		}
		s.emit(parent.ScanUpdate)
	}
}

func (d *ScanDifferences) merge(other ScanDifferences) {
	d.Owner = d.Owner || other.Owner
	d.Group = d.Group || other.Group
	d.InheritanceOnly = d.InheritanceOnly || other.InheritanceOnly
	d.OtherACL = d.OtherACL || other.OtherACL
	d.Unknown = d.Unknown || other.Unknown
}

func (s treeScanner) walk(node *scanNode, directory *os.File) {
	defer func() {
		node.Pending = false
		s.publish(node, nil)
	}()

	names, err := directory.Readdirnames(-1)
	if err != nil {
		s.fail(node, err)
	}
	slices.Sort(names)
	type pendingDirectory struct {
		name string
		node *scanNode
		info os.FileInfo
	}
	var pending []pendingDirectory
	for _, name := range names {
		if err := s.ctx.Err(); err != nil {
			s.fail(node, err)
			break
		}
		child := &scanNode{parent: node, ScanUpdate: ScanUpdate{
			Path:         strings.TrimRight(node.Path, "/") + "/" + name,
			RelativePath: filepath.Join(node.RelativePath, name),
			Depth:        node.Depth + 1,
		}}
		file, info, err := s.openEntry(directory, name, child.Path)
		if err != nil {
			s.fail(child, err)
			continue
		}
		if file == nil {
			continue
		}
		child.Pending = info.IsDir()
		s.read(child, file, info)
		file.Close()
		if child.Pending {
			pending = append(pending, pendingDirectory{name, child, info})
		}
	}
	for _, entry := range pending {
		s.descend(directory, entry.name, entry.node, entry.info)
	}
}

func (s treeScanner) descend(parent *os.File, name string, node *scanNode, previous os.FileInfo) {
	err := s.ctx.Err()
	if err == nil {
		var file *os.File
		var info os.FileInfo
		file, info, err = s.openEntry(parent, name, node.Path)
		if file != nil {
			defer file.Close()
		}
		if err == nil {
			if info != nil && info.IsDir() && os.SameFile(previous, info) {
				s.walk(node, file)
				return
			}
			err = errors.New("directory changed before descent")
		}
	}
	node.Pending = false
	s.fail(node, &os.PathError{Op: "descend into directory", Path: node.Path, Err: err})
}
