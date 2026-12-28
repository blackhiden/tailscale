// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build !ts_omit_qrcodes

// Package qrcodes provides functions to render or format QR codes.
package qrcodes

import (
	"fmt"
	"io"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

// ANSI SGR sequences that force a black-on-white QR code, so that the code is
// readable regardless of the terminal's colour scheme.
const (
	ansiBlackOnWhite = "\x1b[30;47m"
	ansiReset        = "\x1b[0m"
)

// Fprintln formats s according to [Format] and writes a QR code to w, along
// with a newline. It returns the number of bytes written and any write error
// encountered.
func Fprintln(w io.Writer, format Format, s string) (n int, err error) {
	const inverse = true // Render dark modules as blocks (canonical black-on-white polarity).

	q, err := qrcode.New(s, qrcode.Medium)
	if err != nil {
		return 0, fmt.Errorf("QR code error: %w", err)
	}

	if format == FormatAuto {
		format, err = detectFormat(w, inverse)
		if err != nil {
			return 0, fmt.Errorf("QR code error: %w", err)
		}
	}

	var out string
	switch format {
	case FormatASCII:
		out = q.ToString(inverse)
		out = strings.ReplaceAll(out, "█", "#")
	case FormatLarge:
		out = q.ToString(inverse)
	case FormatSmall:
		out = colorizeHalfBlocks(q.ToSmallString(inverse))
	default:
		return 0, fmt.Errorf("unknown QR code format: %q", format)
	}

	return fmt.Fprintln(w, out)
}

// colorizeHalfBlocks wraps each line of a half-block QR code with ANSI escape
// sequences that force black modules on a white background. Without explicit
// colours the QR code would depend on the terminal's colour scheme and could
// render inverted on dark themes.
func colorizeHalfBlocks(s string) string {
	var buf strings.Builder
	for line := range strings.SplitSeq(s, "\n") {
		if line == "" {
			continue
		}
		buf.WriteString(ansiBlackOnWhite)
		buf.WriteString(line)
		buf.WriteString(ansiReset)
		buf.WriteByte('\n')
	}
	return buf.String()
}

// EncodePNG renders a QR code for s as a PNG, with a width and height of size
// pixels.
func EncodePNG(s string, size int) ([]byte, error) {
	q, err := qrcode.New(s, qrcode.Medium)
	if err != nil {
		return nil, err
	}
	return q.PNG(size)
}
