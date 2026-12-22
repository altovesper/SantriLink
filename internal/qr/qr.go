// Package qr draws a QR code as a small inline SVG, so a pass prints crisp
// at any size and needs no image file.
package qr

import (
	"fmt"
	"strings"

	qrcode "github.com/yeqown/go-qrcode/v2"
)

type capture struct{ bits [][]bool }

func (c *capture) Write(m qrcode.Matrix) error { c.bits = m.Bitmap(); return nil }
func (c *capture) Close() error                { return nil }

// SVG returns the code for text with a four-module quiet zone. Modules are
// merged into horizontal runs to keep the markup short.
func SVG(text, label string) (string, error) {
	code, err := qrcode.NewWith(text, qrcode.WithErrorCorrectionLevel(qrcode.ErrorCorrectionMedium))
	if err != nil {
		return "", err
	}
	var c capture
	if err := code.Save(&c); err != nil {
		return "", err
	}
	n := len(c.bits)
	const quiet = 4
	size := n + 2*quiet
	var path strings.Builder
	for y := range c.bits {
		for x := 0; x < len(c.bits[y]); {
			if !c.bits[y][x] {
				x++
				continue
			}
			start := x
			for x < len(c.bits[y]) && c.bits[y][x] {
				x++
			}
			fmt.Fprintf(&path, "M%d %dh%dv1h-%dz", start+quiet, y+quiet, x-start, x-start)
		}
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" role="img" aria-label="%s" shape-rendering="crispEdges"><rect width="%d" height="%d" fill="#fff"/><path fill="#1E2418" d="%s"/></svg>`,
		size, size, label, size, size, path.String()), nil
}
