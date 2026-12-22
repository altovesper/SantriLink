// Package keys keeps the pass signing key outside the repository, in the
// user's home folder, and creates it on first use.
package keys

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Path is where the key lives unless SANTRILINK_PASS_KEY points elsewhere.
func Path() (string, error) {
	if p := os.Getenv("SANTRILINK_PASS_KEY"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".santrilink", "pass.key"), nil
}

// Load reads the private key, creating a new one if none exists yet.
func Load() (ed25519.PrivateKey, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return nil, err
		}
		enc := base64.StdEncoding.EncodeToString(priv.Seed())
		return priv, os.WriteFile(p, []byte(enc+"\n"), 0o600)
	}
	if err != nil {
		return nil, err
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("berkas kunci surat izin rusak: " + p)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}
