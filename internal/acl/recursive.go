package acl

func fileEntries(entries []Entry) []Entry {
	files := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		if entry.Flags&InheritOnly != 0 {
			continue
		}
		entry.Flags &^= FileInherit | DirectoryInherit | NoPropagateInherit
		files = append(files, entry)
	}
	return files
}
