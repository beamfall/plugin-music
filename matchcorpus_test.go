package music_test

import (
	"os"
	"path/filepath"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
	"github.com/beamfall/plugin-sdk/sdktest"

	music "github.com/beamfall/plugin-music"
)

// TestMatchCorpus seeds the Music plugin's matching-regression corpus
// via the SDK match-corpus harness: one MatchFamily per hostile-input
// class this plugin must not silently mis-resolve. Under the fail-closed
// matching baseline the regression a family guards is a *wrong
// match* — a WantID=="" case routing to the unmatched queue is the intended,
// passing outcome, not a failure. The parser/scorer under test are the
// filename parser/scorer path: tag-poor fixtures exercise filename
// fallback, while tag-bearing fixtures pin the tag-authoritative rules.
func TestMatchCorpus(t *testing.T) {
	sidecarDir := t.TempDir()
	sidecarPath := filepath.Join(sidecarDir, "01 - Airbag.flac")
	if err := os.WriteFile(filepath.Join(sidecarDir, "01 - Airbag.lrc"), []byte("sidecar lyrics"), 0o600); err != nil {
		t.Fatal(err)
	}

	folderFallback := folderFallbackFamily()
	extendedTags := extendedTagsFamily()
	siblingLRC := siblingLRCFamily(sidecarPath)
	compilation := compilationTagFamily()
	mbidGrouping := mbidGroupingFamily()
	parser := hydrationGuardParser{
		inner: music.NewParser(),
		guards: map[string]func(music.Hydration) bool{
			folderFallback.Cases[0].Path: func(h music.Hydration) bool {
				return h.Album == "OK Computer" && h.AlbumArtist == "Radiohead" &&
					h.DiscNumber == 1 && h.TrackNumber == 1
			},
			extendedTags.Cases[0].Path: func(h music.Hydration) bool {
				return h.Composer == "Radiohead" && h.Lyrics == "lyrics" && h.BPMSet && h.BPM == 125
			},
			siblingLRC.Cases[0].Path: func(h music.Hydration) bool {
				return h.Lyrics == "sidecar lyrics" && h.Sources["lyrics"] == music.HydrationSourceSidecar
			},
			compilation.Cases[0].Path: compilationHydrationIsGrouped,
			compilation.Cases[1].Path: compilationHydrationIsGrouped,
			mbidGrouping.Cases[0].Path: func(h music.Hydration) bool {
				return h.ReleaseMBID == corpusRelease && h.ArtistMBID == corpusArtist
			},
		},
	}

	sdktest.RunMatchCorpus(t, parser, music.NewScorer(), []sdktest.MatchFamily{
		tagPoorRipFamily(),
		reissueYearFamily(),
		folderFallback,
		extendedTags,
		siblingLRC,
		compilation,
		mbidGrouping,
		classicalWorkMovementFamily(),
		variousArtistsCompilationFamily(),
		nonLatinMetadataFamily(),
		popularityTiebreakFamily(),
	})
}

// hydrationGuardParser keeps the corpus on the production parser/scorer while
// making hydration-only rules observable to the corpus. ParsedMedia cannot
// carry lyrics, compilation, grouping IDs, or folder album/artist fields, so a
// guard fails closed before delegating when the mapped rule output regresses.
type hydrationGuardParser struct {
	inner  sdk.FilenameParser
	guards map[string]func(music.Hydration) bool
}

func (p hydrationGuardParser) Parse(path string, probe sdk.ParseProbe) (sdk.ParsedMedia, bool) {
	if guard := p.guards[path]; guard != nil && !guard(music.MapHydration(probe.Tags, path)) {
		return sdk.ParsedMedia{}, false
	}
	return p.inner.Parse(path, probe)
}

func compilationHydrationIsGrouped(h music.Hydration) bool {
	return h.CompilationSet && h.Compilation && h.AlbumArtist == "Various Artists" && len(h.Credits) == 1
}

