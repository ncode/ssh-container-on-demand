//go:build unix

package cmd

import "syscall"

const configNonblock = syscall.O_NONBLOCK
