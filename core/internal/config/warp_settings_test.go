package config

import "testing"

// The WARP engine's settings made by hand: a host name, an IP version, an
// IP and port, a way's name, a search mode, an MTU, and a TLS fingerprint; empty is automatic.
func TestValidateWarpSettings(t *testing.T) {
	good := []Network{
		{},
		{WarpSNI: "chatgpt.com", WarpIP: "v6", WarpEndpoint: "162.159.198.1:443", WarpWay: "fragment"},
		{WarpIP: "both", WarpEndpoint: "[2606:4700:103::1]:443", WarpWay: "sni"},
		{WarpScan: "ironclad", WarpMTU: 1280},
		{WarpScan: "turbo", WarpMTU: 576},
		{WarpMTU: 1500},
		{WarpFingerprint: "chrome"},
		{WarpFingerprint: "firefox"},
		{WarpTransport: "h3", WarpNoize: "gfw"},
	}
	for _, n := range good {
		if err := validateWarp(n); err != nil {
			t.Errorf("%+v: %v", n, err)
		}
	}
	bad := []Network{
		{WarpSNI: "chatgpt"},
		{WarpSNI: "https://chatgpt.com"},
		{WarpSNI: "-a.com"},
		{WarpIP: "ipv4"},
		{WarpEndpoint: "162.159.198.1"},
		{WarpEndpoint: "engage.cloudflareclient.com:443"},
		{WarpWay: "tor"},
		{WarpScan: "stealth"},
		{WarpMTU: 575},
		{WarpMTU: 1501},
		{WarpMTU: -1},
		{WarpFingerprint: "safari"},
		{WarpTransport: "h2"},
		{WarpNoize: "loud"},
	}
	for _, n := range bad {
		if err := validateWarp(n); err == nil {
			t.Errorf("%+v was accepted", n)
		}
	}
}