// TestHydrationRuleCorpus complements the parser/scorer corpus with the
// hydration and grouping inputs that ParsedMedia does not carry. Each family
// directly guards one tag/folder-fallback hydration rule, so deleting a
// mapper rule cannot leave an unrelated title-only match green.
func TestHydrationRuleCorpus(t *testing.T) {
	t.Run("folder-fallback", func(t *testing.T) {
		h := music.MapHydration(nil, "/music/Radiohead/OK Computer/CD1/01 - Airbag.flac")
		if h.Title != "Airbag" || h.Album != "OK Computer" || h.AlbumArtist != "Radiohead" || h.DiscNumber != 1 || h.TrackNumber != 1 {
			t.Fatalf("folder hydration = %+v", h)
		}
	})

	t.Run("extended-standard-tags", func(t *testing.T) {
		id3 := music.MapHydration(map[string]string{
			"TCOM": "Composer", "TCMP": "1", "TSOP": "Artist Sort", "TSOA": "Album Sort",
			"TSO2": "Album Artist Sort", "USLT": "Lyrics", "TBPM": "125", "POPM": "196/255",
			"COMM": "Comment", "MUSICBRAINZ_RELEASEGROUPID": corpusGroup,
		}, "/music/Artist/Album/01 - Track.mp3")
		if id3.Composer != "Composer" || !id3.Compilation || id3.ArtistSort != "Artist Sort" ||
			id3.AlbumSort != "Album Sort" || id3.AlbumArtistSort != "Album Artist Sort" ||
			id3.Lyrics != "Lyrics" || !id3.BPMSet || id3.BPM != 125 || !id3.RatingSet ||
			id3.Rating < 3.84 || id3.Rating > 3.85 || id3.Comment != "Comment" || id3.ReleaseGroupMBID != corpusGroup {
			t.Fatalf("ID3 hydration = %+v", id3)
		}

		vorbis := music.MapHydration(map[string]string{
			"COMPOSER": "Composer", "COMPILATION": "1", "ARTISTSORT": "Artist Sort",
			"ALBUMSORT": "Album Sort", "ALBUMARTISTSORT": "Album Artist Sort", "LYRICS": "Lyrics",
			"BPM": "126", "RATING": "4", "COMMENT": "Comment", "MUSICBRAINZ_RELEASEGROUPID": corpusGroup,
		}, "/music/Artist/Album/01 - Track.flac")
		if vorbis.Composer != "Composer" || !vorbis.Compilation || vorbis.ArtistSort != "Artist Sort" ||
			vorbis.AlbumSort != "Album Sort" || vorbis.AlbumArtistSort != "Album Artist Sort" ||
			vorbis.Lyrics != "Lyrics" || !vorbis.BPMSet || vorbis.BPM != 126 || !vorbis.RatingSet ||
			vorbis.Rating != 4 || vorbis.Comment != "Comment" || vorbis.ReleaseGroupMBID != corpusGroup {
			t.Fatalf("Vorbis hydration = %+v", vorbis)
		}

		mp4 := music.MapHydration(map[string]string{
			"©wrt": "Composer", "cpil": "1", "soar": "Artist Sort", "soal": "Album Sort",
			"soaa": "Album Artist Sort", "©lyr": "Lyrics", "tmpo": "127", "rtng": "5", "©cmt": "Comment",
		}, "/music/Artist/Album/01 - Track.m4a")
		if mp4.Composer != "Composer" || !mp4.Compilation || mp4.ArtistSort != "Artist Sort" ||
			mp4.AlbumSort != "Album Sort" || mp4.AlbumArtistSort != "Album Artist Sort" ||
			mp4.Lyrics != "Lyrics" || !mp4.BPMSet || mp4.BPM != 127 || mp4.RatingSet ||
			mp4.Rating != 0 || mp4.Comment != "Comment" {
			t.Fatalf("MP4 hydration = %+v", mp4)
		}
	})

	t.Run("lyrics-sidecar", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "01 - Airbag.flac")
		if err := os.WriteFile(filepath.Join(dir, "01 - Airbag.lrc"), []byte("sidecar lyrics"), 0o600); err != nil {
			t.Fatal(err)
		}
		h := music.MapHydration(nil, path)
		if h.Lyrics != "sidecar lyrics" || h.Sources["lyrics"] != music.HydrationSourceSidecar {
			t.Fatalf("sidecar hydration = %+v", h)
		}
	})

	t.Run("compilation-tag-grouping-input", func(t *testing.T) {
		albumIDs := map[string]bool{}
		trackArtists := map[string]bool{}
		for i, fixture := range []struct {
			artist      string
			compilation string
			albumArtist string
		}{
			{artist: "Artist One", compilation: "1"},
			{artist: "Artist Two", compilation: "1"},
			{artist: "Artist Three", albumArtist: "Various Artists"},
		} {
			h := music.MapHydration(map[string]string{
				"ALBUM": "Shared Compilation", "ARTIST": fixture.artist,
				"ALBUMARTIST": fixture.albumArtist, "COMPILATION": fixture.compilation,
				"MUSICBRAINZ_ALBUMID": corpusRelease,
			}, filepath.Join("/music/Compilations/Shared Compilation", string(rune('1'+i))+" - Track.flac"))
			if !h.CompilationSet || !h.Compilation || h.AlbumArtist != "Various Artists" || len(h.Credits) != 1 {
				t.Fatalf("compilation hydration %d = %+v", i, h)
			}
			albumIDs[h.ReleaseMBID] = true
			trackArtists[h.Credits[0].Artist] = true
		}
		if len(albumIDs) != 1 || !albumIDs[corpusRelease] || len(trackArtists) != 3 {
			t.Fatalf("compilation groups = %v, track artists = %v", albumIDs, trackArtists)
		}
	})

	t.Run("mbid-first-grouping-input", func(t *testing.T) {
		albumIDs := map[string]bool{}
		for _, fixture := range []struct{ album, releaseID string }{
			{album: "Same Album", releaseID: corpusRelease},
			{album: "Same Album", releaseID: corpusGroup},
			{album: "Alternate Spelling", releaseID: corpusRelease},
		} {
			h := music.MapHydration(map[string]string{
				"ALBUM": fixture.album, "ARTIST": "The Artist", "MUSICBRAINZ_ALBUMID": fixture.releaseID,
			}, "/music/The Artist/Album/01 - Track.flac")
			albumIDs[h.ReleaseMBID] = true
		}
		if len(albumIDs) != 2 || !albumIDs[corpusRelease] || !albumIDs[corpusGroup] {
			t.Fatalf("MBID-first album inputs = %v, want both release IDs", albumIDs)
		}

		artistIDs := map[string]bool{}
		for _, artist := range []string{"The Artist", "Artist, The"} {
			h := music.MapHydration(map[string]string{
				"ALBUM": "Album", "ARTIST": artist, "ALBUMARTIST": artist,
				"MUSICBRAINZ_ARTISTID": corpusArtist, "MUSICBRAINZ_ALBUMARTISTID": corpusRelease,
				"MUSICBRAINZ_RELEASEGROUPID": corpusGroup,
			}, "/music/Artist/Album/01 - Track.flac")
			if h.AlbumArtistMBID != corpusRelease || h.ReleaseGroupMBID != corpusGroup ||
				len(h.Credits) != 1 || h.Credits[0].MBID != corpusArtist {
				t.Fatalf("MBID hydration = %+v", h)
			}
			artistIDs[h.ArtistMBID] = true
		}
		if len(artistIDs) != 1 || !artistIDs[corpusArtist] {
			t.Fatalf("MBID-first artist inputs = %v, want %s", artistIDs, corpusArtist)
		}
	})
}

