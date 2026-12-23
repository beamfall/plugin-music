package music

import (
	"strings"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
	"github.com/beamfall/plugin-sdk/scrobble"
	"github.com/beamfall/plugin-sdk/sdktest"
)

// TestBundleImporters asserts the Bundle's dispatch keys (plugin ID and
// importer IDs/categories) match the exported constants rather than
// reintroducing raw string literals.
func TestBundleImporters(t *testing.T) {
	b := Bundle()

	if b.ID != PluginID {
		t.Errorf("Bundle().ID = %q, want PluginID %q", b.ID, PluginID)
	}

	if len(b.Importers) != 4 {
		t.Fatalf("len(Bundle().Importers) = %d, want 4", len(b.Importers))
	}

	lastfm := b.Importers[0]
	if lastfm.ID != LastfmImporterID {
		t.Errorf("Importers[0].ID = %q, want LastfmImporterID %q", lastfm.ID, LastfmImporterID)
	}
	if len(lastfm.Categories) != 1 || lastfm.Categories[0] != sdk.CategoryWatchState {
		t.Errorf("Importers[0].Categories = %v, want [%q]", lastfm.Categories, sdk.CategoryWatchState)
	}

	listenbrainz := b.Importers[1]
	if listenbrainz.ID != ListenBrainzImporterID {
		t.Errorf("Importers[1].ID = %q, want ListenBrainzImporterID %q", listenbrainz.ID, ListenBrainzImporterID)
	}
	if len(listenbrainz.Categories) != 1 || listenbrainz.Categories[0] != sdk.CategoryWatchState {
		t.Errorf("Importers[1].Categories = %v, want [%q]", listenbrainz.Categories, sdk.CategoryWatchState)
	}

	navidrome := b.Importers[2]
	if navidrome.ID != NavidromeImporterID {
		t.Errorf("Importers[2].ID = %q, want NavidromeImporterID %q", navidrome.ID, NavidromeImporterID)
	}
	wantCats := []string{sdk.CategoryCollections, sdk.CategoryWatchState}
	if len(navidrome.Categories) != len(wantCats) || navidrome.Categories[0] != wantCats[0] || navidrome.Categories[1] != wantCats[1] {
		t.Errorf("Importers[2].Categories = %v, want %v", navidrome.Categories, wantCats)
	}

	localM3U := b.Importers[3]
	if localM3U.ID != LocalM3UImporterID {
		t.Errorf("Importers[3].ID = %q, want LocalM3UImporterID %q", localM3U.ID, LocalM3UImporterID)
	}
	if len(localM3U.Categories) != 1 || localM3U.Categories[0] != sdk.CategoryCollections {
		t.Errorf("Importers[3].Categories = %v, want [%q]", localM3U.Categories, sdk.CategoryCollections)
	}
}

// TestBundleScrobbleMatch pins the ScrobbleMatch relation slugs core/migrate
// reads to confirm an imported play's artist/album: a
// rename of the `appears-on` or `album-track` relation in EntityKinds without
// updating ScrobbleMatch would silently break scrobble-import matching, since
// core hardcodes no music relation name and trusts these slugs verbatim.
func TestBundleScrobbleMatch(t *testing.T) {
	b := Bundle()

	if b.ScrobbleMatch == nil {
		t.Fatal("Bundle().ScrobbleMatch is nil, want a populated ScrobbleMatchSpec")
	}
	if got := b.ScrobbleMatch.ArtistConfirm; len(got) != 1 || got[0] != "appears-on" {
		t.Errorf("ScrobbleMatch.ArtistConfirm = %v, want [appears-on]", got)
	}
	if got := b.ScrobbleMatch.AlbumTieBreak; len(got) != 1 || got[0] != "album-track" {
		t.Errorf("ScrobbleMatch.AlbumTieBreak = %v, want [album-track]", got)
	}
}

