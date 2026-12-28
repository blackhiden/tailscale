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
			name:   "empty locale",
			locale: map[string]string{},
			want:   false,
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
