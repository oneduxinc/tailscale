// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build darwin

package osrouter

import (
	"net/netip"
	"testing"
)

func TestSplitDefault(t *testing.T) {
	got := splitDefault(netip.MustParsePrefix("0.0.0.0/0"))
	if len(got) != 2 || got[0].String() != "0.0.0.0/1" || got[1].String() != "128.0.0.0/1" {
		t.Fatalf("v4: %v", got)
	}
	got = splitDefault(netip.MustParsePrefix("::/0"))
	if len(got) != 2 || got[0].String() != "::/1" || got[1].String() != "8000::/1" {
		t.Fatalf("v6: %v", got)
	}
}
