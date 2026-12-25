package music

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMapEmptyTags(t *testing.T) {
	if got := MapHydration(nil, ""); !got.Empty() {
		t.Fatalf("nil tags must map to empty Hydration, got %+v", got)
	}
	if got := MapHydration(map[string]string{}, ""); !got.Empty() {
		t.Fatalf("empty tags must map to empty Hydration, got %+v", got)
	}
	// Whitespace-only values are dropped, leaving nothing to hydrate.
	if got := MapHydration(map[string]string{"title": "  ", "track": ""}, ""); !got.Empty() {
		t.Fatalf("blank tag values must map to empty Hydration, got %+v", got)
	}
}

func TestMapFolderFallback(t *testing.T) {
	h := MapHydration(nil, "/music/Radiohead/OK Computer/CD1/01 - Airbag.flac")
	if h.Title != "Airbag" || h.Album != "OK Computer" || h.AlbumArtist != "Radiohead" || h.TrackNumber != 1 || h.DiscNumber != 1 {
		t.Fatalf("folder fallback = %+v", h)
	}
	if len(h.Credits) != 1 || h.Credits[0].Artist != "Radiohead" {
		t.Fatalf("folder artist credits = %+v", h.Credits)
	}
	for _, field := range []string{"title", "album", "albumartist", "artist", "track-number", "disc-number"} {
		if h.Sources[field] != HydrationSourcePath {
			t.Errorf("Sources[%q] = %q, want %q", field, h.Sources[field], HydrationSourcePath)
		}
	}

	h = MapHydration(map[string]string{"TITLE": "Tagged title"}, "/music/Boards of Canada/Music Has the Right to Children (1998)/02.flac")
	if h.Album != "Music Has the Right to Children" || h.ReleaseYear != 1998 {
		t.Fatalf("album-year folder fallback = %+v", h)
	}
}

// Every usual spelling of a disc folder belongs to the album above it.
func TestDiscFolderSpellings(t *testing.T) {
	for _, folder := range []string{"CD1", "cd 01", "Disc 1", "Disk 1", "Disc_1", "CD-1", "Disc 1 - The Early Years", "CD 1 (Live)"} {
		h := MapHydration(nil, "/music/Radiohead/OK Computer/"+folder+"/01 - Airbag.flac")
		if h.Album != "OK Computer" || h.AlbumArtist != "Radiohead" || h.DiscNumber != 1 {
			t.Errorf("%q: album %q by %q, disc %d", folder, h.Album, h.AlbumArtist, h.DiscNumber)
		}
	}
	for _, folder := range []string{"Discovery", "Disco 2000", "CD 100"} {
		if h := MapHydration(nil, "/music/Artist/"+folder+"/01 - Song.flac"); h.Album != folder || h.AlbumArtist != "Artist" {
			t.Errorf("%q: album %q by %q", folder, h.Album, h.AlbumArtist)
		}
	}
}