// TestBundleScrobbleTarget pins Music's target declaration to the SDK's
// bounded standalone shape. Core consumes this generic data and supplies no
// implicit Music fallback.
func TestBundleScrobbleTarget(t *testing.T) {
	b := Bundle()
	if b.ScrobbleTarget == nil {
		t.Fatal("Bundle().ScrobbleTarget is nil, want standalone default")
	}
	if got := b.ScrobbleTarget.Default; got != scrobble.TargetStandalone {
		t.Errorf("ScrobbleTarget.Default = %q, want %q", got, scrobble.TargetStandalone)
	}
	if b.ScrobbleTarget.MediaField != "" || len(b.ScrobbleTarget.Mappings) != 0 {
		t.Errorf("ScrobbleTarget = %+v, want default-only standalone declaration", *b.ScrobbleTarget)
	}

	// The SDK owns the closed target vocabulary. A future/unknown value must
	// fail bundle validation instead of becoming an implicit Core fallback.
	b.ScrobbleTarget.Default = scrobble.TargetHint("future")
	if err := sdk.ValidateBundle(b); err == nil {
		t.Fatal("ValidateBundle accepted unknown ScrobbleTarget default")
	}
}

// TestCoverArtArchiveScraperSpec pins the Cover Art Archive scraper's
// ArtworkMap paths (poster/thumb) and asserts the MusicBrainz scraper's
// MinRequestIntervalMS stays at or above 1000ms — MusicBrainz throttles
// anonymous clients to ~1 request/second, so a regression below
// that floor would silently trip their rate limiter.
func TestCoverArtArchiveScraperSpec(t *testing.T) {
	b := Bundle()

	var caa, mb *sdk.ScraperSpec
	for i := range b.Scrapers {
		switch b.Scrapers[i].ID {
		case "cover-art-archive":
			caa = &b.Scrapers[i]
		case "musicbrainz":
			mb = &b.Scrapers[i]
		}
	}
	if caa == nil {
		t.Fatal("cover-art-archive scraper not found in bundle")
	}
	if got := caa.ArtworkMap["poster"]; got != "images[front=true].image" {
		t.Errorf("cover-art-archive ArtworkMap[poster] = %q, want images[front=true].image", got)
	}
	if got := caa.ArtworkMap["thumb"]; got != "images[front=true].thumbnails.500||images[front=true].thumbnails.small||images[front=true].image" {
		t.Errorf("cover-art-archive thumbnail fallback = %q", got)
	}
	if caa.MinRequestIntervalMS < 1000 {
		t.Errorf("cover-art-archive MinRequestIntervalMS = %d, want >= 1000", caa.MinRequestIntervalMS)
	}
	doc := map[string]any{"images": []any{
		map[string]any{"front": false, "image": "https://example.org/back"},
		map[string]any{"front": true, "image": "https://example.org/front", "thumbnails": map[string]any{"small": "https://example.org/thumb"}},
	}}
	// The pinned trace resolves one artwork path at a time. Core tries
	// alternatives left to right (internal/scrape/scrape.go).
	for slot, want := range map[string]string{"poster": "https://example.org/front", "thumb": "https://example.org/thumb"} {
		var got string
		for path := range strings.SplitSeq(caa.ArtworkMap[slot], "||") {
			spec := *caa
			spec.ArtworkMap = map[string]string{slot: path}
			trace := sdktest.CompileScraperTrace(spec, sdktest.TraceInput{ID: "release", LookupDoc: doc})
			if got = trace.Artwork[slot]; got != "" {
				break
			}
		}
		if got != want {
			t.Errorf("front image %s = %q, want %q", slot, got, want)
		}
	}

	if mb == nil {
		t.Fatal("musicbrainz scraper not found in bundle")
	}
	if !strings.Contains(mb.SearchTemplate, "{query.lucene}") {
		t.Errorf("musicbrainz SearchTemplate = %q, want {query.lucene}", mb.SearchTemplate)
	}
	if mb.MinRequestIntervalMS < 1000 {
		t.Errorf("musicbrainz MinRequestIntervalMS = %d, want >= 1000 (etiquette floor)", mb.MinRequestIntervalMS)
	}
	if len(b.LockableMediaFields) == 0 {
		t.Error("LockableMediaFields must not be empty")
	}
}

