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
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	homedir "github.com/mitchellh/go-homedir"
	"github.com/spf13/viper"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:               "ssh-container-on-demand",
	Short:             "Start an isolated SSH environment on demand",
	SilenceErrors:     true,
	PersistentPreRunE: func(_ *cobra.Command, _ []string) error { return initConfig() },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.ssh-container-on-demand.yaml)")
}

// initConfig reads in config file and ENV variables if set.
func initConfig() error {
	selection := cfgFile
	if selection == "" {
		home, err := homedir.Dir()
		if err != nil {
			return fmt.Errorf("locate home configuration: %w", err)
		}

		selection, err = defaultConfigPath(home)
		if err != nil {
			return err
		}
	}

	viper.SetConfigFile(selection)
	viper.AutomaticEnv() // read in environment variables that match

	if err := readRegularConfig(selection); err != nil {
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			return fmt.Errorf("configuration: %w", err)
		}
		return fmt.Errorf("configuration %q: %w", selection, err)
	}
	return nil
}

func readRegularConfig(path string) error {
	ext := strings.TrimPrefix(filepath.Ext(path), ".")
	if !slices.Contains(viper.SupportedExts, ext) {
		return viper.UnsupportedConfigError(ext)
	}
	f, err := os.OpenFile(path, os.O_RDONLY|configNonblock, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("expected a regular file")
	}
	// Viper's reader API discards read errors. Check the read before decoding.
	data, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	return viper.ReadConfig(bytes.NewReader(data))
}

// defaultConfigPath preserves Viper's format order and returns the first discovery error.
func defaultConfigPath(home string) (string, error) {
	base := filepath.Join(home, ".ssh-container-on-demand")
	for _, ext := range viper.SupportedExts {
		path := base + "." + ext
		info, err := os.Stat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("discover configuration: %w", err)
		}
		if !info.IsDir() {
			return path, nil
		}
	}
	return "", fmt.Errorf("default configuration %q not found", base)
}