// The folder that holds the whole library names neither an artist nor an
// album. Leaving the album artist empty lets the host use the track's artist.
func TestLibraryFolderIsNoArtistOrAlbum(t *testing.T) {
	tags := map[string]string{"TITLE": "Come Together", "ARTIST": "The Beatles", "ALBUM": "Abbey Road"}
	h := MapHydration(tags, "/media/music/Abbey Road/01 Come Together.mp3")
	if h.AlbumArtist != "" || h.Album != "Abbey Road" || len(h.Credits) != 1 || h.Credits[0].Artist != "The Beatles" {
		t.Errorf("tagged album in the library folder = %+v", h)
	}
	delete(tags, "ALBUM")
	for _, path := range []string{"/media/music/Come Together.mp3", "/srv/Music/Downloads/Come Together.mp3", "/mnt/disk/Music/Come Together.mp3", "/mnt/disk/Music/01 Come Together.mp3", "/media/usb/Music/01 Come Together.mp3", "/data/Music/Come Together.mp3", "/data/libraries/Music/Come Together.mp3"} {
		if h := MapHydration(tags, path); h.Album != "" || h.AlbumArtist != "" {
			t.Errorf("%s: album %q by %q, want neither", path, h.Album, h.AlbumArtist)
		}
	}
	h = MapHydration(nil, "/media/music/Abbey Road/01 Come Together.mp3")
	if h.Album != "Abbey Road" || h.AlbumArtist != "" || len(h.Credits) != 0 {
		t.Errorf("untagged album in the library folder = %+v", h)
	}
	h = MapHydration(tags, "/media/music/The Beatles/Abbey Road/01 Come Together.mp3")
	if h.Album != "Abbey Road" || h.AlbumArtist != "The Beatles" {
		t.Errorf("artist folder no longer read: %+v", h)
	}
	for _, path := range []string{"/media/music/Madonna/Music/01 Music.mp3", "/collection/Madonna/Music/01 Music.mp3", "/srv/collection/Madonna/Music/Music.mp3"} {
		if h := MapHydration(nil, path); h.Album != "Music" || h.AlbumArtist != "Madonna" {
			t.Errorf("%s: album %q by %q, want Music by Madonna", path, h.Album, h.AlbumArtist)
		}
	}
}

func TestMapRemainingStandardTags(t *testing.T) {
	h := MapHydration(map[string]string{
		"TCOM":                       "Alice Composer",
		"TCMP":                       "1",
		"TSOP":                       "Artist, The",
		"TSOA":                       "Album, The",
		"TSO2":                       "Various Artists",
		"USLT":                       "Words from tags",
		"TBPM":                       "123",
		"POPM":                       "196/255",
		"COMM":                       "liner note",
		"MUSICBRAINZ_RELEASEGROUPID": testReleaseID,
		"MUSICBRAINZ_ARTISTID":       testArtistID,
		"MUSICBRAINZ_ALBUMARTISTID":  testOtherArtistID,
	}, "/music/Artist/Album/01 - Song.mp3")
	if h.Composer != "Alice Composer" || !h.Compilation || h.ArtistSort != "Artist, The" || h.AlbumSort != "Album, The" || h.AlbumArtistSort != "Various Artists" {
		t.Fatalf("composer/compilation/sort tags = %+v", h)
	}
	if h.Lyrics != "Words from tags" || h.BPM != 123 || !h.RatingSet || h.Rating < 3.84 || h.Rating > 3.85 || h.Comment != "liner note" {
		t.Fatalf("lyrics/bpm/rating/comment tags = %+v", h)
	}
	if h.ReleaseGroupMBID != testReleaseID || h.ArtistMBID != testArtistID || h.AlbumArtistMBID != testOtherArtistID {
		t.Fatalf("extended MBIDs = %+v", h)
	}

	mp4 := MapHydration(map[string]string{
		"©wrt": "MP4 Composer", "cpil": "1", "soar": "Artist Sort", "soal": "Album Sort",
		"soaa": "Album Artist Sort", "©lyr": "MP4 Lyrics", "tmpo": "99",
		"rtng": "4", "©cmt": "MP4 Comment",
	}, "/music/Artist/Album/01 - Song.m4a")
	if mp4.Composer != "MP4 Composer" || !mp4.Compilation || mp4.ArtistSort != "Artist Sort" ||
		mp4.AlbumSort != "Album Sort" || mp4.AlbumArtistSort != "Album Artist Sort" ||
		mp4.Lyrics != "MP4 Lyrics" || mp4.BPM != 99 || mp4.RatingSet || mp4.ContentAdvisory != "explicit" || mp4.Comment != "MP4 Comment" {
		t.Fatalf("MP4 aliases = %+v", mp4)
	}
}

