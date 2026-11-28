package microvm

import "golang.org/x/sys/unix"

func renameNoReplace(dir int, old, new string) error {
	return unix.RenameatxNp(dir, old, dir, new, unix.RENAME_EXCL)
}
