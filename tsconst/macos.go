// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

//go:build !onedux

package tsconst

// Identifiers that tailscaled-on-macOS (the open-source daemon, not the
// App Store / standalone apps) writes into shared system locations. The
// onedux build overrides them in macos_onedux.go so that two daemons on one
// Mac do not overwrite or delete each other's DNS configuration.
const (
	// MacOSGlobalDNSKey is the synthetic SystemConfiguration dynamic-store key
	// holding tailscaled's default resolver (see net/dns/manager_darwin.go).
	MacOSGlobalDNSKey = "State:/Network/Service/FF457792-79C0-4A25-8392-D875BBEACCA6/DNS"

	// MacResolverFileHeader starts every /etc/resolver file tailscaled writes;
	// files are only ever removed if they start with it.
	MacResolverFileHeader = "# Added by tailscaled\n"

	// MacSearchResolverFile is the fake /etc/resolver domain file that carries
	// the search domains.
	MacSearchResolverFile = "search.tailscale"

	// MacSplitDefaultRoutes reports whether exit-node routes (0.0.0.0/0, ::/0)
	// are installed as two halves (/1 + /1) instead of a literal default route.
	MacSplitDefaultRoutes = false
)
