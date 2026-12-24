package music_test

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
	sdktest "github.com/beamfall/plugin-sdk/sdktest"

	music "github.com/beamfall/plugin-music"
)

// The fixtures under testdata/musicbrainz are real MusicBrainz responses,
// recorded once by hand (generic User-Agent, over a second apart) and trimmed
// to a few elements. No test here touches the network.
const (
	radioheadMBID   = "a74b1b7f-71a5-4011-9441-d0b5e4122711"
	variousMBID     = "89ad4ac3-39f7-470e-963a-56509c546377"
	bends2CDRelease = "c54bc3ca-118b-461f-9c26-9eb6a206fc1b"
	mtvFreshRelease = "8800df06-78c3-433c-98d4-a32f94187a72"
	justRecording   = "e234705a-d068-43d5-a122-cef8f056588e"
)

func musicBrainzArtistScraper(t *testing.T) sdk.ScraperSpec {
	t.Helper()
	for _, s := range music.Bundle().Scrapers {
		if s.ID == music.MusicBrainzArtistScraperID {
			return s
		}
	}
	t.Fatalf("bundle has no %q scraper", music.MusicBrainzArtistScraperID)
	return sdk.ScraperSpec{}
}

func loadMusicBrainzFixture(t *testing.T, name string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "musicbrainz", name))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

// TestMusicBrainzArtistScraperDeclaration pins what the host relies on: the
// scraper validates, is manual-only, follows "musicbrainz" so automatic
// identification and the default Assign source stay on the recording search,
// keeps MusicBrainz's request interval, and links the album to the release
// artists rather than the track performers.
func TestMusicBrainzArtistScraperDeclaration(t *testing.T) {
	b := music.Bundle()
	sdktest.RequireBundleValid(t, b)
	s := musicBrainzArtistScraper(t)

	ids := make([]string, 0, len(b.Scrapers))
	for _, sc := range b.Scrapers {
		ids = append(ids, sc.ID)
	}
	if i, j := slices.Index(ids, "musicbrainz"), slices.Index(ids, s.ID); i < 0 || j < i {
		t.Errorf("scraper order %v: %q must follow musicbrainz", ids, s.ID)
	}
	if !strings.Contains(s.LookupTemplate, "{parent}") || len(s.Children) != 2 {
		t.Errorf("lookup %q with %d child levels: want a {parent} lookup under two levels (manual-only)", s.LookupTemplate, len(s.Children))
	}
	if s.Endpoint != "https://musicbrainz.org/ws/2" || s.MinRequestIntervalMS < 1100 || s.AuthRef != "" {
		t.Errorf("endpoint %q interval %d auth %q: want the musicbrainz endpoint, >= 1100 ms, no auth", s.Endpoint, s.MinRequestIntervalMS, s.AuthRef)
	}

	relations := map[string]string{}
	var album *sdk.EntityMap
	for i, em := range s.EntityMaps {
		if prev, dup := relations[em.Relation]; dup {
			t.Errorf("relation %q declared by kinds %q and %q", em.Relation, prev, em.Kind)
		}
		relations[em.Relation] = em.Kind
		if em.Kind == "album" {
			album = &s.EntityMaps[i]
		}
	}
	want := map[string]string{"appears-on": "artist", music.ReleaseArtistRelation: "artist", "album-track": "album"}
	if !maps.Equal(relations, want) {
		t.Errorf("entity map relations = %v, want %v", relations, want)
	}
	if album == nil {
		t.Fatal("no album entity map")
	}
	if album.Path != "$" || album.NamePath != "title" || album.Container {
		t.Errorf("album map Path %q NamePath %q Container %v: want the release root named by its title", album.Path, album.NamePath, album.Container)
	}
	if got := album.KindRelations; !maps.Equal(got, map[string]string{"album-artist": music.ReleaseArtistRelation}) {
		t.Errorf("album KindRelations = %v, want album-artist -> %s", got, music.ReleaseArtistRelation)
	}
}