func folderFallbackFamily() sdktest.MatchFamily {
	return sdktest.MatchFamily{Name: "folder-fallback", Cases: []sdktest.MatchCase{{
		Name: "artist-album-disc-track-path", Path: "Radiohead/OK Computer/CD1/01 - Airbag.flac",
		Candidates: []sdk.Candidate{{ID: "airbag", Title: "Airbag"}}, WantID: "airbag",
	}}}
}

func extendedTagsFamily() sdktest.MatchFamily {
	return sdktest.MatchFamily{Name: "extended-standard-tags", Cases: []sdktest.MatchCase{{
		Name: "tagged-title-with-remaining-fields", Path: "unknown.flac", Probe: sdk.ParseProbe{Tags: map[string]string{
			"TITLE": "Airbag", "TCOM": "Radiohead", "USLT": "lyrics", "TBPM": "125",
		}}, Candidates: []sdk.Candidate{{ID: "airbag", Title: "Airbag"}}, WantID: "airbag",
	}}}
}

func siblingLRCFamily(path string) sdktest.MatchFamily {
	return sdktest.MatchFamily{Name: "sibling-lrc", Cases: []sdktest.MatchCase{{
		Name: "sidecar-lyrics-preserve-title-match", Path: path,
		Candidates: []sdk.Candidate{{ID: "airbag", Title: "Airbag"}}, WantID: "airbag",
	}}}
}

