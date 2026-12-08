// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build onedux

package tsconst

// OneDux Soar build: see macos.go for what each identifier means.
const (
	MacOSGlobalDNSKey     = "State:/Network/Service/4BA78ABE-22F6-4391-960B-6F64736F6172/DNS"
	MacResolverFileHeader = "# Added by onedux-soar\n"
	MacSearchResolverFile = "search.onedux-soar"

	// Selecting a location in OneDux Soar means using an exit node. On macOS
	// `route add -inet 0.0.0.0/0 -iface utunN` collides with the existing
	// default route; two /1 halves are more specific than it and leave it in
	// place, so the physical default interface (which net/netns binds
	// tailscaled's own sockets to) does not change.
	MacSplitDefaultRoutes = true
)