func TestMusicBrainzArtistSearchMapsArtists(t *testing.T) {
	s := musicBrainzArtistScraper(t)
	trace := sdktest.CompileScraperTrace(s, sdktest.TraceInput{
		Query:     "Radiohead",
		SearchDoc: loadMusicBrainzFixture(t, "artist-search.json"),
	})
	if len(trace.Requests) != 1 || trace.Requests[0].URL != "https://musicbrainz.org/ws/2/artist?query=Radiohead&fmt=json" {
		t.Fatalf("requests = %+v", trace.Requests)
	}
	if len(trace.Candidates) != 3 {
		t.Fatalf("candidates = %d, want 3", len(trace.Candidates))
	}
	first := trace.Candidates[0]
	if first.ID != radioheadMBID || first.Fields["title"] != "Radiohead" {
		t.Errorf("first candidate = %+v, want Radiohead %s", first, radioheadMBID)
	}
	for _, c := range trace.Candidates[1:] {
		if c.ID == "" || c.Fields["title"] == "" {
			t.Errorf("candidate missing id or title: %+v", c)
		}
	}
}

// childRow is one row the host would list at a child level.
type childRow struct {
	key, label, sequence, index, year string
	detail                            []string
}

// traceRows resolves one level's rows with the SDK trace, which shares the
// ChildListing path dialect: candidates are the level's items and the row
// paths map as search fields. itemsPath overrides ItemsPath for one group.
func traceRows(level sdk.ChildListing, itemsPath string, doc map[string]any) []childRow {
	fields := map[string]string{"label": level.Label, "sequence": level.Sequence, "index": level.Index, "year": level.Year}
	for i, p := range level.Detail {
		fields["detail."+strconv.Itoa(i)] = p
	}
	trace := sdktest.CompileScraperTrace(sdk.ScraperSpec{
		SearchTemplate:  "/",
		CandidatesPath:  itemsPath,
		CandidateIDPath: level.Key,
		SearchFieldMap:  fields,
		Transforms:      map[string]string{"year": "year-from-date"},
	}, sdktest.TraceInput{SearchDoc: doc})
	rows := make([]childRow, 0, len(trace.Candidates))
	for _, c := range trace.Candidates {
		row := childRow{key: c.ID, label: c.Fields["label"], sequence: c.Fields["sequence"], index: c.Fields["index"], year: c.Fields["year"]}
		for i := range level.Detail {
			if v := strings.TrimSpace(c.Fields["detail."+strconv.Itoa(i)]); v != "" {
				row.detail = append(row.detail, v)
			}
		}
		rows = append(rows, row)
	}
	return rows
}

// groupedRows mirrors GroupsPath/GroupSequence: rows flatten group by group,
// and each group's GroupSequence value is the Sequence of its rows.
func groupedRows(t *testing.T, level sdk.ChildListing, doc map[string]any) []childRow {
	t.Helper()
	groups := sdktest.CompileScraperTrace(sdk.ScraperSpec{
		SearchTemplate: "/",
		CandidatesPath: level.GroupsPath,
		SearchFieldMap: map[string]string{"sequence": level.GroupSequence},
	}, sdktest.TraceInput{SearchDoc: doc}).Candidates
	if len(groups) == 0 {
		t.Fatalf("%s: GroupsPath %q resolved no groups", level.Level, level.GroupsPath)
	}
	var rows []childRow
	for i, g := range groups {
		for _, row := range traceRows(level, level.GroupsPath+"."+strconv.Itoa(i)+"."+level.ItemsPath, doc) {
			row.sequence = g.Fields["sequence"]
			rows = append(rows, row)
		}
	}
	return rows
}

