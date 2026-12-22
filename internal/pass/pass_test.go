package pass

import (
	"crypto/ed25519"
	"errors"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"
)

func key(t testing.TB, seed byte) ed25519.PrivateKey {
	t.Helper()
	s := make([]byte, ed25519.SeedSize)
	for i := range s {
		s[i] = seed
	}
	return ed25519.NewKeyFromSeed(s)
}

var now = time.Date(2026, 12, 20, 13, 0, 0, 0, time.UTC)

func claims() Claims {
	return Claims{
		PassID:     "0193f0aa-0000-7000-8000-000000000001",
		SantriID:   "0193f0aa-0000-7000-8000-000000000002",
		Pesantren:  "pcn",
		ValidFrom:  now.Add(-time.Hour).Unix(),
		ValidUntil: now.Add(5 * time.Hour).Unix(),
	}
}

func TestSignAndVerify(t *testing.T) {
	priv := key(t, 1)
	tok, err := Sign(priv, claims())
	if err != nil {
		t.Fatal(err)
	}
	c, err := Verify([]ed25519.PublicKey{priv.Public().(ed25519.PublicKey)}, tok, now)
	if err != nil || c.PassID != claims().PassID {
		t.Fatalf("%v %+v", err, c)
	}
	// A QR code holds this comfortably at error correction level M.
	if len(tok) > 300 {
		t.Fatalf("token is %d bytes", len(tok))
	}
}

func TestRejections(t *testing.T) {
	priv, other := key(t, 1), key(t, 2)
	pub := []ed25519.PublicKey{priv.Public().(ed25519.PublicKey)}
	tok, _ := Sign(priv, claims())
	foreign, _ := Sign(other, claims())

	tampered := strings.Replace(tok, tok[10:14], "AAAA", 1)
	cases := []struct {
		name  string
		token string
		at    time.Time
		want  error
	}{
		{"not ours", "https://example.org", now, ErrFormat},
		{"unknown key", foreign, now, ErrKey},
		{"payload edited", tampered, now, nil},
		{"too early", tok, now.Add(-2 * time.Hour), ErrNotYet},
		{"too late", tok, now.Add(6 * time.Hour), ErrExpired},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Verify(pub, c.token, c.at)
			if err == nil {
				t.Fatal("accepted")
			}
			if c.want != nil && !errors.Is(err, c.want) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
		})
	}
}

func TestPropertyAnyByteFlipIsRejected(t *testing.T) {
	priv := key(t, 3)
	pub := []ed25519.PublicKey{priv.Public().(ed25519.PublicKey)}
	tok, _ := Sign(priv, claims())
	rapid.Check(t, func(t *rapid.T) {
		i := rapid.IntRange(0, len(tok)-1).Draw(t, "at")
		c := rapid.ByteRange('-', 'z').Draw(t, "to")
		if tok[i] == c {
			return
		}
		bad := tok[:i] + string(c) + tok[i+1:]
		if _, err := Verify(pub, bad, now); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	})
}
