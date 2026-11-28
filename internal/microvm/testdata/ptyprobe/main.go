package main

import (
	"fmt"
	"io"
	"os"

	"github.com/creack/pty"
)

func main() {
	if err := probe(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func probe() error {
	master, slave, err := pty.Open()
	if err != nil {
		return err
	}
	defer master.Close()
	defer slave.Close()
	if _, err := io.WriteString(slave, "pty-ok"); err != nil {
		return err
	}
	var got [6]byte
	if _, err := io.ReadFull(master, got[:]); err != nil {
		return err
	}
	if string(got[:]) != "pty-ok" {
		return fmt.Errorf("unexpected terminal data %q", got[:])
	}
	fmt.Println("nested PTY passed")
	return nil
}
