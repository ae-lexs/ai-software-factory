package mutationreport

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Version is the one gremlins release this command runs
// (https://github.com/go-gremlins/gremlins/releases/tag/v0.10.1; the tool and
// this way of pinning it are Alexis's decision, factory#83, 2026-12-23).
// Upgrading is its own pull request: the version, both sums from the release's
// checksums.txt after `gh attestation verify`, and the recorded output in
// testdata, since parse.go reads that release's formats.
const Version = "0.10.1"

const maxArchive = 64 << 20 // bytes; the release's is about 5 MB

// source is where the archives come from, and the SHA-256 each must have.
type source struct {
	base string
	sums map[string]string // by GOARCH
}

var releases = source{
	base: "https://github.com/go-gremlins/gremlins/releases/download/v" + Version + "/",
	sums: map[string]string{
		"amd64": "17072e014690bc9afd4bb249d1a3eca7ed1d8ea80fa85a81fc5e2b3b00f39b7c",
		"arm64": "a2d4b59f3f6f1c4be3a8770c2b91f818408e57de33fdf75b5e6965332c7e0a0f",
	},
}

// fetch puts the linux binary for arch into dir. The archive is kept in cache,
// and its sum is checked on every use, before anything is read from it.
func fetch(ctx context.Context, src source, arch, cache, dir string) (string, error) {
	want, ok := src.sums[arch]
	if !ok {
		return "", fmt.Errorf("no gremlins binary is pinned for %s", arch)
	}
	name := fmt.Sprintf("gremlins_%s_linux_%s.tar.gz", Version, arch)
	kept := filepath.Join(cache, name)
	b, err := os.ReadFile(kept) //nolint:gosec // G304: this command's own cache; its sum is checked
	if err != nil || sum(b) != want {
		if b, err = download(ctx, src.base+name); err != nil {
			return "", err
		}
		if got := sum(b); got != want {
			return "", fmt.Errorf("%s has SHA-256 %s, not the pinned %s; not used", src.base+name, got, want)
		}
		if err := keep(kept, b); err != nil {
			return "", err
		}
	}
	return unpack(b, dir)
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func download(ctx context.Context, url string) (_ []byte, err error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, resp.Body.Close()) }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxArchive))
}

// keep writes the checked archive whole, or not at all.
func keep(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".gremlins-*")
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err = errors.Join(err, f.Close()); err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(f.Name()))
	}
	return nil
}

// unpack writes the archive's one file named gremlins into dir.
func unpack(archive []byte, dir string) (string, error) {
	zr, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return "", err
	}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err != nil {
			return "", fmt.Errorf("no file gremlins in the archive: %w", err)
		}
		if h.Name != "gremlins" || h.Typeflag != tar.TypeReg {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(tr, maxArchive))
		if err != nil {
			return "", err
		}
		path := filepath.Join(dir, "gremlins")
		return path, os.WriteFile(path, b, 0o700) //nolint:gosec // G306: a program, for the container to run
	}
}