func TestMusicBrainzArtistReleaseRows(t *testing.T) {
	s := musicBrainzArtistScraper(t)
	level := s.Children[0]
	if got := strings.ReplaceAll(level.ListTemplate, "{id}", radioheadMBID); got != "/release?artist="+radioheadMBID+"&status=official&inc=release-groups+media&limit=100&offset={offset}&fmt=json" {
		t.Errorf("release list = %q", got)
	}
	if level.PageSize != 100 || s.Children[1].PageSize != 0 {
		t.Errorf("release/track page sizes = %d/%d, want 100/0", level.PageSize, s.Children[1].PageSize)
	}
	if level.MaxItems != 500 || s.Children[1].MaxItems != 500 {
		t.Errorf("MaxItems = (%d, %d), want (500, 500)", level.MaxItems, s.Children[1].MaxItems)
	}
	rows := traceRows(level, level.ItemsPath, loadMusicBrainzFixture(t, "artist-releases.json"))
	want := []childRow{
		{key: bends2CDRelease, label: "The Bends", year: "1995", detail: []string{"GB", "CD", "Album", "Pinkpop edition"}},
		{key: "8af759be-1495-4cc4-85a7-47edc21fa348", label: "The Bends", year: "1995", detail: []string{"GB", "CD", "Album", "EMI SWINDON, made in Italy, printed in Italy"}},
		{key: "746bf2f6-2ba4-3902-be25-84657182bfdf", label: "The Bends", year: "1995", detail: []string{"GB", `12" Vinyl`, "Album", "repress"}},
		// Partial dates: year and month only, then year only.
		{key: "9a25b959-2a36-32ee-a0ef-d94f050ed4ab", label: "Drill", year: "1992", detail: []string{"GB", "Vinyl", "EP"}},
		{key: "37539a5b-7788-4542-a29c-03eb64f63d93", label: "Radiohead", year: "1992", detail: []string{"GB", "Cassette", "EP"}},
	}
	if !slices.EqualFunc(rows, want, equalRow) {
		t.Fatalf("release rows =\n%+v\nwant\n%+v", rows, want)
	}
	for _, row := range rows {
		if !sdk.ValidChildKeySegment(row.key) {
			t.Errorf("release key %q is not a valid {parent} segment", row.key)
		}
	}
}

func TestMusicBrainzArtistTrackRowsAcrossDiscs(t *testing.T) {
	s := musicBrainzArtistScraper(t)
	level := s.Children[1]
	if got := strings.ReplaceAll(level.ListTemplate, "{parent}", bends2CDRelease); got != "/release/"+bends2CDRelease+"?inc=recordings&fmt=json" {
		t.Errorf("track list = %q", got)
	}
	rows := groupedRows(t, level, loadMusicBrainzFixture(t, "release-tracks-bends-2cd.json"))
	if len(rows) != 17 {
		t.Fatalf("track rows = %d, want 12 + 5", len(rows))
	}
	checks := map[int]childRow{
		0:  {key: "49bb3701-1b75-4232-8999-ff5318adf676", label: "Planet Telex", sequence: "1", index: "1"},
		6:  {key: justRecording, label: "Just", sequence: "1", index: "7"},
		11: {key: "99385b86-235b-4780-a8de-62993cae0388", label: "Street Spirit (Fade Out)", sequence: "1", index: "12"},
		12: {key: "1b65684e-05d8-4c25-b49f-fbf108cac166", label: "Fake Plastic Trees", sequence: "2", index: "1"},
		16: {key: "24715116-ec6c-41b0-b4bc-3c14bdb6e962", label: "High & Dry", sequence: "2", index: "5"},
	}
	for i, want := range checks {
		if !equalRow(rows[i], want) {
			t.Errorf("row %d = %+v, want %+v", i, rows[i], want)
		}
	}
}

func equalRow(a, b childRow) bool {
	return a.key == b.key && a.label == b.label && a.sequence == b.sequence && a.index == b.index &&
		a.year == b.year && slices.Equal(a.detail, b.detail)
}

// assignedTrack is what applying one track row writes.
type assignedTrack struct {
	lookupURL     string
	fields        map[string]string
	poster        string
	thumb         string
	album         string
	albumRelease  string
	albumArtwork  string
	albumArtists  []string // the release-artist map, linked as album-artist
	trackArtists  []string // the appears-on map
	albumArtistID string
}

