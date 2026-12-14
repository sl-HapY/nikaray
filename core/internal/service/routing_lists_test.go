package service

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/armanlife/arman-vpn-client/core/internal/config"
	"github.com/armanlife/arman-vpn-client/core/internal/routing"
	"github.com/armanlife/arman-vpn-client/core/internal/securefile"
)

// writeTestGeoSite writes a geosite.dat holding only the given tags (the
// v2ray layout: GeoSiteList -> GeoSite{country_code, domain{type, value}}).
func writeTestGeoSite(t *testing.T, dir string, tags map[string][]string) {
	t.Helper()
	field := func(b []byte, num int, data []byte) []byte {
		b = binaryUvarint(b, uint64(num)<<3|2)
		b = binaryUvarint(b, uint64(len(data)))
		return append(b, data...)
	}
	var list []byte
	for tag, domains := range tags {
		entry := field(nil, 1, []byte(tag))
		for _, name := range domains {
			// Domain{type: 2 (domain), value}
			domain := binaryUvarint(binaryUvarint(nil, 1<<3), 2)
			domain = field(domain, 2, []byte(name))
			entry = field(entry, 2, domain)
		}
		list = field(list, 1, entry)
	}
	if err := securefile.EnsurePrivateDir(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, routing.GeoSiteFile), list, 0o600); err != nil {
		t.Fatal(err)
	}
}

// takeRefetch reports whether applyRouting asked for a download, and
// consumes the ask and the wake as the update loop does.
func takeRefetch(d *Daemon) bool {
	d.routing.mu.Lock()
	asked := d.routing.refetch
	d.routing.refetch = false
	d.routing.mu.Unlock()
	select {
	case <-d.routing.wake:
	default:
	}
	return asked
}

// Lists that are present and current but miss a tag a rule needs may be
// the wrong lists, whatever put them there: neither the staleness check nor
// the source check notices, because a missing source record is taken to
// mean the files came from the default source. So one download is asked
// for, and only one: after it the lists still miss the tag (the source has
// none, as Loyalsoldier's has no geosite:ir), and asking again after each
// download was an endless loop that cost a user 20 GB in two days
// (2026-12-03). Meanwhile the rule is left out, not the whole routing.
func TestRoutingAsksForAFreshListOnceWhenATagIsMissing(t *testing.T) {
	d := newTestDaemon(t)
	dir := d.paths.RoutingDir

	// The other source's domain list: it has category-ir, not ir.
	writeTestGeoSite(t, dir, map[string][]string{"category-ir": {"example.ir"}})
	writeTestGeoIP(t, d, map[string][]string{"ir": {"2.144.0.0/14"}})

	// Both files are fresh and the configured URLs are the defaults, with no
	// source record, so neither existing check asks for a download.
	if routing.Due(dir, time.Hour, nil) {
		t.Fatal("the fixture's lists should look current")
	}
	if routing.SourceChanged(dir, routing.DefaultGeoSiteURL, routing.DefaultGeoIPURL) {
		t.Fatal("the fixture should look like it came from the default source")
	}

	cfg := config.Routing{
		Enabled:    true,
		Region:     "ir",
		Direct:     []string{"geosite:ir", "geoip:ir"},
		GeoSiteURL: routing.DefaultGeoSiteURL,
		GeoIPURL:   routing.DefaultGeoIPURL,
	}
	d.applyRouting(cfg)
	if !takeRefetch(d) {
		t.Fatal("lists of unknown origin that miss a tag must ask for one download")
	}
	// The rule is left out, the others work, and the view says which.
	if r := d.currentRouter(); r == nil || r.Decide(context.Background(), "2.144.0.1", nil) != routing.Direct {
		t.Fatal("routing stopped for one missing tag")
	}
	if view := d.routingView(); !view.Active || !slices.Equal(view.MissingTags, []string{"geosite:ir"}) {
		t.Fatalf("view %+v", view)
	}

	// The download brought the same lists (as updateRoutingLists applies
	// them again): no more asks, however often it is applied.
	for range 3 {
		d.applyRouting(cfg)
		if takeRefetch(d) {
			t.Fatal("the same missing tag asked for another download: a loop")
		}
	}

	// Lists the record says came from the source set give the same tags
	// again: no download at all.
	d2 := newTestDaemon(t)
	writeTestGeoSite(t, d2.paths.RoutingDir, map[string][]string{"category-ir": {"example.ir"}})
	writeTestGeoIP(t, d2, map[string][]string{"ir": {"2.144.0.0/14"}})
	record := routing.DefaultGeoSiteURL + "\n" + routing.DefaultGeoIPURL + "\n"
	if err := os.WriteFile(filepath.Join(d2.paths.RoutingDir, "lists-source.txt"), []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}
	d2.applyRouting(cfg)
	if takeRefetch(d2) {
		t.Fatal("lists from the source set asked for a download that brings them again")
	}

	// With the right list everything builds, nothing is missing, and a
	// later problem may ask once again.
	writeTestGeoSite(t, dir, map[string][]string{"ir": {"example.ir"}})
	d.applyRouting(cfg)
	if takeRefetch(d) || len(d.routingView().MissingTags) != 0 {
		t.Fatal("a working list asked for a download, or still misses a tag")
	}
	writeTestGeoSite(t, dir, map[string][]string{"category-ir": {"example.ir"}})
	d.applyRouting(cfg)
	if !takeRefetch(d) {
		t.Fatal("a new problem did not ask for its one download")
	}
}

// Lists that cannot be read at all leave routing unbuilt, and ask for one
// download, not one after each.
func TestUnreadableListsAskOnce(t *testing.T) {
	d := newTestDaemon(t)
	dir := d.paths.RoutingDir
	writeTestGeoIP(t, d, map[string][]string{"ir": {"2.144.0.0/14"}})
	if err := os.WriteFile(filepath.Join(dir, routing.GeoSiteFile), []byte{0x0a, 0xff}, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Routing{Enabled: true, Direct: []string{"geosite:ir"}, GeoSiteURL: routing.DefaultGeoSiteURL, GeoIPURL: routing.DefaultGeoIPURL}
	d.applyRouting(cfg)
	if d.currentRouter() != nil || d.routingView().Error == "" {
		t.Fatal("an unreadable list built a router")
	}
	if !takeRefetch(d) {
		t.Fatal("an unreadable list did not ask for a download")
	}
	d.applyRouting(cfg)
	if takeRefetch(d) {
		t.Fatal("the same unreadable list asked again: a loop")
	}
}
