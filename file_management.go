package music

import sdk "github.com/beamfall/plugin-sdk"

func fileManagementSpec() *sdk.FileManagementSpec {
	return &sdk.FileManagementSpec{
		StorageBacked:  true,
		FolderUnitMode: "container-dir",
		Presets: []sdk.NamingPresetSpec{
			{
				ID:          "standard-album",
				DisplayName: sdk.LocaleString{"en": "Standard Album", "fr": "Album standard"},
				MediaClass:  "audio",
				Template:    "{rel.release-artist.title}/{media.album}[ ({media.release-year})]/{media.track-number|pad:2} - {title}.{ext}",
				Default:     true,
			},
			{
				ID:          "multi-disc-subfolder",
				DisplayName: sdk.LocaleString{"en": "Multi-Disc Subfolder", "fr": "Sous-dossier multi-disques"},
				MediaClass:  "audio",
				Template:    "{rel.release-artist.title}/{media.album}[ ({media.release-year})]/[Disc {media.disc-number}/]{media.track-number|pad:2} - {title}.{ext}",
			},
			{
				ID:          "compilation",
				DisplayName: sdk.LocaleString{"en": "Compilation", "fr": "Compilation"},
				MediaClass:  "audio",
				Template:    "Various Artists/{media.album}[ ({media.release-year})]/[Disc {media.disc-number}/]{media.track-number|pad:2} - {rel.appears-on.title} - {title}.{ext}",
			},
			{
				ID:          "singles",
				DisplayName: sdk.LocaleString{"en": "Singles", "fr": "Singles"},
				MediaClass:  "audio",
				Template:    "{rel.appears-on.title}/Singles/{title}[ ({media.release-year})].{ext}",
			},
		},
		CompanionSidecars: []sdk.CompanionSidecarSpec{
			{
				Kind:            "lyrics",
				MatchMode:       "stem-exact",
				Extensions:      []string{"lrc"},
				RenameWithMedia: true,
			},
			{
				Kind:      "artwork",
				MatchMode: "folder-fixed",
				FixedNames: []string{
					"cover.jpg", "cover.jpeg", "cover.png", "cover.webp",
					"folder.jpg", "folder.jpeg", "folder.png", "folder.webp",
					"front.jpg", "front.jpeg", "front.png", "front.webp",
					"back.jpg", "back.jpeg", "back.png", "back.webp",
				},
			},
			{
				Kind:         "auxiliary",
				MatchMode:    "stem-exact",
				Extensions:   []string{"cue", "m3u", "m3u8"},
				RewritePaths: true,
			},
			{
				Kind:       "auxiliary",
				MatchMode:  "stem-exact",
				Extensions: []string{"log", "accurip", "pdf"},
			},
		},
		TagWriteback: &sdk.TagWritebackSpec{
			Formats:          []string{"id3v2", "vorbis", "mp4", "lrc-sidecar"},
			EmbedArtworkSlot: "square",
			FieldMappings: []sdk.TagFieldMappingSpec{
				{
					Source:     "title",
					FormatKeys: map[string]string{"id3v2": "TIT2", "vorbis": "TITLE", "mp4": "©nam"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "rel.appears-on.title",
					FormatKeys: map[string]string{"id3v2": "TPE1", "vorbis": "ARTIST", "mp4": "©ART"},
					MultiValue: "repeat",
					Writable:   true,
				},
				{
					Source:     "rel.release-artist.title",
					FormatKeys: map[string]string{"id3v2": "TPE2", "vorbis": "ALBUMARTIST", "mp4": "aART"},
					MultiValue: "repeat",
					Writable:   true,
				},
				{
					Source:     "media.album",
					FormatKeys: map[string]string{"id3v2": "TALB", "vorbis": "ALBUM", "mp4": "©alb"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.composer",
					FormatKeys: map[string]string{"id3v2": "TCOM", "vorbis": "COMPOSER", "mp4": "©wrt"},
					MultiValue: "repeat",
					Writable:   true,
				},
				{
					Source:     "media.compilation",
					FormatKeys: map[string]string{"id3v2": "TCMP", "vorbis": "COMPILATION", "mp4": "cpil"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.artist-sort",
					FormatKeys: map[string]string{"id3v2": "TSOP", "vorbis": "ARTISTSORT", "mp4": "soar"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.album-sort",
					FormatKeys: map[string]string{"id3v2": "TSOA", "vorbis": "ALBUMSORT", "mp4": "soal"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.album-artist-sort",
					FormatKeys: map[string]string{"id3v2": "TSO2", "vorbis": "ALBUMARTISTSORT", "mp4": "soaa"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.lyrics",
					FormatKeys: map[string]string{"id3v2": "USLT", "vorbis": "LYRICS", "mp4": "©lyr", "lrc-sidecar": "body"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.bpm",
					FormatKeys: map[string]string{"id3v2": "TBPM", "vorbis": "BPM", "mp4": "tmpo"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.rating",
					FormatKeys: map[string]string{"id3v2": "POPM", "vorbis": "RATING", "mp4": "----:com.apple.iTunes:RATING"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.comment",
					FormatKeys: map[string]string{"id3v2": "COMM", "vorbis": "COMMENT", "mp4": "©cmt"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.track-number",
					FormatKeys: map[string]string{"id3v2": "TRCK", "vorbis": "TRACKNUMBER", "mp4": "trkn"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.disc-number",
					FormatKeys: map[string]string{"id3v2": "TPOS", "vorbis": "DISCNUMBER", "mp4": "disk"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.release-year",
					FormatKeys: map[string]string{"id3v2": "TDRC", "vorbis": "DATE", "mp4": "©day"},
					MultiValue: "first",
					Writable:   false,
				},
				{
					Source:     "media.release-date",
					FormatKeys: map[string]string{"id3v2": "TDRC", "vorbis": "DATE", "mp4": "©day"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.release-type",
					FormatKeys: map[string]string{"id3v2": "TXXX:MusicBrainz Album Type", "vorbis": "RELEASETYPE", "mp4": "----:com.apple.iTunes:MusicBrainz Album Type"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "rel.classifies.title",
					FormatKeys: map[string]string{"id3v2": "TCON", "vorbis": "GENRE", "mp4": "©gen"},
					MultiValue: "repeat",
					Writable:   true,
				},
				{
					Source:     "media.musicbrainz-recording-id",
					FormatKeys: map[string]string{"id3v2": "UFID:http://musicbrainz.org", "vorbis": "MUSICBRAINZ_TRACKID", "mp4": "----:com.apple.iTunes:MusicBrainz Track Id"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.musicbrainz-release-id",
					FormatKeys: map[string]string{"id3v2": "TXXX:MusicBrainz Album Id", "vorbis": "MUSICBRAINZ_ALBUMID", "mp4": "----:com.apple.iTunes:MusicBrainz Album Id"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "media.musicbrainz-release-group-id",
					FormatKeys: map[string]string{"id3v2": "TXXX:MusicBrainz Release Group Id", "vorbis": "MUSICBRAINZ_RELEASEGROUPID", "mp4": "----:com.apple.iTunes:MusicBrainz Release Group Id"},
					MultiValue: "first",
					Writable:   true,
				},
				{
					Source:     "rel.appears-on.musicbrainz-id",
					FormatKeys: map[string]string{"id3v2": "TXXX:MusicBrainz Artist Id", "vorbis": "MUSICBRAINZ_ARTISTID", "mp4": "----:com.apple.iTunes:MusicBrainz Artist Id"},
					MultiValue: "repeat",
					Writable:   true,
				},
				{
					Source:     "rel.release-artist.musicbrainz-id",
					FormatKeys: map[string]string{"id3v2": "TXXX:MusicBrainz Album Artist Id", "vorbis": "MUSICBRAINZ_ALBUMARTISTID", "mp4": "----:com.apple.iTunes:MusicBrainz Album Artist Id"},
					MultiValue: "repeat",
					Writable:   true,
				},
			},
		},
		HygieneRules: &sdk.DiskHygieneSpec{
			JunkGlobs:             []string{"Thumbs.db", ".DS_Store"},
			FlagUnmatchedSidecars: true,
		},
	}
}