// applyTrack substitutes the chosen release ({parent}) and the row's ordinals
// ({sequence}, {index}) the way the host does, then resolves the lookup
// document with the SDK trace. The trace maps FieldMap and ArtworkMap; entity
// map paths are resolved through it too (Path, element, then the
// element-relative path), since the trace grades only container maps.
func applyTrack(t *testing.T, s sdk.ScraperSpec, release string, disc, track int, doc map[string]any) assignedTrack {
	t.Helper()
	sub := strings.NewReplacer("{parent}", release, "{sequence}", strconv.Itoa(disc), "{index}", strconv.Itoa(track)).Replace
	spec := s
	spec.LookupTemplate = sub(s.LookupTemplate)
	spec.FieldMap = map[string]string{}
	for k, v := range s.FieldMap {
		spec.FieldMap[k] = sub(v)
	}
	spec.ArtworkMap = map[string]string{}
	for k, v := range s.ArtworkMap {
		spec.ArtworkMap[k] = sub(v)
	}
	byRelation := map[string]sdk.EntityMap{}
	for _, em := range s.EntityMaps {
		byRelation[em.Relation] = em
	}
	album := byRelation["album-track"]
	element := func(em sdk.EntityMap, i int, rel string) string {
		p := sub(em.Path)
		if p == "$" {
			return rel
		}
		return p + "." + strconv.Itoa(i) + "." + rel
	}
	for _, rel := range []string{"appears-on", music.ReleaseArtistRelation} {
		for i := range 3 {
			spec.FieldMap["entity."+rel+"."+strconv.Itoa(i)] = element(byRelation[rel], i, byRelation[rel].NamePath)
		}
	}
	spec.FieldMap["entity.album.name"] = element(album, 0, album.NamePath)
	spec.FieldMap["entity.album.release"] = element(album, 0, album.FieldMap["musicbrainz-release-id"])
	spec.FieldMap["entity.album.artwork"] = element(album, 0, album.ArtworkPath)
	spec.FieldMap["entity.album-artist.id"] = element(byRelation[music.ReleaseArtistRelation], 0, byRelation[music.ReleaseArtistRelation].FieldMap["musicbrainz-id"])

	trace := sdktest.CompileScraperTrace(spec, sdktest.TraceInput{ID: "unused", LookupDoc: doc})
	if len(trace.Requests) != 1 {
		t.Fatalf("requests = %+v", trace.Requests)
	}
	got := assignedTrack{
		lookupURL:     trace.Requests[0].URL,
		fields:        map[string]string{},
		poster:        trace.Artwork["poster"],
		thumb:         trace.Artwork["thumb"],
		album:         trace.Fields["entity.album.name"],
		albumRelease:  trace.Fields["entity.album.release"],
		albumArtistID: trace.Fields["entity.album-artist.id"],
	}
	if value := trace.Fields["entity.album.artwork"]; value != "" {
		got.albumArtwork = strings.ReplaceAll(album.ArtworkURLTemplate, "{value}", value)
	}
	for k, v := range trace.Fields {
		switch {
		case strings.HasPrefix(k, "entity.appears-on."):
			got.trackArtists = append(got.trackArtists, v)
		case strings.HasPrefix(k, "entity."+music.ReleaseArtistRelation+"."):
			got.albumArtists = append(got.albumArtists, v)
		case !strings.HasPrefix(k, "entity.") && v != "":
			// An empty disambiguation resolves to ""; only values
			// that carry data are compared.
			got.fields[k] = v
		}
	}
	slices.Sort(got.trackArtists)
	slices.Sort(got.albumArtists)
	return got
}

func TestMusicBrainzArtistLookupAppliesDiscOneTrackSeven(t *testing.T) {
	s := musicBrainzArtistScraper(t)
	got := applyTrack(t, s, bends2CDRelease, 1, 7, loadMusicBrainzFixture(t, "release-bends-2cd.json"))

	if want := "https://musicbrainz.org/ws/2/release/" + bends2CDRelease + "?inc=recordings+artist-credits+release-groups&fmt=json"; got.lookupURL != want {
		t.Errorf("lookup URL = %q, want %q", got.lookupURL, want)
	}
	wantFields := map[string]string{
		"title":                              "Just",
		"year":                               "1995",
		"media.album":                        "The Bends",
		"media.disc-number":                  "1",
		"media.track-number":                 "7",
		"media.release-year":                 "1995",
		"media.musicbrainz-recording-id":     justRecording,
		"media.musicbrainz-release-id":       bends2CDRelease,
		"media.musicbrainz-release-group-id": "b8048f24-c026-3398-b23a-b5e50716cbc7",
	}
	if !maps.Equal(got.fields, wantFields) {
		t.Errorf("fields =\n%v\nwant\n%v", got.fields, wantFields)
	}
	cover := "https://coverartarchive.org/release/" + bends2CDRelease + "/front"
	if got.poster != cover || got.albumArtwork != cover {
		t.Errorf("poster %q album artwork %q, want %q", got.poster, got.albumArtwork, cover)
	}
	if got.album != "The Bends" || got.albumRelease != bends2CDRelease {
		t.Errorf("album %q (%s), want The Bends (%s)", got.album, got.albumRelease, bends2CDRelease)
	}
	if !slices.Equal(got.albumArtists, []string{"Radiohead"}) || got.albumArtistID != radioheadMBID {
		t.Errorf("album artists %v (%s), want Radiohead", got.albumArtists, got.albumArtistID)
	}
	if !slices.Equal(got.trackArtists, []string{"Radiohead"}) {
		t.Errorf("track artists = %v, want Radiohead", got.trackArtists)
	}

	// Disc 2 track 1 of the same release is a different recording of a
	// title on disc 1: the ordinals, not the title, pick the track.
	disc2 := applyTrack(t, s, bends2CDRelease, 2, 1, loadMusicBrainzFixture(t, "release-bends-2cd.json"))
	if disc2.fields["title"] != "Fake Plastic Trees" || disc2.fields["media.disc-number"] != "2" ||
		disc2.fields["media.musicbrainz-recording-id"] != "1b65684e-05d8-4c25-b49f-fbf108cac166" {
		t.Errorf("disc 2 track 1 fields = %v", disc2.fields)
	}
}