func TestBundleDeclaresHydrationMarkerAndFingerprint(t *testing.T) {
	types := map[string]string{}
	for _, field := range Bundle().MediaFields {
		types[field.Name] = field.Type
	}
	if got := types[HydratedField]; got != "flag" {
		t.Fatalf("%s declared as %q, want flag", HydratedField, got)
	}
	if got := types[HydratedFingerprintField]; got != "text" {
		t.Fatalf("%s declared as %q, want text", HydratedFingerprintField, got)
	}
}

// CORE-3604: core hydration writes release-type as a standalone Media tag, so
// Bundle().MediaFields must declare it alongside the album entity field.
func TestBundleDeclaresReleaseTypeMediaField(t *testing.T) {
	types := map[string]string{}
	for _, field := range Bundle().MediaFields {
		types[field.Name] = field.Type
	}
	if got := types[ReleaseTypeField]; got != "text" {
		t.Fatalf("%s declared as %q, want text", ReleaseTypeField, got)
	}
}

func TestBundleDeclaresExtendedHydrationFields(t *testing.T) {
	types := map[string]string{}
	for _, field := range Bundle().MediaFields {
		types[field.Name] = field.Type
	}
	want := map[string]string{
		"composer": "text", "compilation": "flag", "artist-sort": "text",
		"album-sort": "text", "album-artist-sort": "text", "lyrics": "text",
		"bpm": "number", "rating": "number", "comment": "text", "content-advisory": "text",
		"musicbrainz-release-group-id": "text",
		"work":                         "text", "movement": "text", "movement-number": "number",
		"conductor": "text", "disc-subtitle": "text",
	}
	for name, fieldType := range want {
		if types[name] != fieldType {
			t.Errorf("field %q type = %q, want %q", name, types[name], fieldType)
		}
	}
}

// wantBundleVersion is the release semver this head carries: the release step
// tags the head `v`+wantBundleVersion, so a bundle Version left behind by a
// tag bump fails here instead of shipping a stale identity.
const wantBundleVersion = "0.1.5"

// TestBundleVersionMatchesReleaseTag pins Bundle().Version to the semver of
// the release tag applied to this head.
func TestBundleVersionMatchesReleaseTag(t *testing.T) {
	if got := Bundle().Version; got != wantBundleVersion {
		t.Fatalf("Bundle().Version = %q, want %q", got, wantBundleVersion)
	}
}

// TestBundleCompatibleWithPinnedSDK pins the declared [SDKFloor, SDKCeiling]
// range against the SDK identity this module pins, so a bundle whose range
// excludes its own pinned SDK fails here rather than at core load time
// (sdk.CompatibleWithSDK).
func TestBundleCompatibleWithPinnedSDK(t *testing.T) {
	b := Bundle()
	if !sdk.CompatibleWithSDK(b, sdk.Version) {
		t.Fatalf("Bundle() compat range [%s, %s] excludes pinned SDK %s", b.SDKFloor, b.SDKCeiling, sdk.Version)
	}
}

// CORE-2321: matching tracks alone does not provide artist/album page results.
func TestArtistsAndAlbumsOptIntoSearch(t *testing.T) {
	found := 0
	for _, kind := range Bundle().EntityKinds {
		if kind.Name == "artist" || kind.Name == "album" {
			found++
			if !kind.FullTextSearchable {
				t.Errorf("%s does not opt into entity search", kind.Name)
			}
		}
	}
	if found != 2 {
		t.Fatalf("found %d searchable browse kinds, want both artist and album", found)
	}
}

