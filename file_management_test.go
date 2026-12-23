package music_test

import (
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
	"github.com/beamfall/plugin-sdk/filetemplate"
	"github.com/beamfall/plugin-sdk/sdktest"

	music "github.com/beamfall/plugin-music"
)

func TestFileManagementConformance(t *testing.T) {
	b := music.Bundle()
	if err := sdk.ValidateBundle(b); err != nil {
		t.Fatalf("sdk.ValidateBundle: %v", err)
	}

	sdktest.RunFileManagementConformance(t, b, []sdktest.FileManagementFixture{
		{
			Name:     "standard album full context",
			PresetID: "standard-album",
			Context: filetemplate.Context{
				Title: "So What",
				Ext:   "flac",
				MediaFields: map[string]string{
					"album":        "Kind of Blue",
					"release-year": "1959",
					"track-number": "1",
				},
				Relations: map[string]filetemplate.RelationValue{
					music.ReleaseArtistRelation: {Title: "Miles Davis"},
				},
			},
			WantPath: "Miles Davis/Kind of Blue (1959)/01 - So What.flac",
		},
		{
			Name:     "standard album without release year collapses optional block",
			PresetID: "standard-album",
			Context: filetemplate.Context{
				Title: "Blue in Green: Alternate Take",
				Ext:   "flac",
				MediaFields: map[string]string{
					"album":        "Kind of Blue",
					"track-number": "3",
				},
				Relations: map[string]filetemplate.RelationValue{
					music.ReleaseArtistRelation: {Title: "Miles Davis"},
				},
			},
			WantPath: "Miles Davis/Kind of Blue/03 - Blue in Green - Alternate Take.flac",
		},
		{
			Name:     "standard album missing required release artist",
			PresetID: "standard-album",
			Context: filetemplate.Context{
				Title: "So What",
				Ext:   "flac",
				MediaFields: map[string]string{
					"album":        "Kind of Blue",
					"track-number": "1",
				},
			},
			WantPath:            "Kind of Blue/01 - So What.flac",
			WantMissingRequired: true,
		},
		{
			Name:     "multi-disc subfolder with disc number",
			PresetID: "multi-disc-subfolder",
			Context: filetemplate.Context{
				Title: "Bitches Brew",
				Ext:   "flac",
				MediaFields: map[string]string{
					"album":        "Bitches Brew",
					"release-year": "1970",
					"disc-number":  "2",
					"track-number": "4",
				},
				Relations: map[string]filetemplate.RelationValue{
					music.ReleaseArtistRelation: {Title: "Miles Davis"},
				},
			},
			WantPath: "Miles Davis/Bitches Brew (1970)/Disc 2/04 - Bitches Brew.flac",
		},
		{
			Name:     "multi-disc subfolder collapses disc dir when absent",
			PresetID: "multi-disc-subfolder",
			Context: filetemplate.Context{
				Title: "Freddie Freeloader",
				Ext:   "flac",
				MediaFields: map[string]string{
					"album":        "Kind of Blue",
					"release-year": "1959",
					"track-number": "2",
				},
				Relations: map[string]filetemplate.RelationValue{
					music.ReleaseArtistRelation: {Title: "Miles Davis"},
				},
			},
			WantPath: "Miles Davis/Kind of Blue (1959)/02 - Freddie Freeloader.flac",
		},
		{
			Name:     "compilation with disc and track artist",
			PresetID: "compilation",
			Context: filetemplate.Context{
				Title: "Take Five",
				Ext:   "mp3",
				MediaFields: map[string]string{
					"album":        "Jazz Greats",
					"release-year": "1995",
					"disc-number":  "1",
					"track-number": "7",
				},
				Relations: map[string]filetemplate.RelationValue{
					"appears-on": {Title: "Dave Brubeck Quartet"},
				},
			},
			WantPath: "Various Artists/Jazz Greats (1995)/Disc 1/07 - Dave Brubeck Quartet - Take Five.mp3",
		},
		{
			Name:     "singles with release year",
			PresetID: "singles",
			Context: filetemplate.Context{
				Title: "Blue Monday",
				Ext:   "flac",
				MediaFields: map[string]string{
					"release-year": "1983",
				},
				Relations: map[string]filetemplate.RelationValue{
					"appears-on": {Title: "New Order"},
				},
			},
			WantPath: "New Order/Singles/Blue Monday (1983).flac",
		},
		{
			Name:     "singles without release year",
			PresetID: "singles",
			Context: filetemplate.Context{
				Title: "Blue Monday",
				Ext:   "flac",
				Relations: map[string]filetemplate.RelationValue{
					"appears-on": {Title: "New Order"},
				},
			},
			WantPath: "New Order/Singles/Blue Monday.flac",
		},
	})

	bySource := make(map[string]sdk.TagFieldMappingSpec)
	for _, m := range b.FileManagement.TagWriteback.FieldMappings {
		bySource[m.Source] = m
	}
	rd, ok := bySource["media.release-date"]
	if !ok || !rd.Writable || rd.FormatKeys["vorbis"] != "DATE" || rd.FormatKeys["id3v2"] != "TDRC" || rd.FormatKeys["mp4"] != "©day" {
		t.Fatalf("media.release-date mapping = %+v, want writable TDRC/DATE/©day", rd)
	}
	ry, ok := bySource["media.release-year"]
	if !ok || ry.Writable {
		t.Fatalf("media.release-year mapping = %+v, want read-only (Writable: false)", ry)
	}
}
