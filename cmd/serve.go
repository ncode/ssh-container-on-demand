//go:build linux || (darwin && cgo)

/*
Copyright © 2020 Juliano Martinez <juliano@martinez.io>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package cmd

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/ncode/ssh-container-on-demand/internal/guestconfig"
	"github.com/ncode/ssh-container-on-demand/internal/microvm"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func init() {
	var listen string
	var maxConnections int
	var bootTimeout time.Duration
	serve := &cobra.Command{
		Use:   "serve",
		Short: "Start a Linux microVM per SSH connection",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := microvm.ValidateAdmission(maxConnections, bootTimeout); err != nil {
				return err
			}
			ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer cancel()
			kernel, err := microvm.OpenKernel(viper.GetString("microvm.kernel.path"))
			if err != nil {
				return err
			}
			defer kernel.Close()
			if err := microvm.CheckBackend(); err != nil {
				return err
			}
			cpus, err := resourceValue("microvm.cpus", 1)
			if err != nil {
				return err
			}
			memory, err := resourceValue("microvm.memory_mib", 512)
			if err != nil {
				return err
			}
			disk, err := resourceValue("microvm.disk_size_mib", 1024)
			if err != nil {
				return err
			}
			resources := microvm.Resources{CPUs: cpus, MemoryMiB: memory, DiskSizeMiB: disk}
			username := "shell"
			if viper.IsSet("microvm.username") {
				var ok bool
				username, ok = viper.Get("microvm.username").(string)
				if !ok {
					return errors.New("microvm.username must be a string")
				}
			}
			uid, err := resourceValue("microvm.uid", 1000)
			if err != nil {
				return err
			}
			account := guestconfig.Account{Username: username, UID: uid}
			if err := account.Validate(); err != nil {
				return err
			}
			image := viper.GetString("microvm.image")
			if image == "" {
				return fmt.Errorf("set microvm.image to a linux/%s OCI image", runtime.GOARCH)
			}
			rootfs, err := microvm.PrepareOCI(ctx, image)
			if err != nil {
				return err
			}
			archive, err := os.OpenFile(rootfs, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
			if err != nil {
				return fmt.Errorf("open cached root filesystem: %w", err)
			}
			defer archive.Close()
			initrd, err := microvm.PrepareInitramfs(ctx, viper.GetString("microvm.ssh_public_key"), account)
			if err != nil {
				return err
			}
			defer initrd.Close()
			server, err := microvm.NewServer(ctx, archive, kernel, initrd, resources, maxConnections, bootTimeout)
			if err != nil {
				return err
			}
			return listenAndServe(ctx, listen, server)
		},
	}
	serve.Flags().StringVar(&listen, "listen", "127.0.0.1:2222", "TCP address to listen on")
	serve.Flags().IntVar(&maxConnections, "max-connections", 2, "maximum number of concurrent microVMs")
	serve.Flags().DurationVar(&bootTimeout, "boot-timeout", 30*time.Second, "time to wait for guest SSH")
	rootCmd.AddCommand(serve)
	worker := &cobra.Command{
		Use:               microvm.WorkerCommand + " CPUS MEMORY_MIB DISK_SIZE_MIB ROOT_INODES",
		Hidden:            true,
		Args:              cobra.ExactArgs(4),
		PersistentPreRunE: func(_ *cobra.Command, _ []string) error { return nil }, // The parent owns configuration.
		RunE: func(_ *cobra.Command, args []string) error {
			cpus, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("worker CPU count: %w", err)
			}
			memory, err := strconv.ParseUint(args[1], 10, 64)
			if err != nil {
				return fmt.Errorf("worker memory: %w", err)
			}
			disk, err := strconv.ParseUint(args[2], 10, 64)
			if err != nil {
				return fmt.Errorf("worker disk size: %w", err)
			}
			inodes, err := strconv.ParseUint(args[3], 10, 32)
			if err != nil {
				return fmt.Errorf("worker root inodes: %w", err)
			}
			return microvm.RunWorker(microvm.Resources{CPUs: cpus, MemoryMiB: memory, DiskSizeMiB: disk, RootInodes: uint32(inodes)})
		},
	}
	rootCmd.AddCommand(worker)
}

func listenAndServe(ctx context.Context, address string, server *microvm.Server) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var config net.ListenConfig
	listener, err := config.Listen(ctx, "tcp", address)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		listener.Close()
		return err
	}
	log.Printf("listening for SSH connections on %s", listener.Addr())
	return server.Serve(ctx, listener)
}

func resourceValue(key string, fallback uint64) (uint64, error) {
	if !viper.IsSet(key) {
		return fallback, nil
	}
	value, err := strconv.ParseUint(viper.GetString(key), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a non-negative integer: %w", key, err)
	}
	return value, nil
}
