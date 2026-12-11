package music_test

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
	sdktest "github.com/beamfall/plugin-sdk/sdktest"

	music "github.com/beamfall/plugin-music"
)

// The fixtures under testdata/fanarttv follow the fanart.tv v3 /music/{mbid}
// document shape with fake IDs and file names; tests never reach fanart.tv
// and never hold a real key (CORE-0396).

func fanartScraper(t *testing.T) sdk.ScraperSpec {
	t.Helper()
	for _, s := range music.Bundle().Scrapers {
		if s.ID == music.FanartTVArtistScraperID {
			return s
		}
	}
	t.Fatalf("Bundle().Scrapers has no %q scraper", music.FanartTVArtistScraperID)
	return sdk.ScraperSpec{}
}

func loadFanartFixture(t *testing.T, name string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "fanarttv", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("decode fixture %s: %v", name, err)
	}
	return doc
}

// TestFanartTVArtistScraperTerms pins the fanart.tv terms as bundle data: v3
// API only, an optional project key sent as api_key, an optional personal key
// sent as client_key, attribution linking to fanart.tv, and an enricher that
// identifies no Media.
func TestFanartTVArtistScraperTerms(t *testing.T) {
	s := fanartScraper(t)
	if s.Kind != "http-json" || s.Endpoint != "https://webservice.fanart.tv/v3" || s.LookupTemplate != "/music/{id}" {
		t.Errorf("fanart.tv request = %s %s%s, want http-json https://webservice.fanart.tv/v3/music/{id}", s.Kind, s.Endpoint, s.LookupTemplate)
	}
	if s.SearchTemplate != "" || len(s.LookupByIDTemplate) != 0 || len(s.FieldMap) != 0 || len(s.ArtworkMap) != 0 {
		t.Error("fanart.tv scraper must not identify Media")
	}
	if s.AuthRef != music.FanartTVAPIKeyRef || s.AuthStyle != "query:api_key" || !s.OptionalAuth {
		t.Errorf("project key = %q %q optional=%v, want %q query:api_key optional", s.AuthRef, s.AuthStyle, s.OptionalAuth, music.FanartTVAPIKeyRef)
	}
	if c := s.ClientAuth; c == nil || c.AuthRef != music.FanartTVPersonalKeyRef || c.AuthStyle != "query:client_key" || c.CredentialHelp == nil {
		t.Errorf("ClientAuth = %+v, want %q as query:client_key with credential help", c, music.FanartTVPersonalKeyRef)
	}
	if a := s.Attribution; a == nil || a.URL != "https://fanart.tv" || a.Text["en"] == "" {
		t.Errorf("Attribution = %+v, want fanart.tv credit linking to https://fanart.tv", a)
	}
	e := s.EntityEnrichment
	if e == nil || e.Kind != "artist" || e.KeyField != "musicbrainz-id" || e.ArtworkPrecedence != 1 {
		t.Fatalf("EntityEnrichment = %+v, want artist keyed on musicbrainz-id at precedence 1", e)
	}
	if s.MinRequestIntervalMS <= 0 {
		t.Error("fanart.tv scraper declares no request interval")
	}
}

// fanartLogoAlternatives is the logo slot's path: the HD logo, else the
// standard one.
var fanartLogoAlternatives = []string{"hdmusiclogo.0.url", "musiclogo.0.url"}

// fanartSpecWithLogo returns the declared scraper with the logo slot set to
// one path. sdktest's trace oracle (v0.7.8) does not resolve "||"
// alternatives, though the core scrape engine does, so the logo fallback is
// traced one alternative at a time.
func fanartSpecWithLogo(t *testing.T, logo string) sdk.ScraperSpec {
	t.Helper()
	s := fanartScraper(t)
	enrichment := *s.EntityEnrichment
	enrichment.ArtworkMap = maps.Clone(enrichment.ArtworkMap)
	if logo == "" {
		delete(enrichment.ArtworkMap, "logo")
	} else {
		enrichment.ArtworkMap["logo"] = logo
	}
	s.EntityEnrichment = &enrichment
	return s
}