func TestMapSiblingLRCFallback(t *testing.T) {
	dir := t.TempDir()
	audio := filepath.Join(dir, "01 - Airbag.flac")
	if err := os.WriteFile(filepath.Join(dir, "01 - Airbag.lrc"), []byte("[00:01.00]In the next world war"), 0o600); err != nil {
		t.Fatal(err)
	}
	h := MapHydration(nil, audio)
	if h.Lyrics != "[00:01.00]In the next world war" || h.Sources["lyrics"] != HydrationSourceSidecar {
		t.Fatalf("sidecar lyrics = %q source = %q", h.Lyrics, h.Sources["lyrics"])
	}
}

// CORE-0399: an oversized or symlinked .lrc sidecar is not read.
func TestMapSiblingLRCRefusesOversizedAndSymlink(t *testing.T) {
	dir := t.TempDir()
	big := filepath.Join(dir, "big.flac")
	if err := os.WriteFile(filepath.Join(dir, "big.lrc"), []byte(strings.Repeat("x", maxSidecarLyricsBytes+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if h := MapHydration(nil, big); h.Lyrics != "" {
		t.Fatalf("oversized sidecar read: %d bytes", len(h.Lyrics))
	}
	target := filepath.Join(dir, "target.txt")
	if err := os.WriteFile(target, []byte("[00:01.00]linked"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "link.lrc")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	if h := MapHydration(nil, filepath.Join(dir, "link.flac")); h.Lyrics != "" {
		t.Fatalf("symlinked sidecar read: %q", h.Lyrics)
	}
}

func TestMapCoreFields(t *testing.T) {
	h := MapHydration(map[string]string{
		"TITLE":                "Paranoid Android",
		"ALBUM":                "OK Computer",
		"TRACK":                "2/12",
		"DISC":                 "1/1",
		"DATE":                 "1997-05-21",
		"ARTIST":               "Radiohead",
		"ALBUMARTIST":          "Radiohead",
		"GENRE":                "Alternative Rock",
		"MUSICBRAINZ_TRACKID":  testRecordingID,
		"MUSICBRAINZ_ALBUMID":  testReleaseID,
		"MUSICBRAINZ_ARTISTID": testArtistID,
	}, "/music/radiohead/ok-computer/02.flac")

	if h.Title != "Paranoid Android" {
		t.Errorf("Title = %q", h.Title)
	}
	if h.Album != "OK Computer" {
		t.Errorf("Album = %q", h.Album)
	}
	if h.TrackNumber != 2 {
		t.Errorf("TrackNumber = %d, want 2 (from \"2/12\")", h.TrackNumber)
	}
	if h.DiscNumber != 1 {
		t.Errorf("DiscNumber = %d, want 1", h.DiscNumber)
	}
	if h.ReleaseYear != 1997 {
		t.Errorf("ReleaseYear = %d, want 1997", h.ReleaseYear)
	}
	want := time.Date(1997, 5, 21, 0, 0, 0, 0, time.UTC)
	if !h.ReleaseDate.Equal(want) {
		t.Errorf("ReleaseDate = %v, want %v", h.ReleaseDate, want)
	}
	if len(h.Credits) != 1 || h.Credits[0].Artist != "Radiohead" || h.Credits[0].CreditedAs != "Radiohead" {
		t.Errorf("Credits = %+v, want one Radiohead credit", h.Credits)
	}
	if h.AlbumArtist != "Radiohead" {
		t.Errorf("AlbumArtist = %q", h.AlbumArtist)
	}
	if len(h.Genres) != 1 || h.Genres[0] != "Alternative Rock" {
		t.Errorf("Genres = %v", h.Genres)
	}
	if h.RecordingMBID != testRecordingID || h.ReleaseMBID != testReleaseID || h.ArtistMBID != testArtistID {
		t.Errorf("MBIDs = (%q,%q,%q)", h.RecordingMBID, h.ReleaseMBID, h.ArtistMBID)
	}
}

func TestMapCaseAndSpellingInsensitive(t *testing.T) {
	// Vorbis-style lowercase + alternate album_artist spelling.
	h := MapHydration(map[string]string{
		"title":        "Song",
		"tracknumber":  "5",
		"discnumber":   "2",
		"album_artist": "VA",
	}, "/x.ogg")
	if h.Title != "Song" || h.TrackNumber != 5 || h.DiscNumber != 2 || h.AlbumArtist != "VA" {
		t.Fatalf("case/spelling-insensitive lookup failed: %+v", h)
	}
}

func TestMapMultiValuedArtistsAndGenresLiteral(t *testing.T) {
	// NUL-separated repeated frames (FFmpeg) and ";"-joined values split; no
	// "feat." splitting — values stay literal.
	h := MapHydration(map[string]string{
		"ARTIST": "Run the Jewels\x00Zack de la Rocha",
		"GENRE":  "Hip-Hop; Rap",
		"TITLE":  "Close Your Eyes (feat. Zack de la Rocha)",
	}, "/x.mp3")
	if len(h.Credits) != 2 {
		t.Fatalf("Credits = %+v, want 2", h.Credits)
	}
	if h.Credits[0].Artist != "Run the Jewels" || h.Credits[1].Artist != "Zack de la Rocha" {
		t.Errorf("Credits = %+v", h.Credits)
	}
	if len(h.Genres) != 2 || h.Genres[0] != "Hip-Hop" || h.Genres[1] != "Rap" {
		t.Errorf("Genres = %v", h.Genres)
	}
	// "feat." in the title is preserved verbatim — no split into a credit.
	if h.Title != "Close Your Eyes (feat. Zack de la Rocha)" {
		t.Errorf("Title must stay literal, got %q", h.Title)
	}
}

func TestSplitTagValuesSlashIsNotADelimiter(t *testing.T) {
	// "/" is NOT a delimiter for splitTagValues — only NUL and ";" split.
	got := splitTagValues("A/B")
	if len(got) != 1 || got[0] != "A/B" {
		t.Errorf("splitTagValues(%q) = %v, want single-element [%q]", "A/B", got, "A/B")
	}
}

func TestMapBareYearAndPartialDate(t *testing.T) {
	// Bare year → year only, zero date.
	h := MapHydration(map[string]string{"DATE": "1985", "TITLE": "t"}, "/x.flac")
	if h.ReleaseYear != 1985 || !h.ReleaseDate.IsZero() {
		t.Errorf("bare year: year=%d date=%v, want 1985 / zero", h.ReleaseYear, h.ReleaseDate)
	}
	// Year-month → full date kept.
	h = MapHydration(map[string]string{"DATE": "2003-09", "TITLE": "t"}, "/x.flac")
	if h.ReleaseYear != 2003 || h.ReleaseDate.IsZero() {
		t.Errorf("year-month: year=%d date=%v", h.ReleaseYear, h.ReleaseDate)
	}
	// Messy taggers: leading year in a noisy string.
	h = MapHydration(map[string]string{"DATE": "1998 (Remastered)", "TITLE": "t"}, "/x.flac")
	if h.ReleaseYear != 1998 {
		t.Errorf("noisy date: year=%d, want 1998", h.ReleaseYear)
	}
}

// TestMapDiscNumberAbsentDefaultsToZero: a single-disc release commonly carries
// no DISC/DISCNUMBER tag at all. MapHydration must leave DiscNumber at its
// zero value in that case (not synthesize disc 1) while still hydrating the
// track's other present fields — a regression that defaulted absent discs to
// 1 would misrepresent an unknown ordinal as a known one.
func TestMapDiscNumberAbsentDefaultsToZero(t *testing.T) {
	h := MapHydration(map[string]string{
		"TITLE": "Idioteque",
		"TRACK": "8",
		"ALBUM": "Kid A",
	}, "/music/radiohead/kid-a/08.flac")
	if h.DiscNumber != 0 {
		t.Errorf("DiscNumber = %d, want 0 (no disc tag present)", h.DiscNumber)
	}
	if h.TrackNumber != 8 || h.Title != "Idioteque" || h.Album != "Kid A" {
		t.Errorf("other fields not hydrated: %+v", h)
	}
	if h.Empty() {
		t.Error("Hydration must not report Empty when title/track/album are present")
	}
}

// TestNormalizeTagsCollisionDeterministic: two source spellings that collide
// after key normalization ("TITLE"/"title") must resolve the same way on every
// call — the first non-empty value in sorted source-key order wins ("TITLE"
// sorts before "title"), a fixed rule rather than map iteration order. The
// sdk.FilenameParser determinism contract reaches MapHydration through
// Parser.Parse, so a random winner here would make Parse itself flaky.
func TestNormalizeTagsCollisionDeterministic(t *testing.T) {
	tags := map[string]string{"TITLE": "From Uppercase", "title": "From Lowercase"}
	for i := 0; i < 32; i++ {
		h := MapHydration(tags, "/x.flac")
		if h.Title != "From Uppercase" {
			t.Fatalf("iteration %d: Title = %q, want %q (first non-empty value in sorted source-key order)",
				i, h.Title, "From Uppercase")
		}
	}
}

func TestLeadingInt(t *testing.T) {
	for in, want := range map[string]int{"5": 5, "5/12": 5, "05": 5, "": 0, "x": 0, "12/12": 12} {
		if got := leadingInt(in); got != want {
			t.Errorf("leadingInt(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestDecideHydrationWrite(t *testing.T) {
	cases := []struct {
		name              string
		recorded, current string
		want              HydrationWrite
	}{
		{"never hydrated", "", "sha256:aaa", HydrationWriteFresh},
		{"hydrated before fingerprints were recorded", "", "", HydrationWriteFresh},
		{"unchanged bytes", "sha256:aaa", "sha256:aaa", HydrationWriteSkip},
		{"no current fingerprint cannot prove a change", "sha256:aaa", "", HydrationWriteSkip},
		{"re-tagged bytes", "sha256:aaa", "sha256:bbb", HydrationWriteReplace},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DecideHydrationWrite(tc.recorded, tc.current); got != tc.want {
				t.Fatalf("DecideHydrationWrite(%q, %q) = %d, want %d", tc.recorded, tc.current, got, tc.want)
			}
		})
	}
}

// The re-tag path must be a write-free no-op for unchanged bytes: a seam that
// writes only on Fresh/Replace performs zero writes across repeated rescans of
// the same fingerprint and exactly one when the fingerprint moves.
func TestDecideHydrationWriteCountsWritesOnlyOnChange(t *testing.T) {
	writes := 0
	recorded := ""
	hydrate := func(current string) {
		switch DecideHydrationWrite(recorded, current) {
		case HydrationWriteFresh, HydrationWriteReplace:
			writes++
			recorded = current
		case HydrationWriteSkip:
		}
	}
	hydrate("sha256:v1")
	hydrate("sha256:v1")
	hydrate("sha256:v1")
	if writes != 1 {
		t.Fatalf("unchanged rescans must not write: writes = %d, want 1", writes)
	}
	hydrate("sha256:v2")
	if writes != 2 {
		t.Fatalf("a moved fingerprint must write exactly once: writes = %d, want 2", writes)
	}
}

func TestMapHydrationReplayGain(t *testing.T) {
	h := MapHydration(map[string]string{
		"REPLAYGAIN_TRACK_GAIN": "-6.52 dB",
		"replaygain album gain": "+1.25dB",
		"replaygain_track_peak": "0.988525",
		"replaygain-album-peak": "1.0",
	}, "/music/Artist/Album/01 - Track.flac")

	if !h.ReplayGainTrackGainSet || h.ReplayGainTrackGain != -6.52 {
		t.Errorf("ReplayGainTrackGain = (%v, %v), want (-6.52, true)", h.ReplayGainTrackGain, h.ReplayGainTrackGainSet)
	}
	if !h.ReplayGainAlbumGainSet || h.ReplayGainAlbumGain != 1.25 {
		t.Errorf("ReplayGainAlbumGain = (%v, %v), want (1.25, true)", h.ReplayGainAlbumGain, h.ReplayGainAlbumGainSet)
	}
	if !h.ReplayGainTrackPeakSet || h.ReplayGainTrackPeak != 0.988525 {
		t.Errorf("ReplayGainTrackPeak = (%v, %v), want (0.988525, true)", h.ReplayGainTrackPeak, h.ReplayGainTrackPeakSet)
	}
	if !h.ReplayGainAlbumPeakSet || h.ReplayGainAlbumPeak != 1.0 {
		t.Errorf("ReplayGainAlbumPeak = (%v, %v), want (1.0, true)", h.ReplayGainAlbumPeak, h.ReplayGainAlbumPeakSet)
	}

	// Zero gain is valid and marks Hydration non-empty.
	zero := MapHydration(map[string]string{
		"replaygain_track_gain": "+0.00 dB",
	}, "")
	if !zero.ReplayGainTrackGainSet || zero.ReplayGainTrackGain != 0 {
		t.Errorf("zero ReplayGainTrackGain = (%v, %v), want (0, true)", zero.ReplayGainTrackGain, zero.ReplayGainTrackGainSet)
	}
	if zero.Empty() {
		t.Errorf("Hydration with ReplayGainTrackGainSet=true reported Empty() = true")
	}

	// Invalid ReplayGain values are ignored.
	bad := MapHydration(map[string]string{
		"replaygain_track_gain": "not-a-number dB",
		"replaygain_track_peak": "NaN",
	}, "track.flac")
	if bad.ReplayGainTrackGainSet || bad.ReplayGainTrackPeakSet {
		t.Errorf("invalid ReplayGain tags should not be set: %+v", bad)
	}
}

func TestMapClassicalAndBoxSetTags(t *testing.T) {
	vorbis := MapHydration(map[string]string{
		"WORK":           "Symphony No. 9 in D minor, Op. 125",
		"MOVEMENT":       "Allegro ma non troppo, un poco maestoso",
		"MOVEMENTNUMBER": "1/4",
		"CONDUCTOR":      "Herbert von Karajan",
		"DISCSUBTITLE":   "The Early Recordings",
	}, "track.flac")
	if vorbis.Work != "Symphony No. 9 in D minor, Op. 125" ||
		vorbis.Movement != "Allegro ma non troppo, un poco maestoso" ||
		vorbis.MovementNumber != 1 ||
		vorbis.Conductor != "Herbert von Karajan" ||
		vorbis.DiscSubtitle != "The Early Recordings" {
		t.Fatalf("vorbis classical/box-set tags = %+v", vorbis)
	}
	if vorbis.Empty() {
		t.Fatalf("vorbis classical/box-set Hydration reported Empty() = true")
	}

	id3 := MapHydration(map[string]string{
		"GRP1": "Goldberg Variations, BWV 988",
		"MVNM": "Aria",
		"MVIN": "01/32",
		"TPE3": "Glenn Gould",
		"TSST": "1955 Studio Recording",
	}, "track.mp3")
	if id3.Work != "Goldberg Variations, BWV 988" ||
		id3.Movement != "Aria" ||
		id3.MovementNumber != 1 ||
		id3.Conductor != "Glenn Gould" ||
		id3.DiscSubtitle != "1955 Studio Recording" {
		t.Fatalf("ID3 classical/box-set tags = %+v", id3)
	}

	mp4 := MapHydration(map[string]string{
		"©wrk": "Cello Suite No. 1 in G major, BWV 1007",
		"©mvn": "Prélude",
		"©mvi": "1",
		"©con": "Mstislav Rostropovich",
	}, "track.m4a")
	if mp4.Work != "Cello Suite No. 1 in G major, BWV 1007" ||
		mp4.Movement != "Prélude" ||
		mp4.MovementNumber != 1 ||
		mp4.Conductor != "Mstislav Rostropovich" {
		t.Fatalf("MP4 classical tags = %+v", mp4)
	}

	// Each individual field marks Hydration non-empty.
	for _, tc := range []map[string]string{
		{"WORK": "W"},
		{"MOVEMENT": "M"},
		{"MOVEMENTNUMBER": "2"},
		{"CONDUCTOR": "C"},
		{"TSST": "Disc 1"},
	} {
		if h := MapHydration(tc, ""); h.Empty() {
			t.Errorf("MapHydration(%v) reported Empty() = true", tc)
		}
	}
}

const (
	testArtistID      = "11111111-1111-4111-8111-111111111111"
	testOtherArtistID = "22222222-2222-4222-8222-222222222222"
	testRecordingID   = "33333333-3333-4333-8333-333333333333"
	testReleaseID     = "44444444-4444-4444-8444-444444444444"
)

func TestArtistIDGapsAndAdvisory(t *testing.T) {
	h := MapHydration(map[string]string{
		"artist":               "Alice;Bob;Jo;Chris",
		"musicbrainz_artistid": ";" + testArtistID + ";invalid;" + testOtherArtistID,
		"musicbrainz_trackid":  "3/12", "rtng": "2",
	}, "")
	if len(h.Credits) != 4 || h.Credits[0].MBID != "" || h.Credits[1].MBID != testArtistID || h.Credits[2].MBID != "" ||
		len(h.ArtistMBIDs) != 2 || h.ArtistMBIDs[1] != testOtherArtistID || h.RecordingMBID != "" || h.RatingSet || h.ContentAdvisory != "clean" {
		t.Fatalf("unexpected tag mapping: %+v", h)
	}
}

func TestMapHydrationPositionalMBIDAndScalarListenBrainz(t *testing.T) {
	const u1 = "11111111-1111-4111-8111-111111111111"
	const u2 = "22222222-2222-4222-8222-222222222222"
	h := MapHydration(map[string]string{
		"artist":               "Alice;Alice;Bob",
		"musicbrainz_artistid": u1 + ";;" + u2,
	}, "/music/Artist/Album/01 - Song.flac")
	if len(h.Credits) != 2 || h.Credits[0].Artist != "Alice" || h.Credits[0].MBID != u1 || h.Credits[1].Artist != "Bob" || h.Credits[1].MBID != u2 {
		t.Fatalf("Credits = %+v, want positional Bob->%s", h.Credits, u2)
	}
	if h.ArtistMBID != u1 {
		t.Errorf("ArtistMBID = %q, want scalar %q", h.ArtistMBID, u1)
	}
}

func TestRatingOneIsOneStar(t *testing.T) {
	for raw, want := range map[string]float64{"1": 1, "0.6": 3, "2": 2} {
		if got := MapHydration(map[string]string{"rating": raw}, "/x.flac").Rating; got != want {
			t.Errorf("rating %q = %v, want %v", raw, got, want)
		}
	}
}

// The keys are the ones ffprobe reports for an M4A carrying an rtng atom.
func TestMP4AdvisoryIsNotAStarRating(t *testing.T) {
	for raw, want := range map[string]string{"0": "none", "1": "explicit", "2": "clean", "4": "explicit"} {
		h := MapHydration(map[string]string{"major_brand": "M4A ", "rating": raw}, "/x.m4a")
		if h.RatingSet || h.ContentAdvisory != want {
			t.Errorf("rating %q = %v (set %v), advisory %q, want %q", raw, h.Rating, h.RatingSet, h.ContentAdvisory, want)
		}
	}
	if h := MapHydration(map[string]string{"major_brand": "M4A ", "rating": "80"}, "/x.m4a"); h.Rating != 4 {
		t.Errorf("freeform MP4 rating = %v, want 4", h.Rating)
	}
}

func TestRatingWithItsOwnScale(t *testing.T) {
	for raw, want := range map[string]float64{"196/255": 196.0 / 255 * 5, "3/5": 3, "8/10": 4} {
		if got := MapHydration(map[string]string{"rating": raw}, "/x.flac").Rating; math.Abs(got-want) > 1e-9 {
			t.Errorf("rating %q = %v, want %v", raw, got, want)
		}
	}
}