func TestArtistAssignmentRequiresConfirmedFront(t *testing.T) {
	s := musicBrainzArtistScraper(t)
	for _, front := range []any{false, nil} {
		doc := loadMusicBrainzFixture(t, "release-bends-2cd.json")
		if front == nil {
			delete(doc, "cover-art-archive")
		} else {
			doc["cover-art-archive"] = map[string]any{"front": front}
		}
		got := applyTrack(t, s, bends2CDRelease, 1, 7, doc)
		if got.poster != "" || got.thumb != "" || got.albumArtwork != "" || got.albumRelease != bends2CDRelease {
			t.Errorf("front=%v: unexpected assignment %+v", front, got)
		}
	}
}

// TestMusicBrainzArtistParentDecidesAlbum applies the same recording from the
// original album and from a compilation: the chosen release, not the
// recording, decides the album, ordinals, cover and album artist.
func TestMusicBrainzArtistParentDecidesAlbum(t *testing.T) {
	s := musicBrainzArtistScraper(t)
	original := applyTrack(t, s, bends2CDRelease, 1, 7, loadMusicBrainzFixture(t, "release-bends-2cd.json"))
	compilation := applyTrack(t, s, mtvFreshRelease, 1, 5, loadMusicBrainzFixture(t, "release-mtv-fresh.json"))

	if original.fields["media.musicbrainz-recording-id"] != justRecording || compilation.fields["media.musicbrainz-recording-id"] != justRecording {
		t.Fatalf("recordings %q and %q, want %s on both", original.fields["media.musicbrainz-recording-id"], compilation.fields["media.musicbrainz-recording-id"], justRecording)
	}
	if compilation.fields["title"] != "Just" || compilation.album != "MTV Fresh" || compilation.fields["media.album"] != "MTV Fresh" {
		t.Errorf("compilation title %q album %q / %q, want Just on MTV Fresh", compilation.fields["title"], compilation.album, compilation.fields["media.album"])
	}
	if compilation.fields["media.track-number"] != "5" || compilation.fields["media.musicbrainz-release-id"] != mtvFreshRelease {
		t.Errorf("compilation fields = %v", compilation.fields)
	}
	if want := "https://coverartarchive.org/release/" + mtvFreshRelease + "/front"; compilation.poster != want {
		t.Errorf("compilation cover = %q, want %q", compilation.poster, want)
	}
	if !slices.Equal(compilation.albumArtists, []string{"Various Artists"}) || compilation.albumArtistID != variousMBID {
		t.Errorf("compilation album artists %v (%s), want Various Artists", compilation.albumArtists, compilation.albumArtistID)
	}
	if !slices.Equal(compilation.trackArtists, []string{"Radiohead"}) {
		t.Errorf("compilation track artists = %v, want Radiohead", compilation.trackArtists)
	}
	if original.album == compilation.album || original.poster == compilation.poster {
		t.Errorf("original and compilation share album %q / cover %q", original.album, original.poster)
	}
}
