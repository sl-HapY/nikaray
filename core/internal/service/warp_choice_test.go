package service

import (
	"context"
	"errors"
	"net"
	"os"
	"testing"
	"time"

	"github.com/armanlife/arman-vpn-client/core/internal/warp"
)

// WARP chosen as the location is for now: everything goes through WARP
// alone, nothing is saved, and a location of Mozilla's or turning the proxy
// off ends it. A location of Mozilla's also ends the saved WARP alone.
func TestWarpChosenAsTheLocationIsForNow(t *testing.T) {
	d := newTestDaemon(t)
	if err := d.SetLocation(WarpLocation); err == nil || warpChosen.Load() {
		t.Fatal("WARP chosen in a build without its engine")
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	warp.SetBinary(bin)
	t.Cleanup(func() {
		warpChosen.Store(false)
		warp.Default.Stop()
		warp.SetBinary("")
		warpActive.Store(false)
	})
	if err := d.SetLocation("DE"); err != nil {
		t.Fatal(err)
	}

	if err := d.SetLocation("WARP"); err != nil {
		t.Fatal(err)
	}
	n := d.config().Network
	if !warpOnly(n) || !warpStatus(n).Chosen {
		t.Fatal("WARP chosen, but not everything goes through it")
	}
	if n.WarpOnly || d.config().Proxy.Country != "DE" {
		t.Fatalf("WARP chosen was saved: warp_only=%v country=%q", n.WarpOnly, d.config().Proxy.Country)
	}

	if err := d.SetLocation("DE"); err != nil {
		t.Fatal(err)
	}
	if warpOnly(d.config().Network) {
		t.Fatal("the location chosen before is chosen again, but WARP stays")
	}

	if err := d.SetLocation(WarpLocation); err != nil {
		t.Fatal(err)
	}
	d.setOn(false)
	if warpOnly(d.config().Network) {
		t.Fatal("WARP chosen stays after the proxy was turned off")
	}

	cfg := d.config()
	cfg.Network.WarpOnly = true
	if _, err := d.updateSettings(cfg, nil); err != nil {
		t.Fatal(err)
	}
	if err := d.SetLocation("fastest"); err != nil {
		t.Fatal(err)
	}
	if warpOnly(d.config().Network) {
		t.Fatal("a location of Mozilla's chosen, but the saved WARP alone stays")
	}
}

// WARP's delay is the quickest of a few connections opened through it, as a
// location's is; none opened, none.
func TestWarpDelayIsTheQuickestConnection(t *testing.T) {
	waits := []time.Duration{40 * time.Millisecond, 5 * time.Millisecond, 30 * time.Millisecond}
	var targets []string
	dial := func(ctx context.Context, network, address string) (net.Conn, error) {
		targets = append(targets, address)
		time.Sleep(waits[len(targets)-1])
		a, b := net.Pipe()
		b.Close()
		return a, nil
	}
	ms := connectDelay(context.Background(), dial)
	if ms < 5 || ms >= 30 || len(targets) != 3 || targets[0] != warpDelayTarget {
		t.Fatalf("ms=%d targets=%v", ms, targets)
	}
	failing := func(context.Context, string, string) (net.Conn, error) { return nil, errors.New("refused") }
	if ms := connectDelay(context.Background(), failing); ms != 0 {
		t.Fatalf("ms=%d without a connection", ms)
	}
}
