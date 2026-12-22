package qr

import (
	"strings"
	"testing"
)

func TestSVG(t *testing.T) {
	svg, err := SVG("SL1.payload.signature", "Surat izin")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, `aria-label="Surat izin"`) || strings.Count(svg, "M") < 50 {
		t.Fatalf("unexpected svg: %.120s", svg)
	}
}
