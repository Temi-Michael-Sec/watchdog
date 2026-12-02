package scanner

import (
	"fmt"
	"net"
	"net/http"
	"syscall"
	"time"
)

// The address guard.
//
// Anyone can hand this scanner a hostname, and the scanner will connect to it
// and report what came back. That is a server-side request forgery engine
// unless something stops it pointing inward: "localhost" reaches our own API,
// a private address reaches whatever else is on the network, and
// 169.254.169.254 is the cloud metadata endpoint that hands out credentials.
//
// The check runs in the dialer's Control hook rather than by resolving the
// name first, which matters: Control sees the address the kernel is actually
// about to connect to. A name that resolves to a public address on the first
// lookup and a private one on the second — DNS rebinding — is caught here and
// would not be caught by a pre-flight lookup.

// blockedRanges covers addresses that are routable in principle but should
// never be a scan target from a service that accepts arbitrary input.
var blockedRanges = []net.IPNet{
	// Carrier-grade NAT. Not the public internet, and reachable from some hosts.
	{IP: net.IPv4(100, 64, 0, 0), Mask: net.CIDRMask(10, 32)},
	// IETF protocol assignments, which includes 192.0.0.192 and friends.
	{IP: net.IPv4(192, 0, 0, 0), Mask: net.CIDRMask(24, 32)},
	// Documentation ranges — never legitimate targets.
	{IP: net.IPv4(192, 0, 2, 0), Mask: net.CIDRMask(24, 32)},
	{IP: net.IPv4(198, 51, 100, 0), Mask: net.CIDRMask(24, 32)},
	{IP: net.IPv4(203, 0, 113, 0), Mask: net.CIDRMask(24, 32)},
	// Benchmarking.
	{IP: net.IPv4(198, 18, 0, 0), Mask: net.CIDRMask(15, 32)},
}

// PubliclyRoutable reports why an address must not be scanned, or nil if it
// may be. Exported so the failure can be explained to the person who typed the
// name rather than surfacing as a bare dial error.
func PubliclyRoutable(ip net.IP) error {
	switch {
	case ip == nil:
		return fmt.Errorf("not an IP address")
	case ip.IsLoopback():
		return fmt.Errorf("%s is a loopback address", ip)
	case ip.IsPrivate():
		return fmt.Errorf("%s is a private address", ip)
	case ip.IsLinkLocalUnicast(), ip.IsLinkLocalMulticast():
		// 169.254.169.254 lives here: the cloud metadata service.
		return fmt.Errorf("%s is a link-local address", ip)
	case ip.IsUnspecified():
		return fmt.Errorf("%s is unspecified", ip)
	case ip.IsMulticast(), ip.IsInterfaceLocalMulticast():
		return fmt.Errorf("%s is a multicast address", ip)
	}

	for _, blocked := range blockedRanges {
		if blocked.Contains(ip) {
			return fmt.Errorf("%s is in a reserved range", ip)
		}
	}
	return nil
}

// publicOnlyControl is a net.Dialer Control hook that refuses non-public
// destinations at connect time.
func publicOnlyControl(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("refusing to dial %q: %w", address, err)
	}
	if err := PubliclyRoutable(net.ParseIP(host)); err != nil {
		return fmt.Errorf("refusing to scan a non-public address: %w", err)
	}
	return nil
}

// newDialer returns a dialer that refuses to reach anything but the public
// internet, unless the caller explicitly opts out — which only tests do, so
// they can point at a loopback fixture.
func newDialer(allowPrivate bool) *net.Dialer {
	d := &net.Dialer{}
	if !allowPrivate {
		d.Control = publicOnlyControl
	}
	return d
}

// guardedTransport is the HTTP transport every outbound request to a scan
// target uses. Redirects are followed by the client through this same
// transport, so a target that redirects to http://localhost is stopped at the
// second hop as well as the first.
func guardedTransport() *http.Transport {
	return &http.Transport{
		DialContext:           newDialer(false).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		DisableKeepAlives:     true,
	}
}