func compilationTagFamily() sdktest.MatchFamily {
	candidates := []sdk.Candidate{{ID: "track", Title: "Track"}}
	return sdktest.MatchFamily{Name: "compilation-tag-grouping", Cases: []sdktest.MatchCase{
		{
			Name: "compilation-flag-normalizes-album-artist", Path: "Compilations/Shared/01 - Track.flac",
			Probe: sdk.ParseProbe{Tags: map[string]string{
				"TITLE": "Track", "ALBUM": "Shared", "ARTIST": "Artist One", "COMPILATION": "1",
			}},
			Candidates: candidates, WantID: "track",
		},
		{
			Name: "various-artists-implies-compilation", Path: "Compilations/Shared/02 - Track.flac",
			Probe: sdk.ParseProbe{Tags: map[string]string{
				"TITLE": "Track", "ALBUM": "Shared", "ARTIST": "Artist Two", "ALBUMARTIST": "Various Artists",
			}},
			Candidates: candidates, WantID: "track",
		},
	}}
}

const (
	corpusArtist  = "11111111-1111-4111-8111-111111111111"
	corpusRelease = "22222222-2222-4222-8222-222222222222"
	corpusGroup   = "33333333-3333-4333-8333-333333333333"
)

func TestGenericTitleMissingCandidateYear(t *testing.T) {
	score := music.NewScorer().Score(sdk.Candidate{Title: "Intro"}, sdk.ParsedMedia{Title: "Intro", Year: 2001})
	if score >= music.AutoApplyThreshold {
		t.Fatalf("Intro without candidate year auto-matched: %v", score)
	}
}

func mbidGroupingFamily() sdktest.MatchFamily {
	return sdktest.MatchFamily{Name: "mbid-first-grouping-input", Cases: []sdktest.MatchCase{{
		Name: "release-and-artist-mbids-preserve-title-match", Path: "01.flac", Probe: sdk.ParseProbe{Tags: map[string]string{
			"TITLE": "Airbag", "MUSICBRAINZ_ALBUMID": corpusRelease, "MUSICBRAINZ_ARTISTID": corpusArtist,
		}}, Candidates: []sdk.Candidate{{ID: "airbag", Title: "Airbag"}}, WantID: "airbag",
	}}}
}

// tagPoorRipFamily covers the dominant tag-poor rip conventions — a bare
// leading track ordinal ("07 - Title") and a disc-track ordinal ("1-05
// Title") — resolving on the filename title alone with no embedded tags. A
// bare-ordinal file with no recoverable title text (e.g. "07.flac") must fail
// closed to unmatched rather than guess from a digit residue.
// reissueYearFamily pins recording identification against reissue-tagged
// files: candidates carry a recording's first-release-date, so ORIGINALDATE
// must win over a reissue DATE, and a later same-titled cover must not
// auto-apply over the original.
func reissueYearFamily() sdktest.MatchFamily {
	original := sdk.Candidate{ID: "original-1997", Title: "Airbag", Year: 1997}
	cover := sdk.Candidate{ID: "cover-2017", Title: "Airbag", Year: 2017}
	later := sdk.Candidate{ID: "cover-2020", Title: "Airbag", Year: 2020}
	return sdktest.MatchFamily{
		Name: "reissue-year",
		Cases: []sdktest.MatchCase{
			{Name: "originaldate-picks-original-over-reissue-year-cover", Path: "Reissue/01 - Airbag.flac",
				Probe: sdk.ParseProbe{Tags: map[string]string{
					"title": "Airbag", "date": "2017-06-23", "originaldate": "1997-05-21",
				}},
				Candidates: []sdk.Candidate{cover, original}, WantID: "original-1997",
				MinScore: music.AutoApplyThreshold - 0.01},
			// DATE-only reissue: the original ranks above the later cover
			// (0.745 vs 0.70) but neither is confirmed, so it fails closed.
			{Name: "date-only-reissue-original-does-not-auto-apply", Path: "Reissue/01 - Airbag.flac",
				Probe:      sdk.ParseProbe{Tags: map[string]string{"title": "Airbag", "date": "2017"}},
				Candidates: []sdk.Candidate{later, original}, WantID: "",
				MinScore: music.AutoApplyThreshold - 0.01},
		},
	}
}

