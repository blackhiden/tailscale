// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build !ts_omit_qrcodes

package qrcodes

import (
	"bytes"
	"strings"
	"testing"

	qrcode "github.com/skip2/go-qrcode"
)

const testQRContent = "https://login.tailscale.com/a/0123456789"

func TestFprintlnFormatSmall(t *testing.T) {
	var buf bytes.Buffer
	if _, err := Fprintln(&buf, FormatSmall, testQRContent); err != nil {
		t.Fatalf("Fprintln: %v", err)
	}
	out := buf.String()

	// Every non-empty line must be wrapped in ANSI escapes that force black
	// modules on a white background.
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) < 2 {
		t.Fatalf("got %d lines, want a multi-line QR code", len(lines))
	}
	for i, line := range lines {
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, ansiBlackOnWhite) {
			t.Errorf("line %d does not start with ANSI color: %q", i, line)
		}
		if !strings.HasSuffix(line, ansiReset) {
			t.Errorf("line %d does not end with ANSI reset: %q", i, line)
		}
	}

	// Stripping the ANSI escapes must leave exactly the half-block rendering
	// produced by go-qrcode.
	stripped := strings.NewReplacer(ansiBlackOnWhite, "", ansiReset, "").Replace(out)
	q, err := qrcode.New(testQRContent, qrcode.Medium)
	if err != nil {
		t.Fatalf("qrcode.New: %v", err)
	}
	want := q.ToSmallString(true) + "\n" // Fprintln appends a newline.
	if stripped != want {
		t.Errorf("half-block output differs from go-qrcode ToSmallString\n got: %q\nwant: %q", stripped, want)
	}

	// The quiet zone must be blank (light), confirming non-inverted polarity.
	firstLine, _, _ := strings.Cut(stripped, "\n")
	if strings.TrimSpace(firstLine) != "" {
		t.Errorf("first line should be blank quiet zone, got %q", firstLine)
	}

	// Only full/half block characters and spaces may appear in the glyphs.
	for _, r := range stripped {
		switch r {
		case '█', '▀', '▄', ' ', '\n':
		default:
			t.Errorf("unexpected rune %q in half-block output", r)
		}
	}
}

func TestFprintlnFormatLarge(t *testing.T) {
	var buf bytes.Buffer
	if _, err := Fprintln(&buf, FormatLarge, testQRContent); err != nil {
		t.Fatalf("Fprintln: %v", err)
	}
	out := buf.String()

	if strings.ContainsAny(out, "\x1b") {
		t.Error("large format must not contain ANSI escape sequences")
	}
	if !strings.Contains(out, "██") {
		t.Error("large format must use doubled full-block characters")
	}

	q, err := qrcode.New(testQRContent, qrcode.Medium)
	if err != nil {
		t.Fatalf("qrcode.New: %v", err)
	}
	want := q.ToString(true) + "\n" // Fprintln appends a newline.
	if out != want {
		t.Errorf("large output differs from go-qrcode ToString\n got: %q\nwant: %q", out, want)
	}

	// The quiet zone must be blank (light), confirming non-inverted polarity.
	firstLine, _, _ := strings.Cut(out, "\n")
	if strings.TrimSpace(firstLine) != "" {
		t.Errorf("first line should be blank quiet zone, got %q", firstLine)
	}

	for _, r := range out {
		switch r {
		case '█', ' ', '\n':
		default:
			t.Errorf("unexpected rune %q in large output", r)
		}
	}
}

func TestFprintlnFormatASCII(t *testing.T) {
	var buf bytes.Buffer
	if _, err := Fprintln(&buf, FormatASCII, testQRContent); err != nil {
		t.Fatalf("Fprintln: %v", err)
	}
	out := buf.String()

	if strings.ContainsAny(out, "\x1b") {
		t.Error("ascii format must not contain ANSI escape sequences")
	}
	if !strings.Contains(out, "##") {
		t.Error("ascii format must use doubled # characters")
	}

	// The quiet zone must be blank (light), confirming non-inverted polarity.
	firstLine, _, _ := strings.Cut(out, "\n")
	if strings.TrimSpace(firstLine) != "" {
		t.Errorf("first line should be blank quiet zone, got %q", firstLine)
	}

	q, err := qrcode.New(testQRContent, qrcode.Medium)
	if err != nil {
		t.Fatalf("qrcode.New: %v", err)
	}
	want := strings.ReplaceAll(q.ToString(true), "█", "#") + "\n" // Fprintln appends a newline.
	if out != want {
		t.Errorf("ascii output differs from full-block rendering\n got: %q\nwant: %q", out, want)
	}

	for _, r := range out {
		switch r {
		case '#', ' ', '\n':
		default:
			t.Errorf("unexpected rune %q in ascii output", r)
		}
	}
}

func TestFprintlnUnknownFormat(t *testing.T) {
	var buf bytes.Buffer
	if _, err := Fprintln(&buf, Format("bogus"), testQRContent); err == nil {
		t.Fatal("Fprintln with unknown format succeeded, want error")
	}
	if buf.Len() != 0 {
		t.Errorf("Fprintln wrote %d bytes for unknown format, want 0", buf.Len())
	}
}

func TestEncodePNG(t *testing.T) {
	png, err := EncodePNG(testQRContent, 128)
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}
	if !bytes.HasPrefix(png, []byte("\x89PNG\r\n\x1a\n")) {
		t.Error("EncodePNG did not return a PNG image")
	}
}
