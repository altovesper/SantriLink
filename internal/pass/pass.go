// Package pass signs and verifies the QR token on a leave pass.
//
// A token is "SL1.<payload>.<signature>", both parts base64url without
// padding. The payload is compact JSON; the signature is Ed25519 over the
// bytes "SL1." + payload part. The gate PWA checks the same bytes with
// WebCrypto and the pesantren's public key, so a scan can be judged with no
// signal. The private key lives only on the server, outside the repo.
package pass

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

const prefix = "SL1."

// Claims are what the gate needs to decide without a network.
type Claims struct {
	PassID     string `json:"p"`
	SantriID   string `json:"s"`
	Pesantren  string `json:"o"`
	ValidFrom  int64  `json:"f"`
	ValidUntil int64  `json:"u"`
	KeyID      string `json:"k"`
}

// Errors from Verify, worded for the gate screen.
var (
	ErrFormat    = errors.New("kode ini bukan surat izin SantriLink")
	ErrSignature = errors.New("tanda tangan surat izin tidak cocok")
	ErrKey       = errors.New("surat izin dari kunci yang tidak dikenal")
	ErrNotYet    = errors.New("surat izin belum berlaku")
	ErrExpired   = errors.New("masa berlaku surat izin sudah habis")
)

// Strict, so two spellings of one signature cannot both pass.
var b64 = base64.RawURLEncoding.Strict()

// KeyID is a short fingerprint of a public key, so a rotated key can be told
// apart from the current one.
func KeyID(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:4])
}

// Sign returns the token for c, setting c.KeyID from the key.
func Sign(priv ed25519.PrivateKey, c Claims) (string, error) {
	c.KeyID = KeyID(priv.Public().(ed25519.PublicKey))
	body, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	signed := prefix + b64.EncodeToString(body)
	sig := ed25519.Sign(priv, []byte(signed))
	return signed + "." + b64.EncodeToString(sig), nil
}

// Parse reads the claims without checking anything. Use Verify to trust them.
func Parse(token string) (Claims, string, []byte, error) {
	var c Claims
	if !strings.HasPrefix(token, prefix) {
		return c, "", nil, ErrFormat
	}
	dot := strings.LastIndexByte(token, '.')
	if dot <= len(prefix) {
		return c, "", nil, ErrFormat
	}
	signed, sigPart := token[:dot], token[dot+1:]
	body, err := b64.DecodeString(signed[len(prefix):])
	if err != nil {
		return c, "", nil, ErrFormat
	}
	sig, err := b64.DecodeString(sigPart)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return c, "", nil, ErrFormat
	}
	if err := json.Unmarshal(body, &c); err != nil || c.PassID == "" {
		return c, "", nil, ErrFormat
	}
	return c, signed, sig, nil
}

// Verify checks the signature against the known keys and the validity window
// at now. Revocation is checked by the caller against its synced list.
func Verify(keys []ed25519.PublicKey, token string, now time.Time) (Claims, error) {
	c, signed, sig, err := Parse(token)
	if err != nil {
		return c, err
	}
	var key ed25519.PublicKey
	for _, k := range keys {
		if KeyID(k) == c.KeyID {
			key = k
		}
	}
	if key == nil {
		return c, ErrKey
	}
	if !ed25519.Verify(key, []byte(signed), sig) {
		return c, ErrSignature
	}
	switch t := now.Unix(); {
	case t < c.ValidFrom:
		return c, ErrNotYet
	case t > c.ValidUntil:
		return c, ErrExpired
	}
	return c, nil
}
