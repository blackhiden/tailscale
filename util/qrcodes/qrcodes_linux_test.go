// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build linux && !ts_omit_qrcodes

package qrcodes

import "testing"

func TestIsUTF8Locale(t *testing.T) {
	tests := []struct {
		name   string
		locale map[string]string
		want   bool
	}{
		{
			name:   "LC_CTYPE UTF-8",
			locale: map[string]string{"LC_CTYPE": "en_US.UTF-8"},
			want:   true,
		},
		{
			name:   "LANG UTF-8",
			locale: map[string]string{"LANG": "en_US.UTF-8"},
			want:   true,
		},
		{
			name:   "LANG lowercase utf8",
			locale: map[string]string{"LANG": "en_US.utf8"},
			want:   true,
		},
		{
			name:   "C.UTF-8",
			locale: map[string]string{"LC_CTYPE": "C.UTF-8"},
			want:   true,
		},
		{
			name:   "LC_ALL takes precedence over LANG",
			locale: map[string]string{"LC_ALL": "C", "LC_CTYPE": "C", "LANG": "en_US.UTF-8"},
			want:   false,
		},
		{
			name:   "LC_ALL UTF-8 overrides C LANG",
			locale: map[string]string{"LC_ALL": "en_US.UTF-8", "LANG": "C"},
			want:   true,
		},
		{
			name:   "LC_CTYPE preferred over LANG",
			locale: map[string]string{"LC_CTYPE": "C", "LANG": "en_US.UTF-8"},
			want:   false,
		},
		{
			name:   "C locale",
			locale: map[string]string{"LC_CTYPE": "C"},
			want:   false,
		},
		{
			name:   "POSIX locale",
			locale: map[string]string{"LANG": "POSIX"},
			want:   false,
		},
		{
			name:   "empty locale assumes UTF-8",
			locale: map[string]string{},
			want:   true,
		},
		{
			name:   "unset locale assumes UTF-8",
			locale: map[string]string{"LANG": "", "LC_ALL": "", "LC_CTYPE": ""},
			want:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isUTF8Locale(tt.locale); got != tt.want {
				t.Errorf("isUTF8Locale(%v) = %v, want %v", tt.locale, got, tt.want)
			}
		})
	}
}

func TestLocaleUnsetAssumesUTF8(t *testing.T) {
	t.Setenv("LANG", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_CTYPE", "")

	loc, err := locale()
	if err != nil {
		t.Fatalf("locale(): %v", err)
	}
	if !isUTF8Locale(loc) {
		t.Errorf("isUTF8Locale(%v) = false, want true when no locale is configured", loc)
	}
}
