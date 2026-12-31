package acl

import "slices"

// Differences indicates which parts of two inspections differ.
type Differences struct {
	Owner bool
	Group bool
	ACL   bool
}

// Compare checks numeric ownership and the exact ordered ACL of two objects.
func Compare(left, right Inspection) Differences {
	return Differences{
		Owner: left.UID != right.UID,
		Group: left.GID != right.GID,
		ACL:   !slices.Equal(left.Entries, right.Entries),
	}
}

// EntryEdit describes an entry that is present on one side of an ordered
// comparison. Positions are one-based, with zero for the absent side.
type EntryEdit struct {
	Entry         Entry
	LeftPosition  int
	RightPosition int
}

// CompareEntries aligns the longest common subsequence of two ACLs and returns
// the unaligned entries. When either side could be skipped, the left wins ties.
func CompareEntries(left, right []Entry) []EntryEdit {
	if slices.Equal(left, right) {
		return nil
	}

	// common[i][j] is the length of the longest common subsequence of
	// left[i:] and right[j:].
	common := make([][]int, len(left)+1)
	for i := len(left); i >= 0; i-- {
		common[i] = make([]int, len(right)+1)
		if i == len(left) {
			continue
		}
		for j := len(right) - 1; j >= 0; j-- {
			if left[i] == right[j] {
				common[i][j] = 1 + common[i+1][j+1]
			} else {
				common[i][j] = max(common[i+1][j], common[i][j+1])
			}
		}
	}

	var edits []EntryEdit
	for i, j := 0, 0; i < len(left) || j < len(right); {
		switch {
		case i < len(left) && j < len(right) && left[i] == right[j]:
			i++
			j++
		case j == len(right) || (i < len(left) && common[i+1][j] >= common[i][j+1]):
			edits = append(edits, EntryEdit{Entry: left[i], LeftPosition: i + 1})
			i++
		default:
			edits = append(edits, EntryEdit{Entry: right[j], RightPosition: j + 1})
			j++
		}
	}
	return edits
}
