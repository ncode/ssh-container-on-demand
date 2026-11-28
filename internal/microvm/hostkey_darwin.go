package microvm

import "golang.org/x/sys/unix"

func publishKeyName(old, new string) error { return unix.RenamexNp(old, new, unix.RENAME_EXCL) }
