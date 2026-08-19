// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package textutil

import (
	"testing"
	"unicode/utf8"
)

func TestValidUTF8(t *testing.T) {
	valid := "package main // cafe"
	if got := ValidUTF8(valid); got != valid {
		t.Fatalf("valid text changed: %q", got)
	}

	invalid := "name = \"caf\xe9\"\nnext = true"
	got := ValidUTF8(invalid)
	if !utf8.ValidString(got) {
		t.Fatalf("result is not valid UTF-8: %q", got)
	}
	if got != "name = \"caf\uFFFD\"\nnext = true" {
		t.Fatalf("unexpected replacement: %q", got)
	}
}