func tagPoorRipFamily() sdktest.MatchFamily {
	candidates := []sdk.Candidate{
		{ID: "midnight-drive", Title: "Midnight Drive"},
		{ID: "unrelated", Title: "Sunset Boulevard"},
	}
	return sdktest.MatchFamily{
		Name: "tag-poor-rip",
		Cases: []sdktest.MatchCase{
			{Name: "bare-track-ordinal", Path: "07 - Midnight Drive.flac", Candidates: candidates, WantID: "midnight-drive"},
			{Name: "disc-track-ordinal", Path: "1-05 Midnight Drive.flac", Candidates: candidates, WantID: "midnight-drive"},
			{Name: "digits-only-no-title", Path: "07.flac", Candidates: candidates, WantID: ""},
			// CORE-2313: the "00" fallback title must not auto-apply even
			// against an equal candidate when no year corroborates it.
			{Name: "empty-residue-fallback-does-not-auto-apply", Path: "00 -.flac",
				Candidates: []sdk.Candidate{{ID: "zero", Title: "00"}}, WantID: "", MinScore: music.AutoApplyThreshold - 0.01},
			{Name: "spaced-empty-residue-fallback-does-not-auto-apply", Path: "00 - .flac",
				Candidates: []sdk.Candidate{{ID: "zero", Title: "00"}}, WantID: "", MinScore: music.AutoApplyThreshold - 0.01},
			// An ordinal-as-title stays non-distinctive even when an
			// album-level DATE tag supplies a matching year.
			{Name: "ordinal-title-with-date-tag-does-not-auto-apply", Path: "03 -.flac",
				Probe:      sdk.ParseProbe{Tags: map[string]string{"date": "2004"}},
				Candidates: []sdk.Candidate{{ID: "three", Title: "03", Year: 2004}}, WantID: "", MinScore: music.AutoApplyThreshold - 0.01},
			{Name: "parenthesised-year-title-does-not-auto-apply", Path: "01 - (1999).flac",
				Candidates: []sdk.Candidate{{ID: "y1999", Title: "1999"}}, WantID: "", MinScore: music.AutoApplyThreshold - 0.01},
		},
	}
}

// classicalWorkMovementFamily covers "Composer - Work - Movement" filenames
// (the parser has no
// dedicated Work/Movement structure — it resolves on the trailing movement
// text as a plain title). A movement title shared verbatim across two
// candidate movements (e.g. two symphonies both with an "Allegro") is a
// genuine ambiguity the corpus pins as unmatched, not a coin-flip guess.
func classicalWorkMovementFamily() sdktest.MatchFamily {
	return sdktest.MatchFamily{
		Name: "classical-work-movement",
		Cases: []sdktest.MatchCase{
			{
				Name: "composer-work-movement-resolves",
				Path: "Beethoven - Symphony No. 5 - II. Andante con moto.flac",
				Candidates: []sdk.Candidate{
					{ID: "sym5-andante", Title: "II. Andante con moto"},
					{ID: "sym5-allegro", Title: "I. Allegro con brio"},
				},
				WantID: "sym5-andante",
			},
			{
				Name: "shared-movement-name-is-unmatched",
				Path: "Beethoven - Symphony No. 5 - Allegro.flac",
				Candidates: []sdk.Candidate{
					{ID: "sym5-allegro", Title: "Allegro"},
					{ID: "sym9-allegro", Title: "Allegro"},
				},
				WantID: "",
			},
		},
	}
}

// variousArtistsCompilationFamily covers "Various Artists - NN - Artist -
// Title" compilation rips: the parser's last-" - "-segment rule carries the
// track title through the extra Various-Artists/Artist fields. A track title
// that two different artists' recordings share (a compilation staple, e.g.
// covers or re-releases) is an ambiguity the corpus pins as unmatched.
func variousArtistsCompilationFamily() sdktest.MatchFamily {
	return sdktest.MatchFamily{
		Name: "various-artists-compilation",
		Cases: []sdktest.MatchCase{
			{
				Name: "compilation-track-resolves",
				Path: "Various Artists - 03 - Owl City - Fireflies.mp3",
				Candidates: []sdk.Candidate{
					{ID: "fireflies-owlcity", Title: "Fireflies"},
					{ID: "other", Title: "Wildflower"},
				},
				WantID: "fireflies-owlcity",
			},
			{
				Name: "shared-track-title-is-unmatched",
				Path: "Various Artists - 03 - Artist Name - Fireflies.mp3",
				Candidates: []sdk.Candidate{
					{ID: "fireflies-a", Title: "Fireflies"},
					{ID: "fireflies-b", Title: "Fireflies"},
				},
				WantID: "",
			},
		},
	}
}

