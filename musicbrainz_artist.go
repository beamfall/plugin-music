package music

import sdk "github.com/beamfall/plugin-sdk"

// MusicBrainzArtistScraperID is the release-aware Assign source (CORE-3132):
// the operator picks artist › release › track, and applying the track files it
// under that release rather than the recording lookup's first release.
const MusicBrainzArtistScraperID = "musicbrainz-artist"

// ReleaseArtistRelation links the artists credited on the chosen release to
// the Track, so the album map can name them as its album-artist.
const ReleaseArtistRelation = "release-artist"

// musicBrainzTrackPath addresses the chosen track inside a release lookup: the
// disc at position {sequence}, then the track at position {index}, the
// ordinals the track row carried.
const musicBrainzTrackPath = "media[position={sequence}].tracks[position={index}]"

// Artist assignment looks up one release object, unlike recording lookup's
// releases array. Its ID remains usable for grouping even without artwork.
const releaseWithFront = "$[cover-art-archive.front=true].id"

// musicBrainzArtistScraper declares the manual-only artist › release › track
// scraper. Its LookupTemplate names {parent}, the release row the operator
// chose, so the host never auto-identifies with it; it sits after
// "musicbrainz" so that scraper stays the default Assign source.
func musicBrainzArtistScraper() sdk.ScraperSpec {
	return sdk.ScraperSpec{
		ID:          MusicBrainzArtistScraperID,
		DisplayName: sdk.L("MusicBrainz (artist › release › track)"),
		Kind:        "http-json",
		// Same service and etiquette as the musicbrainz scraper: no key,
		// the engine's User-Agent, about one request a second.
		Endpoint:             "https://musicbrainz.org/ws/2",
		AuthRef:              "",
		MinRequestIntervalMS: 1100,
		ImpliedMediaFields:   map[string]string{"media.class": "audio"},
		// GET /artist?query=… returns {"artists": [{id, name,
		// disambiguation, …}]}.
		SearchTemplate:  "/artist?query={query.lucene}&fmt=json",
		CandidatesPath:  "artists",
		CandidateIDPath: "id",
		SearchFieldMap: map[string]string{
			"title":   "name",
			"summary": "disambiguation",
		},
		Children: []sdk.ChildListing{
			{
				// Browse the artist's releases. Country, first-disc
				// format, release type and the release's own
				// disambiguation tell alike pressings apart.
				Level:        "release",
				ListTemplate: "/release?artist={id}&status=official&inc=release-groups+media&limit=100&offset={offset}&fmt=json",
				PageSize:     100,
				ItemsPath:    "releases",
				Key:          "id",
				Label:        "title",
				Year:         "date",
				Detail:       []string{"country", "media.0.format", "release-group.primary-type", "disambiguation"},
				MaxItems:     500,
			},
			{
				// The chosen release's tracks, flattened disc by disc:
				// the disc position is each row's sequence and the
				// track position its index.
				Level:         "track",
				ListTemplate:  "/release/{parent}?inc=recordings&fmt=json",
				GroupsPath:    "media",
				GroupSequence: "position",
				ItemsPath:     "tracks",
				Key:           "recording.id",
				Label:         "title",
				Index:         "position",
				MaxItems:      500,
			},
		},
		// The chosen release, with track and release artist credits and
		// its release group. FieldMap picks one track by its ordinals.
		LookupTemplate: "/release/{parent}?inc=recordings+artist-credits+release-groups&fmt=json",
		FieldMap: map[string]string{
			"title":                              musicBrainzTrackPath + ".title",
			"summary":                            musicBrainzTrackPath + ".recording.disambiguation",
			"year":                               "date",
			"media.album":                        "title",
			"media.disc-number":                  "media[position={sequence}].position",
			"media.track-number":                 musicBrainzTrackPath + ".position",
			"media.release-year":                 "date",
			"media.musicbrainz-recording-id":     musicBrainzTrackPath + ".recording.id",
			"media.musicbrainz-release-id":       "id",
			"media.musicbrainz-release-group-id": "release-group.id",
		},
		Transforms: map[string]string{
			"year":               "year-from-date",
			"media.release-year": "year-from-date",
		},
		EntityMaps: []sdk.EntityMap{
			{
				// The chosen track's performers.
				Kind:     "artist",
				Relation: "appears-on",
				Path:     musicBrainzTrackPath + ".artist-credit",
				NamePath: "artist.name",
				FieldMap: map[string]string{
					"musicbrainz-id": "artist.id",
					"sort-name":      "artist.sort-name",
				},
				RelationAttributeMap: map[string]string{
					"credited-as": "name",
				},
			},
			{
				// The release's credited artists ("Various Artists" on a
				// compilation).
				Kind:     "artist",
				Relation: ReleaseArtistRelation,
				Path:     "artist-credit",
				NamePath: "artist.name",
				FieldMap: map[string]string{
					"musicbrainz-id": "artist.id",
					"sort-name":      "artist.sort-name",
				},
			},
			{
				// The release itself is the Track's album, linked to the
				// release artists above.
				Kind:     "album",
				Relation: "album-track",
				Path:     "$",
				NamePath: "title",
				FieldMap: map[string]string{
					"musicbrainz-release-id":       "id",
					"musicbrainz-release-group-id": "release-group.id",
				},
				ArtworkPath:        releaseWithFront,
				ArtworkURLTemplate: "https://coverartarchive.org/release/{value}/front",
				KindRelations:      map[string]string{"album-artist": ReleaseArtistRelation},
			},
		},
		ArtworkMap: map[string]string{
			"poster": releaseWithFront,
			"thumb":  releaseWithFront,
		},
		ArtworkURLTemplates: map[string]string{
			"poster": "https://coverartarchive.org/release/{value}/front",
			"thumb":  "https://coverartarchive.org/release/{value}/front-500",
		},
	}
}