// TestBundleLibraryTypes pins the Music plugin's ADR-0248 library type
// declaration and asserts the bundle passes SDK validation.
func TestBundleLibraryTypes(t *testing.T) {
	b := Bundle()
	if err := sdk.ValidateBundle(b); err != nil {
		t.Fatalf("sdk.ValidateBundle(Bundle()) failed: %v", err)
	}
	if len(b.LibraryTypes) != 1 {
		t.Fatalf("len(Bundle().LibraryTypes) = %d, want 1", len(b.LibraryTypes))
	}

	spec, ok := sdk.LibraryTypeByID(b, "music")
	if !ok {
		t.Fatal(`sdk.LibraryTypeByID(Bundle(), "music") not found`)
	}
	if spec.DisplayName["en"] != "Music" || spec.DisplayName["fr"] != "Musique" {
		t.Errorf("DisplayName = %v, want en=Music fr=Musique", spec.DisplayName)
	}
	if spec.Description["en"] != "Albums and artists, with lyrics and radio." ||
		spec.Description["fr"] != "Albums et artistes, avec paroles et radio." {
		t.Errorf("Description = %v", spec.Description)
	}
	if spec.Icon != "note" {
		t.Errorf("Icon = %q, want %q", spec.Icon, "note")
	}
	if spec.Group != sdk.LibraryGroupLocal {
		t.Errorf("Group = %q, want %q", spec.Group, sdk.LibraryGroupLocal)
	}
	if spec.Setup.Kind != sdk.LibrarySetupFolder {
		t.Errorf("Setup.Kind = %q, want %q", spec.Setup.Kind, sdk.LibrarySetupFolder)
	}
	wantFolders := sdk.LibraryFolderRange{Min: 1, Max: 0}
	if spec.Setup.Folders != wantFolders {
		t.Errorf("Setup.Folders = %+v, want %+v", spec.Setup.Folders, wantFolders)
	}
}

// The Last.fm credentials are per-operator server-scoped secret setup fields:
// optional, advanced, secret, never carrying a default.
func TestBundleLastfmCredentialsAreServerScopedSetupFields(t *testing.T) {
	if err := sdk.ValidateBundle(Bundle()); err != nil {
		t.Fatalf("ValidateBundle: %v", err)
	}
	spec, ok := sdk.LibraryTypeByID(Bundle(), "music")
	if !ok {
		t.Fatal("music library type missing")
	}
	for _, name := range []string{"lastfm-api-key", "lastfm-api-secret"} {
		var found bool
		for _, f := range spec.Setup.Fields {
			if f.Name != name {
				continue
			}
			found = true
			if c := f.Credential; c == nil || c.Ref != name || !f.Secret || c.EffectiveScope() != sdk.CredentialScopeServer ||
				c.SignupURL != "https://www.last.fm/api/account/create" || c.Degraded["en"] != "No Last.fm scrobble" {
				t.Errorf("%s: want server-scoped credential with signup and degraded text, got %+v", name, c)
			}
			if f.Type != sdk.SetupFieldSecret || !f.IsSecret() || f.Required || !f.Advanced || f.Default != "" {
				t.Errorf("%s: want optional advanced secret without default, got %+v", name, f)
			}
		}
		if !found {
			t.Errorf("setup field %s missing", name)
		}
	}
	in := sdk.LibrarySetupInput{
		Folders: []string{"/music"},
		Values: []sdk.LibrarySetupValue{
			{Name: "lastfm-api-key", Value: "k"},
			{Name: "lastfm-api-secret", Value: "s"},
		},
	}
	if err := sdk.ValidateLibrarySetupInput(spec.Setup, in); err != nil {
		t.Fatalf("valid input refused: %v", err)
	}
	if got := in.NonSecret(spec.Setup); len(got.Values) != 0 {
		t.Errorf("NonSecret kept %d secret values", len(got.Values))
	}
}

func TestBundleCalendarDeclaration(t *testing.T) {
	b := Bundle()
	if err := sdk.ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle: %v", err)
	}
	if b.Calendar == nil || !b.Calendar.Enabled {
		t.Fatalf("Bundle().Calendar = %+v, want enabled", b.Calendar)
	}
	if b.Calendar.ArtworkSlot != "square" || b.Calendar.CardStyle != "release" || !b.Calendar.GroupByContainer {
		t.Fatalf("unexpected Calendar fields: %+v", b.Calendar)
	}
	if len(b.Calendar.DateFields) != 1 || b.Calendar.DateFields[0] != "release-date" {
		t.Fatalf("DateFields = %v, want [release-date]", b.Calendar.DateFields)
	}
}