// nonLatinMetadataFamily covers CJK and Cyrillic titles in tag-poor rip
// filenames: title normalization is Unicode-letter-aware, so exact non-Latin
// titles resolve like any other script, and an unrelated non-Latin candidate
// does not.
func nonLatinMetadataFamily() sdktest.MatchFamily {
	return sdktest.MatchFamily{
		Name: "non-latin-metadata",
		Cases: []sdktest.MatchCase{
			{
				Name: "japanese-title-track-ordinal",
				Path: "07 - 環世界.flac",
				Candidates: []sdk.Candidate{
					{ID: "kanseikai", Title: "環世界"},
					{ID: "other-jp", Title: "世界の環"},
				},
				WantID: "kanseikai",
			},
			{
				Name: "cyrillic-title-disc-track-ordinal",
				Path: "1-05 Песня О Друге.mp3",
				Candidates: []sdk.Candidate{
					{ID: "pesnya-o-druge", Title: "Песня О Друге"},
					{ID: "other-ru", Title: "Дорога Домой"},
				},
				WantID: "pesnya-o-druge",
			},
			{
				Name: "no-matching-non-latin-candidate-is-unmatched",
				Path: "07 - 環世界.flac",
				Candidates: []sdk.Candidate{
					{ID: "other-jp", Title: "世界の環"},
				},
				WantID: "",
			},
		},
	}
}

// popularityTiebreakFamily covers Candidate.Popularity: the SDK harness's pickMatch only lets popularity break an *exact*
// score tie among candidates that already clear the floor, and only when the
// popularity signal itself is unique — it never promotes a lower-scoring or
// below-floor candidate. Two same-title-and-year candidates (a duplicate
// catalog entry) are the exact tie; a containment-only candidate is the
// lower-score control; a partial-overlap candidate below DefaultMatchThreshold
// (0.5) is the below-floor control.
func popularityTiebreakFamily() sdktest.MatchFamily {
	const path = "07 - Waking Hour 2015.flac"
	return sdktest.MatchFamily{
		Name: "popularity-tiebreak",
		Cases: []sdktest.MatchCase{
			// Exact score tie (same title, same year): the unique popularity
			// signal picks the canonical duplicate.
			{
				Name: "exact-tie-unique-popularity-wins",
				Path: path,
				Candidates: []sdk.Candidate{
					{ID: "waking-hour-dup", Title: "Waking Hour", Year: 2015, Popularity: 5},
					{ID: "waking-hour", Title: "Waking Hour", Year: 2015, Popularity: 250},
				},
				WantID: "waking-hour",
			},
			// Exact score tie with equal popularity: popularity never guesses,
			// so the genuine ambiguity still routes to unmatched.
			{
				Name: "exact-tie-equal-popularity-is-unmatched",
				Path: path,
				Candidates: []sdk.Candidate{
					{ID: "waking-hour-a", Title: "Waking Hour", Year: 2015, Popularity: 40},
					{ID: "waking-hour-b", Title: "Waking Hour", Year: 2015, Popularity: 40},
				},
				WantID: "",
			},
			// A lower-scoring candidate (containment title match, same year)
			// cannot out-rank the exact match no matter how much more popular
			// it is — popularity only breaks ties, it never promotes a score.
			{
				Name: "higher-popularity-lower-score-does-not-win",
				Path: path,
				Candidates: []sdk.Candidate{
					{ID: "waking-hour-exact", Title: "Waking Hour", Year: 2015, Popularity: 1},
					{ID: "waking-hour-live", Title: "Waking Hour (Live)", Year: 2015, Popularity: 999999},
				},
				WantID: "waking-hour-exact",
			},
			// A candidate scoring below the resolution floor stays unmatched
			// even with an enormous popularity value — popularity is never
			// eligibility, only a tiebreaker among candidates that already
			// clear the floor on their own merits.
			{
				Name: "below-floor-popularity-does-not-rescue",
				Path: path,
				Candidates: []sdk.Candidate{
					{ID: "waking-nightmare", Title: "Waking Nightmare", Popularity: 1000000},
				},
				WantID: "",
			},
		},
	}
}
