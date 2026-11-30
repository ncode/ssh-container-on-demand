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
package microvm

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"golang.org/x/sys/unix"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

// PrepareOCI resolves an OCI image and caches its flattened root filesystem.
func PrepareOCI(ctx context.Context, reference string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	img, err := resolveOCIImage(ctx, reference)
	if err != nil {
		return "", err
	}
	digest, err := img.Digest()
	if err != nil {
		return "", fmt.Errorf("read OCI image digest: %w", err)
	}
	cache, err := cachePath()
	if err != nil {
		return "", err
	}
	return prepareCachedRootFS(ctx, cache, img, digest)
}

func resolveOCIImage(ctx context.Context, reference string) (v1.Image, error) {
	ref, err := name.ParseReference(reference)
	if err != nil {
		return nil, fmt.Errorf("microvm.image: %w", err)
	}
	img, err := remote.Image(ref, remote.WithContext(ctx), remote.WithAuthFromKeychain(authn.DefaultKeychain), remote.WithPlatform(v1.Platform{OS: "linux", Architecture: runtime.GOARCH}))
	if err != nil {
		return nil, fmt.Errorf("resolve OCI image: %w", err)
	}
	imageConfig, err := img.ConfigFile()
	if err != nil {
		return nil, fmt.Errorf("read OCI image config: %w", err)
	}
	if imageConfig.OS != "linux" || imageConfig.Architecture != runtime.GOARCH {
		return nil, fmt.Errorf("microvm.image must target linux/%s, got %s/%s", runtime.GOARCH, imageConfig.OS, imageConfig.Architecture)
	}
	return img, nil
}

func prepareCachedRootFS(ctx context.Context, cache string, img v1.Image, digest v1.Hash) (result string, err error) {
	name := "rootfs-v3-" + digest.Algorithm + "-" + digest.Hex + ".tar"
	disk := filepath.Join(cache, name)
	hit, err := cachedArchive(disk)
	if err != nil {
		return "", err
	}
	dir, err := os.Open(cache)
	if err != nil {
		if hit && errors.Is(err, os.ErrPermission) {
			return disk, nil
		}
		return "", err
	}
	defer dir.Close()
	stage, err := registerExport(ctx, dir, name, hit)
	if err != nil {
		return "", err
	}
	if stage == nil {
		log.Printf("using cached OCI image %s", digest)
		return disk, nil
	}
	defer func() {
		if releaseErr := stage.release(ctx); releaseErr != nil {
			result = ""
			err = errors.Join(err, releaseErr)
		}
	}()
	log.Printf("preparing OCI image %s", digest)
	if err := stage.write(ctx, img); err != nil {
		return "", fmt.Errorf("export OCI root filesystem: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := stage.publish(ctx, (*os.File).Sync); err != nil {
		return "", err
	}
	return disk, nil
}

func cachedArchive(path string) (bool, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > maxRootFSBytes || info.Size()%512 != 0 {
		return false, fmt.Errorf("invalid cached root filesystem %s", path)
	}
	return true, nil
}

func cachePath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "ssh-container-on-demand")
	return dir, os.MkdirAll(dir, 0700)
}

// OpenKernel pins the validated kernel for the lifetime of this service generation.
func OpenKernel(path string) (*os.File, error) {
	format := "an uncompressed ARM64 Linux Image"
	x86 := runtime.GOOS == "linux" && runtime.GOARCH == "amd64"
	if x86 {
		format = "an x86-64 Linux ELF kernel built with PVH support"
	}
	if path == "" {
		return nil, fmt.Errorf("set microvm.kernel.path to %s", format)
	}
	file, err := os.OpenFile(path, os.O_RDONLY|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("microvm.kernel.path: %w", err)
	}
	if err := validateKernel(file, x86); err != nil {
		file.Close()
		return nil, fmt.Errorf("microvm.kernel.path must be %s: %w", format, err)
	}
	return file, nil
}

func validateKernel(file *os.File, x86 bool) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("expected a regular file")
	}
	if x86 {
		return validatePVH(file, info.Size())
	}
	var header [64]byte
	if _, err := file.ReadAt(header[:], 0); err != nil {
		return err
	}
	if string(header[56:60]) != "ARM\x64" {
		return errors.New("invalid ARM64 Image magic")
	}
	if info.Size() == int64(len(header)) {
		return errors.New("missing ARM64 Image payload")
	}
	return nil
}