// TestFanartTVArtistTrace grades the enricher against the recorded-shape
// fixtures: one lookup with both keys in the query, the four artwork slots,
// the standard logo when no HD logo exists, and missing slots omitted.
func TestFanartTVArtistTrace(t *testing.T) {
	const mbid = "00000000-0000-4000-8000-000000000001"
	const sdMBID = "00000000-0000-4000-8000-000000000002"
	assets := "https://assets.fanart.tv/fanart/music/"
	lookup := func(id string) []sdktest.TraceRequest {
		return []sdktest.TraceRequest{{
			Role: "lookup", Method: "GET", URL: "https://webservice.fanart.tv/v3/music/" + id,
			Auth:       sdktest.AuthPlacement{Location: "query", Name: "api_key", InURL: true},
			ClientAuth: sdktest.AuthPlacement{Location: "query", Name: "client_key", InURL: true},
		}}
	}
	if got := strings.Split(fanartScraper(t).EntityEnrichment.ArtworkMap["logo"], "||"); !slices.Equal(got, fanartLogoAlternatives) {
		t.Fatalf("logo path alternatives = %q, want %q", got, fanartLogoAlternatives)
	}
	full := loadFanartFixture(t, "artist.json")
	sd := loadFanartFixture(t, "artist-sd-logo.json")
	sdktest.RunScraperTraceConformance(t, []sdktest.ScraperTraceVector{
		{
			Name:  "artist with every slot",
			Spec:  fanartSpecWithLogo(t, fanartLogoAlternatives[0]),
			Input: sdktest.TraceInput{ID: mbid, LookupDoc: full},
			Want: sdktest.ScraperTrace{
				Requests: lookup(mbid),
				EntityArtwork: map[string]string{
					"poster":   assets + mbid + "/artistthumb/example-thumb.jpg",
					"backdrop": assets + mbid + "/artistbackground/example-background-1.jpg",
					"logo":     assets + mbid + "/hdmusiclogo/example-hdlogo.png",
					"banner":   assets + mbid + "/musicbanner/example-banner.jpg",
				},
			},
		},
		{
			Name:  "no HD logo: first alternative unresolved",
			Spec:  fanartSpecWithLogo(t, fanartLogoAlternatives[0]),
			Input: sdktest.TraceInput{ID: sdMBID, LookupDoc: sd},
			Want: sdktest.ScraperTrace{
				Requests:      lookup(sdMBID),
				EntityArtwork: map[string]string{"poster": assets + sdMBID + "/artistthumb/example-thumb.jpg"},
			},
		},
		{
			Name:  "no HD logo: standard logo fallback",
			Spec:  fanartSpecWithLogo(t, fanartLogoAlternatives[1]),
			Input: sdktest.TraceInput{ID: sdMBID, LookupDoc: sd},
			Want: sdktest.ScraperTrace{
				Requests: lookup(sdMBID),
				EntityArtwork: map[string]string{
					"poster": assets + sdMBID + "/artistthumb/example-thumb.jpg",
					"logo":   assets + sdMBID + "/musiclogo/example-logo.png",
				},
			},
		},
	})
}

// TestFanartTVSetupCredentials: both keys are optional server-scoped secrets
// on the music library type, sharing the scraper's refs, so the key value is
// configuration and never bundle data.
func TestFanartTVSetupCredentials(t *testing.T) {
	fields := map[string]sdk.LibrarySetupField{}
	for _, lt := range music.Bundle().LibraryTypes {
		for _, f := range lt.Setup.Fields {
			fields[f.Name] = f
		}
	}
	for _, ref := range []string{music.FanartTVAPIKeyRef, music.FanartTVPersonalKeyRef} {
		f, ok := fields[ref]
		if !ok {
			t.Errorf("music setup has no %q field", ref)
			continue
		}
		if f.Type != sdk.SetupFieldSecret || !f.Secret || f.Required || f.Default != "" {
			t.Errorf("%q = %+v, want an optional secret with no default", ref, f)
		}
		if c := f.Credential; c == nil || c.Ref != ref || c.EffectiveScope() != sdk.CredentialScopeServer || c.Degraded["en"] == "" {
			t.Errorf("%q credential = %+v, want server scope on ref %q with a degraded note", ref, c, ref)
		}
	}
}