func TestBundleReplayGainMediaFields(t *testing.T) {
	types := map[string]string{}
	for _, field := range Bundle().MediaFields {
		types[field.Name] = field.Type
	}
	for _, name := range []string{
		"replaygain-track-gain",
		"replaygain-album-gain",
		"replaygain-track-peak",
		"replaygain-album-peak",
	} {
		if types[name] != "number" {
			t.Errorf("field %q type = %q, want number", name, types[name])
		}
	}
}

func TestBundleLockableMediaFieldsAndSubtitle(t *testing.T) {
	b := Bundle()
	if err := sdk.ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle: %v", err)
	}
	if len(b.LockableMediaFields) == 0 {
		t.Fatal("LockableMediaFields is empty")
	}
	if len(b.MediaSubtitle) != 1 || b.MediaSubtitle[0]["en"] != "{album}" {
		t.Errorf("MediaSubtitle = %+v, want [{en:{album}}]", b.MediaSubtitle)
	}
}

func TestBundleArtistDetailUsesArtistScopedTracks(t *testing.T) {
	b := Bundle()
	var artistDetail *sdk.LayoutSpec
	for i := range b.Layouts {
		if b.Layouts[i].ID == "artist-detail" {
			artistDetail = &b.Layouts[i]
			break
		}
	}
	if artistDetail == nil {
		t.Fatal("artist-detail layout not found")
	}
	var foundTracks bool
	for _, sec := range artistDetail.Sections {
		if sec.Source.Kind == "entity-items" && sec.Source.EntityKind == "album" {
			t.Errorf("section %q lists albums without scoping them to the artist", sec.ID)
		}
		if sec.ID == "artist-tracks" && sec.Source.Kind == "entity-media" {
			foundTracks = true
		}
	}
	if !foundTracks {
		t.Errorf("artist-detail layout missing artist-scoped tracks: %+v", artistDetail.Sections)
	}
}

func TestBundleAppearsOnRelationAttributeMap(t *testing.T) {
	b := Bundle()
	for _, scraper := range b.Scrapers {
		if scraper.ID != "musicbrainz" && scraper.ID != MusicBrainzArtistScraperID {
			continue
		}
		var checked bool
		for _, em := range scraper.EntityMaps {
			if em.Relation == "appears-on" {
				checked = true
				if got := em.RelationAttributeMap["credited-as"]; got != "name" {
					t.Errorf("%s appears-on RelationAttributeMap[credited-as] = %q, want name", scraper.ID, got)
				}
			}
		}
		if !checked {
			t.Errorf("%s missing appears-on EntityMap", scraper.ID)
		}
	}
}

func TestBundleHomeRows(t *testing.T) {
	b := Bundle()
	if err := sdk.ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle: %v", err)
	}
	if len(b.HomeRows) == 0 || len(b.HomeRows) > sdk.MaxHomeRows {
		t.Fatalf("len(HomeRows) = %d, want 1..%d", len(b.HomeRows), sdk.MaxHomeRows)
	}
	var suggested []string
	for _, row := range b.HomeRows {
		if row.Suggested {
			suggested = append(suggested, row.ID)
		}
	}
	if len(suggested) != sdk.MaxSuggestedHomeRows {
		t.Fatalf("suggested HomeRows = %v (len %d), want %d", suggested, len(suggested), sdk.MaxSuggestedHomeRows)
	}
	if suggested[0] != "recently-played" || suggested[1] != "recently-added" {
		t.Errorf("suggested HomeRows = %v, want [recently-played recently-added]", suggested)
	}
}

func TestBundleDeclaresArtistProfileFields(t *testing.T) {
	b := Bundle()
	var artist *sdk.EntityKind
	for i := range b.EntityKinds {
		if b.EntityKinds[i].Name == "artist" {
			artist = &b.EntityKinds[i]
			break
		}
	}
	if artist == nil {
		t.Fatal("artist EntityKind not found")
	}
	types := map[string]string{}
	for _, field := range artist.Fields {
		types[field.Name] = field.Type
	}
	for _, name := range []string{"biography", "country"} {
		if got := types[name]; got != "text" {
			t.Errorf("artist field %q type = %q, want text", name, got)
		}
	}
}
