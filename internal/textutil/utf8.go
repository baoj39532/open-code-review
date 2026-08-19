// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

// Package textutil contains helpers for safely transporting source text.
package textutil

import (
	"strings"
	"unicode/utf8"
)

// ValidUTF8 replaces invalid byte sequences so source text has one stable
// representation in prompts, persisted JSON, and comment line resolution.
func ValidUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return strings.ToValidUTF8(s, "\uFFFD")
}
