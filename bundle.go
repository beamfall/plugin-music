// Package music is the first-party Music Domain Plugin: a mostly
// declarative bundle — Entity Kinds, a home Layout, and enrichment scrapers —
// against the SDK's fixed vocabularies, plus the compiled
// migration-source importer hooks (Last.fm CSV / ListenBrainz JSON)
// that implement the sdk.Source seam. The engagement machinery it leans on
// (audio media class, no-resume, play counts, recently-played / most-played
// Source kinds) already lives in Core; this bundle only uses it.
package music

import (
	sdk "github.com/beamfall/plugin-sdk"
	"github.com/beamfall/plugin-sdk/scrobble"
)

// Bundle returns the Music plugin's declarative contribution.
//
// Entity model: a Track is Media
// (display label only) — title, album, track number, disc number, release
// date/year, and MusicBrainz recording/release IDs are Media fields, not a
// Kind. Artist is person-archetype, Album is an ordered container (children
// play in (disc, track) order — play-next semantics), Genre is a flat category.
//
// Relation model retargeted to Media (the hydration contract): track-level performance credits are the Artist `appears-on`
// relation pointed at the Track Media with a credited-as attribute; ordered
// Album membership is the one-cardinality `album-track` relation from Album to
// the Track Media (sort order = (disc, track)); genre classification is the
// `classifies` relation from Genre to the Track Media. `album-artist` stays a
// kind-to-kind Album→Artist relation (from the ALBUMARTIST tag).
func Bundle() sdk.Bundle {
	return sdk.Bundle{
		ID:             PluginID,
		Version:        "0.1.5",
		SDKFloor:       "0.7.1",
		SDKCeiling:     "0.7.1",
		PlayerSpecs:    playerSpecs(),
		FileManagement: fileManagementSpec(),
		Calendar: &sdk.CalendarSpec{
			Enabled:          true,
			DateFields:       []string{"release-date"},
			EntityDateFields: []string{"release-date"},
			GroupByContainer: true,
			ArtworkSlot:      "square",
			CardStyle:        "release",
			Label:            sdk.L("Releases"),
		},
		DisplayName: sdk.LocaleString{"en": "Music", "fr": "Musique"},
		// A Track is Media — display label only, never a schema
		// identifier.
		MediaLabel:   sdk.LocaleString{"en": "Track", "fr": "Piste"},
		MediaClasses: []string{"audio"},
		MediaSubtitle: []sdk.LocaleString{
			sdk.L("{album}"),
		},
		LockableMediaFields: []string{
			"title",
			"sortTitle",
			"summary",
			"year",
			"media.album",
			"media.composer",
			"media.compilation",
			"media.artist-sort",
			"media.album-sort",
			"media.album-artist-sort",
			"media.lyrics",
			"media.bpm",
			"media.rating",
			"media.comment",
			"media.track-number",
			"media.disc-number",
			"media.release-year",
			"media.release-date",
			"media.release-type",
			"media.work",
			"media.movement",
			"media.movement-number",
			"media.conductor",
			"media.disc-subtitle",
			"media.musicbrainz-recording-id",
			"media.musicbrainz-release-id",
			"media.musicbrainz-release-group-id",
		},
		FeatureEligibility: []string{
			sdk.FeatureAudioStation,
		},
		LibraryTypes: []sdk.LibraryTypeSpec{
			{
				ID:          "music",
				DisplayName: sdk.LocaleString{"en": "Music", "fr": "Musique"},
				Description: sdk.LocaleString{
					"en": "Albums and artists, with lyrics and radio.",
					"fr": "Albums et artistes, avec paroles et radio.",
				},
				Icon:  "note",
				Group: sdk.LibraryGroupLocal,
				Setup: sdk.LibrarySetupSpec{
					Kind:    sdk.LibrarySetupFolder,
					Folders: sdk.LibraryFolderRange{Min: 1},
					Fields: append([]sdk.LibrarySetupField{
						{
							Name:       "lastfm-api-key",
							Type:       sdk.SetupFieldSecret,
							Label:      sdk.LocaleString{"en": "Last.fm API key", "fr": "Clé d'API Last.fm"},
							Advanced:   true,
							Secret:     true,
							Credential: lastfmCredential("lastfm-api-key"),
							Description: sdk.LocaleString{
								"en": "Optional. Your own key from Last.fm enables scrobbling to Last.fm. Set it with the secret.",
								"fr": "Facultatif. Votre propre clé Last.fm active l'envoi des écoutes vers Last.fm. À saisir avec le secret.",
							},
						},
						{
							Name:       "lastfm-api-secret",
							Type:       sdk.SetupFieldSecret,
							Label:      sdk.LocaleString{"en": "Last.fm API secret", "fr": "Secret d'API Last.fm"},
							Advanced:   true,
							Secret:     true,
							Credential: lastfmCredential("lastfm-api-secret"),
							Description: sdk.LocaleString{
								"en": "Optional. The shared secret that goes with your key. Stored write-only; scrobbling to Last.fm stays off unless both are set.",
								"fr": "Facultatif. Le secret partagé associé à votre clé. Stocké en écriture seule ; l'envoi vers Last.fm reste désactivé sans les deux.",
							},
						},
					}, fanartTVCredentialFields()...),
				},
			},
		},
		// Track-level Media fields first-scope hydration writes. The plugin
		// declares every Media field hydration writes. `title` is the core built-in, so it needs no declaration
		// here; the rest are this plugin's data, never core vocabulary. Album
		// is the per-track album title (the Album entity carries its own
		// release-date/MBID for enrichment; these are the Track's copies from
		// embedded tags).
		MediaFields: []sdk.FieldSpec{
			// `class` is the media.class key the musicbrainz scraper's
			// ImpliedMediaFields writes; core's identify pipeline routes a
			// parsed Track to the searchable scraper implying its class.
			{Name: "class", Type: "text",
				Label: sdk.LocaleString{"en": "Class", "fr": "Classe"}},
			{Name: "album", Type: "text", Searchable: true,
				Label: sdk.LocaleString{"en": "Album", "fr": "Album"}},
			{Name: "composer", Type: "text", Searchable: true,
				Label: sdk.LocaleString{"en": "Composer", "fr": "Compositeur"}},
			{Name: "work", Type: "text", Searchable: true,
				Label: sdk.LocaleString{"en": "Work", "fr": "Œuvre"}},
			{Name: "movement", Type: "text", Searchable: true,
				Label: sdk.LocaleString{"en": "Movement", "fr": "Mouvement"}},
			{Name: "movement-number", Type: "number", Sortable: true,
				Label: sdk.LocaleString{"en": "Movement Number", "fr": "Numéro de mouvement"}},
			{Name: "conductor", Type: "text", Searchable: true,
				Label: sdk.LocaleString{"en": "Conductor", "fr": "Chef d'orchestre"}},
			{Name: "disc-subtitle", Type: "text",
				Label: sdk.LocaleString{"en": "Disc Subtitle", "fr": "Sous-titre du disque"}},
			{Name: "compilation", Type: "flag", Filterable: true,
				Label: sdk.LocaleString{"en": "Compilation", "fr": "Compilation"}},
			{Name: "artist-sort", Type: "text",
				Label: sdk.LocaleString{"en": "Artist Sort", "fr": "Tri de l’artiste"}},
			{Name: "album-sort", Type: "text",
				Label: sdk.LocaleString{"en": "Album Sort", "fr": "Tri de l’album"}},
			{Name: "album-artist-sort", Type: "text",
				Label: sdk.LocaleString{"en": "Album Artist Sort", "fr": "Tri de l’artiste de l’album"}},
			{Name: "lyrics", Type: "text",
				Label: sdk.LocaleString{"en": "Lyrics", "fr": "Paroles"}},
			{Name: "bpm", Type: "number", Sortable: true,
				Label: sdk.LocaleString{"en": "BPM", "fr": "BPM"}},
			{Name: "rating", Type: "number", Sortable: true,
				Label: sdk.LocaleString{"en": "Rating", "fr": "Note"}},
			{Name: "comment", Type: "text",
				Label: sdk.LocaleString{"en": "Comment", "fr": "Commentaire"}},
			{Name: "track-number", Type: "number", Sortable: true,
				Label: sdk.LocaleString{"en": "Track Number", "fr": "Numéro de piste"}},
			{Name: "disc-number", Type: "number", Sortable: true,
				Label: sdk.LocaleString{"en": "Disc Number", "fr": "Numéro de disque"}},
			{Name: "release-year", Type: "number", Sortable: true,
				Label: sdk.LocaleString{"en": "Year", "fr": "Année"}},
			{Name: "release-date", Type: "date", Sortable: true,
				Label: sdk.LocaleString{"en": "Release Date", "fr": "Date de sortie"}},
			{Name: "musicbrainz-recording-id", Type: "text",
				Label: sdk.LocaleString{"en": "MusicBrainz Recording ID", "fr": "Identifiant d'enregistrement MusicBrainz"}},
			{Name: "musicbrainz-release-id", Type: "text",
				Label: sdk.LocaleString{"en": "MusicBrainz Release ID", "fr": "Identifiant de parution MusicBrainz"}},
			{Name: "musicbrainz-release-group-id", Type: "text",
				Label: sdk.LocaleString{"en": "MusicBrainz Release Group ID", "fr": "Identifiant de groupe de parution MusicBrainz"}},
			// Hydration-version marker: set absent-only when a
			// track's tags are hydrated, so a future backfill pass can find
			// stable files imported before hydration shipped (the scan fast path
			// skips re-probing, so unchanged files are not re-hydrated). Declared
			// so the bundle-validated write path persists it rather than dropping
			// it as an unknown field. The name is HydratedField (same package),
			// the single source of truth for the marker the hydration seam writes
			// and backfill queries.
			{Name: HydratedField, Type: "flag",
				Label: sdk.LocaleString{"en": "Hydrated", "fr": "Hydraté"}},
			// The content fingerprint hydration was keyed on (HydratedFingerprintField,
			// same package). A rescan compares it with the file's current fingerprint
			// through DecideHydrationWrite: moved → re-hydrate tag-sourced values
			// under field locks; same → no write. Declared so the write path
			// persists it rather than dropping it as an unknown field.
			{Name: HydratedFingerprintField, Type: "text",
				Label: sdk.LocaleString{"en": "Hydrated From", "fr": "Hydraté depuis"}},
			// Standalone tag written by core hydration; read-time album grouping.
			{Name: ReleaseTypeField, Type: "text",
				Label: sdk.LocaleString{"en": "Release Type", "fr": "Type de parution"}},
			{Name: "replaygain-track-gain", Type: "number",
				Label: sdk.LocaleString{"en": "ReplayGain Track Gain", "fr": "Gain de piste ReplayGain"}},
			{Name: "replaygain-album-gain", Type: "number",
				Label: sdk.LocaleString{"en": "ReplayGain Album Gain", "fr": "Gain d'album ReplayGain"}},
			{Name: "replaygain-track-peak", Type: "number",
				Label: sdk.LocaleString{"en": "ReplayGain Track Peak", "fr": "Pic de piste ReplayGain"}},
			{Name: "replaygain-album-peak", Type: "number",
				Label: sdk.LocaleString{"en": "ReplayGain Album Peak", "fr": "Pic d'album ReplayGain"}},
		},
		LockableMediaFields: []string{
			"title",
			"sortTitle",
			"summary",
			"year",
			"media.album",
			"media.composer",
			"media.compilation",
			"media.artist-sort",
			"media.album-sort",
			"media.album-artist-sort",
			"media.lyrics",
			"media.bpm",
			"media.rating",
			"media.comment",
			"media.track-number",
			"media.disc-number",
			"media.release-year",
			"media.release-date",
			"media.musicbrainz-recording-id",
			"media.musicbrainz-release-id",
			"media.musicbrainz-release-group-id",
			sdk.MediaFieldKeyPrefix + ReleaseTypeField,
		},
		EntityKinds: []sdk.EntityKind{
			{
				Name:               "artist",
				FullTextSearchable: true,
				DisplayName:        sdk.LocaleString{"en": "Artist", "fr": "Artiste"},
				PluralDisplayName:  sdk.LocaleString{"en": "Artists", "fr": "Artistes"},
				Archetype:          "person",
				Fields: []sdk.FieldSpec{
					{Name: "sort-name", Type: "text",
						Label: sdk.LocaleString{"en": "Sort Name", "fr": "Nom de tri"}},
					// Embedded MusicBrainz IDs (Picard) arrive as Parse
					// Hints; stored here so enrichment
					// lookups can key on them.
					{Name: "musicbrainz-id", Type: "text",
						Label: sdk.LocaleString{"en": "MusicBrainz ID", "fr": "Identifiant MusicBrainz"}},
					{Name: "biography", Type: "text",
						Label: sdk.LocaleString{"en": "Biography", "fr": "Biographie"}},
					{Name: "country", Type: "text",
						Label: sdk.LocaleString{"en": "Country", "fr": "Pays"}},
				},
				Relations: []sdk.RelationSpec{
					// Track-level performance credits, retargeted to the Track
					// Media. Multi-valued
					// track-artist tags become multiple relations, taken
					// literally — no "feat." string-splitting.
					{Name: "appears-on", ToKind: sdk.MediaKindName, Attributes: []string{"credited-as"}},
					// The artists credited on the release a Track was assigned
					// from (CORE-3132). Kept apart from appears-on so a
					// compilation's "Various Artists" credit never reads as a
					// performance credit; the album links to them as
					// album-artist.
					{Name: ReleaseArtistRelation, ToKind: sdk.MediaKindName},
				},
			},
			{
				Name:               "album",
				FullTextSearchable: true,
				DisplayName:        sdk.LocaleString{"en": "Album", "fr": "Album"},
				PluralDisplayName:  sdk.LocaleString{"en": "Albums", "fr": "Albums"},
				Archetype:          "container",
				// Album children carry a defined play order — (disc,
				// track) — so play-next walks the album.
				// Disc number is a sort field, not structure: no Disc
				// entity, no Parts.
				OrderedChildren: true,
				Fields: []sdk.FieldSpec{
					{Name: "sort-name", Type: "text",
						Label: sdk.LocaleString{"en": "Sort Name", "fr": "Nom de tri"}},
					{Name: "release-date", Type: "date",
						Label: sdk.LocaleString{"en": "Release Date", "fr": "Date de sortie"}},
					{Name: "musicbrainz-release-id", Type: "text",
						Label: sdk.LocaleString{"en": "MusicBrainz Release ID", "fr": "Identifiant de parution MusicBrainz"}},
					{Name: "musicbrainz-release-group-id", Type: "text",
						Label: sdk.LocaleString{"en": "MusicBrainz Release Group ID", "fr": "Identifiant de groupe de parution MusicBrainz"}},
					{Name: "compilation", Type: "flag",
						Label: sdk.LocaleString{"en": "Compilation", "fr": "Compilation"}},
					// Release type group (album, ep, single, live, …):
					// ReleaseTypeField, values from ReleaseTypeGroups.
					{Name: ReleaseTypeField, Type: "text", Filterable: true,
						Label: sdk.LocaleString{"en": "Release Type", "fr": "Type de parution"}},
				},
				Relations: []sdk.RelationSpec{
					// Ordered Album membership, retargeted to the Track Media
					// Media. One-cardinality: a
					// Track belongs to at most one Album for this relation; the
					// relation row's sort order is (disc, track). This is the
					// Album→Track edge the play queue walks.
					{Name: "album-track", ToKind: sdk.MediaKindName, Cardinality: "one"},
					// From ALBUMARTIST or the compilation/path fallback.
					// "Various Artists" remains an ordinary Artist entity.
					{Name: "album-artist", ToKind: "artist"},
				},
			},
			{
				// Flat — hierarchical genres are a taxonomy tar pit.
				Name:              "genre",
				DisplayName:       sdk.LocaleString{"en": "Genre", "fr": "Genre"},
				PluralDisplayName: sdk.LocaleString{"en": "Genres", "fr": "Genres"},
				Archetype:         "category",
				Relations: []sdk.RelationSpec{
					// Genre classification, retargeted to the Track Media
					// Media. A Genre classifies many Tracks; a Track
					// may carry several genres.
					{Name: "classifies", ToKind: sdk.MediaKindName},
					// Genres sourced from the Track's album release group
					// (CORE-2884). Kept apart from tag genres so a rescan
					// and an enrichment pass replace only their own rows.
					{Name: AlbumGenreRelation, ToKind: sdk.MediaKindName},
				},
			},
		},
		// Home Layout: leads with the engagement-backed
		// Sources built for this plugin. Deliberately no continue-watching
		// Section — audio Media never resumes.
		// Section titles ship the full locale-map form: en + fr at
		// launch, with more locales to follow.
		Layouts: []sdk.LayoutSpec{{ID: "home", Role: "browse", Sections: []sdk.SectionSpec{
			{ID: "recently-played", Kind: "shelf",
				Title:       sdk.LocaleString{"en": "Recently Played", "fr": "Écoutés récemment"},
				ArtworkSlot: "poster", Source: sdk.SourceSpec{Kind: "recently-played"}},
			{ID: "most-played", Kind: "shelf",
				Title:       sdk.LocaleString{"en": "Most Played", "fr": "Les plus écoutés"},
				ArtworkSlot: "poster", Source: sdk.SourceSpec{Kind: "most-played"}},
			{ID: "recently-added", Kind: "shelf",
				Title:       sdk.LocaleString{"en": "Recently Added", "fr": "Ajouts récents"},
				ArtworkSlot: "poster", Source: sdk.SourceSpec{Kind: "recently-added"}},
			// Artist and Album browse: entity-items lists the declared Entity
			// Kind's members; each opens its detail Layout below. Albums close
			// the page as a grid, so the home shows many albums, and it is the
			// only Section reading that Source: an Albums shelf above it would
			// repeat the same albums. The home declares no all-items grid of
			// Tracks (CORE-3347, as Film/TV did in CORE-3066); every Track stays
			// reachable through Core's Library tab.
			{ID: "artists", Kind: "shelf",
				Title:       sdk.LocaleString{"en": "Artists", "fr": "Artistes"},
				ArtworkSlot: "poster", Source: sdk.SourceSpec{Kind: "entity-items", EntityKind: "artist"}},
			{ID: "albums", Kind: "grid",
				Title:       sdk.LocaleString{"en": "Albums", "fr": "Albums"},
				ArtworkSlot: "poster", Source: sdk.SourceSpec{Kind: "entity-items", EntityKind: "album"}},
		}},
			// Album and Artist pages list the entity's Tracks.
			{ID: "album-detail", Role: "detail", EntityKind: "album", Sections: []sdk.SectionSpec{
				{ID: "album-tracks", Kind: "list",
					Title:       sdk.LocaleString{"en": "Tracks", "fr": "Pistes"},
					ArtworkSlot: "poster", Source: sdk.SourceSpec{Kind: "entity-media"}},
			}},
			// Keep Albums on the home grid: entity-items ignores the detail entity ID.
			{ID: "artist-detail", Role: "detail", EntityKind: "artist", Sections: []sdk.SectionSpec{
				{ID: "artist-tracks", Kind: "list",
					Title:       sdk.LocaleString{"en": "Tracks", "fr": "Pistes"},
					ArtworkSlot: "poster", Source: sdk.SourceSpec{Kind: "entity-media"}},
			}},
		},
		HomeRows: []sdk.HomeRowSpec{
			{
				Suggested: true,
				SectionSpec: sdk.SectionSpec{
					ID:          "recently-played",
					Kind:        "shelf",
					Title:       sdk.LocaleString{"en": "Recently Played", "fr": "Écoutés récemment"},
					ArtworkSlot: "poster",
					Source:      sdk.SourceSpec{Kind: "recently-played"},
				},
			},
			{
				Suggested: true,
				SectionSpec: sdk.SectionSpec{
					ID:          "recently-added",
					Kind:        "shelf",
					Title:       sdk.LocaleString{"en": "Recently Added", "fr": "Ajouts récents"},
					ArtworkSlot: "poster",
					Source:      sdk.SourceSpec{Kind: "recently-added"},
				},
			},
			{
				SectionSpec: sdk.SectionSpec{
					ID:          "most-played",
					Kind:        "shelf",
					Title:       sdk.LocaleString{"en": "Most Played", "fr": "Les plus écoutés"},
					ArtworkSlot: "poster",
					Source:      sdk.SourceSpec{Kind: "most-played"},
				},
			},
			{
				SectionSpec: sdk.SectionSpec{
					ID:          "albums",
					Kind:        "grid",
					Title:       sdk.LocaleString{"en": "Albums", "fr": "Albums"},
					ArtworkSlot: "poster",
					Source:      sdk.SourceSpec{Kind: "entity-items", EntityKind: "album"},
				},
			},
		},
		// Migration Wizard importers. The Music plugin's
		// launch-scope source is a Last.fm scrobble CSV export: play history
		// (counts + last-played) under the watch-state engagement category,
		// supplied as an exported file, strictly additive on re-run. The
		// compiled parser + scrobble match/apply live in this module's
		// importsources.go / import_lastfm.go / import_listenbrainz.go (they
		// implement the sdk.Source seam); this spec is the declarative
		// half.
		// Scrobble-import match relations: the bare relation
		// slugs core/migrate reads to confirm an imported play's artist/album,
		// supplied as plugin data so core hardcodes no music relation name.
		// Artist confirmation uses `appears-on` (Artist→Track Media); album
		// tie-break uses `album-track` (Album→Track Media, the album kind's only
		// Media-targeted edge — `album-artist` is Album→Artist, not reachable
		// from a Media-keyed lookup, so it is not listed here).
		ScrobbleMatch: &sdk.ScrobbleMatchSpec{
			ArtistConfirm: []string{"appears-on"},
			AlbumTieBreak: []string{"album-track"},
		},
		// Music Tracks are standalone scrobble targets: every play addresses the
		// Track Media itself, never an indexed child inside a larger work. This
		// explicit declaration keeps Core free of a Music-specific default.
		ScrobbleTarget: &sdk.ScrobbleTargetSpec{
			Default: scrobble.TargetStandalone,
		},
		Importers: []sdk.ImporterSpec{
			{
				ID:          LastfmImporterID,
				DisplayName: sdk.LocaleString{"en": "Last.fm scrobbles", "fr": "Écoutes Last.fm"},
				Categories:  []string{sdk.CategoryWatchState},
				Input:       "export-file",
				Conflict:    "additive",
			},
			{
				ID:          ListenBrainzImporterID,
				DisplayName: sdk.LocaleString{"en": "ListenBrainz listens", "fr": "Écoutes ListenBrainz"},
				Categories:  []string{sdk.CategoryWatchState},
				Input:       "export-file",
				Conflict:    "additive",
			},
			{
				ID:          NavidromeImporterID,
				DisplayName: sdk.LocaleString{"en": "Navidrome playlists & plays", "fr": "Playlists et écoutes Navidrome"},
				Categories:  []string{sdk.CategoryCollections, sdk.CategoryWatchState},
				Input:       "export-file",
				Conflict:    "additive",
			},
			{
				ID:          LocalM3UImporterID,
				DisplayName: sdk.LocaleString{"en": "Local M3U playlist", "fr": "Liste de lecture M3U locale"},
				Categories:  []string{sdk.CategoryCollections},
				Input:       "export-file",
				Conflict:    "additive",
			},
		},
		Scrapers: []sdk.ScraperSpec{
			{
				ID:          "musicbrainz",
				DisplayName: sdk.L("MusicBrainz"),
				Kind:        "http-json",
				Endpoint:    "https://musicbrainz.org/ws/2",
				// No API key — AuthRef stays empty. Etiquette
				// instead of auth: MusicBrainz requires a meaningful
				// User-Agent identifying the app + contact (the engine
				// sends one on every request), and throttles anonymous
				// clients to ~1 request/second — declared below with a
				// little headroom.
				AuthRef:              "",
				MinRequestIntervalMS: 1100,
				// Track identification (CORE-2312). A parsed Track is
				// class `audio`; core selects the searchable scraper whose
				// implied media.class matches, so this declaration is what
				// routes Tracks here at all.
				ImpliedMediaFields: map[string]string{"media.class": "audio"},
				// Recording search, never release search: a release is an
				// album, and applying one would write the album's title onto
				// the Track. GET /recording?query=… returns {"recordings":
				// [{id, title, first-release-date, disambiguation}, …]}.
				// The parsed title is {query}; the parser's search hints
				// (CORE-2333, search_hints.go) append Lucene clauses for the
				// tagged recording MBID, artist and album. Each hint is
				// optional and empty when untagged, which keeps the
				// title-only search.
				SearchTemplate:  "/recording?query=({query.lucene}){hint.recording_clause}{hint.artist_clause}{hint.album_clause}&fmt=json",
				CandidatesPath:  "recordings",
				CandidateIDPath: "id",
				// Recording lookup by MBID, with artist credits, releases
				// and genres inlined. Enrichment-only: the library is fully
				// browsable from embedded tags alone.
				LookupTemplate: "/recording/{id}?fmt=json&inc=artist-credits+releases+genres",
				FieldMap: map[string]string{
					// Real MusicBrainz recording-lookup JSON paths.
					"title": "title",
					// MusicBrainz returns a full (sometimes partial)
					// YYYY-MM-DD date; the transform derives the year.
					"year":    "first-release-date",
					"summary": "disambiguation",
				},
				Transforms: map[string]string{"year": "year-from-date"},
				// SearchFieldMap makes the search-candidate mapping explicit.
				// /recording?query=… returns the same top-level keys as the
				// lookup document, so the paths are identical — declared here
				// so each template's effective map is auditable without
				// cross-referencing FieldMap.
				SearchFieldMap: map[string]string{
					"title":   "title",
					"year":    "first-release-date",
					"summary": "disambiguation",
				},
				// EntityMaps extract artist-credit entries from the recording
				// lookup document and hydrate them as Artist entities in the
				// Media's Library, linked to the identified Track Media via the
				// artist kind's appears-on relation.
				//
				// MusicBrainz recording lookup with ?inc=artist-credits returns:
				//   "artist-credit": [
				//     {"name": "<credited-as>",
				//      "artist": {"id": "<mbid>", "name": "<canonical>",
				//                 "sort-name": "<sort>"}, "joinphrase": ""},
				//     …
				//   ]
				// NamePath resolves the canonical name (artist.name); sort-name
				// and musicbrainz-id are Entity fields this Kind declares.
				// RelationAttributeMap captures the element-root "name" field
				// as the "credited-as" attribute on the appears-on relation.
				EntityMaps: []sdk.EntityMap{
					{
						Kind:     "artist",
						Relation: "appears-on",
						Path:     "artist-credit",
						NamePath: "artist.name",
						FieldMap: map[string]string{
							"musicbrainz-id": "artist.id",
							"sort-name":      "artist.sort-name",
						},
						RelationAttributeMap: map[string]string{
							"credited-as": "name",
						},
					},
				},
				// MusicBrainz serves no images itself. A recording carries
				// its releases (inc=releases on lookup; inline on search
				// results), so the first release's MBID renders into Cover
				// Art Archive front-cover URLs for the Track.
				ArtworkMap: map[string]string{
					"poster": "releases.0.id",
					"thumb":  "releases.0.id",
				},
				ArtworkURLTemplates: map[string]string{
					"poster": "https://coverartarchive.org/release/{value}/front",
					"thumb":  "https://coverartarchive.org/release/{value}/front-500",
				},
			},
			musicBrainzArtistScraper(),
			{
				ID:                   "cover-art-archive",
				DisplayName:          sdk.L("Cover Art Archive"),
				Kind:                 "http-json",
				Endpoint:             "https://coverartarchive.org",
				MinRequestIntervalMS: 1100,
				// Keyed on release MBIDs (not the recording MBIDs the
				// musicbrainz scraper identifies); no auth, same
				// please-send-a-User-Agent etiquette.
				AuthRef:        "",
				LookupTemplate: "/release/{id}",
				ArtworkMap: map[string]string{
					// Front cover of the release — gated on front == true.
					"poster": "images[front=true].image",
					// 500px thumbnail for shelf/grid cards.
					"thumb": "images[front=true].thumbnails.500",
				},
			},
			fanartTVArtistScraper(),
		},
	}
}

// lastfmCredential declares one Last.fm API credential as an optional,
// server-scoped setup credential: each operator signs up for their own key,
// and skipping it leaves Last.fm scrobbling off.
func lastfmCredential(ref string) *sdk.SetupCredential {
	return &sdk.SetupCredential{
		Ref:         ref,
		Scope:       sdk.CredentialScopeServer,
		SignupURL:   "https://www.last.fm/api/account/create",
		SignupLabel: sdk.LocaleString{"en": "Get a Last.fm API key", "fr": "Obtenir une clé d'API Last.fm"},
		Degraded:    sdk.LocaleString{"en": "No Last.fm scrobble", "fr": "Pas d'envoi des écoutes vers Last.fm"},
	}
}
