package music

import "testing"

func TestParseReleaseType(t *testing.T) {
	cases := map[string]string{
		"":                         "",
		"  ":                       "",
		"album":                    ReleaseTypeAlbum,
		"Album":                    ReleaseTypeAlbum,
		"Single":                   ReleaseTypeSingle,
		"EP":                       ReleaseTypeEP,
		"album; live":              ReleaseTypeLive,
		"album/compilation":        ReleaseTypeCompilation,
		"album; compilation; live": ReleaseTypeLive,
		"album, soundtrack":        ReleaseTypeSoundtrack,
		"single; remix":            ReleaseTypeRemix,
		"broadcast":                ReleaseTypeOther,
		"album; dj-mix":            ReleaseTypeAlbum,
		"bogus":                    "",
	}
	for tag, want := range cases {
		if got := ParseReleaseType(tag); got != want {
			t.Errorf("ParseReleaseType(%q) = %q, want %q", tag, got, want)
		}
	}
}

func TestReleaseTypeFromMusicBrainz(t *testing.T) {
	cases := []struct {
		name      string
		primary   string
		secondary []string
		want      string
	}{
		{name: "album primary", primary: "Album", want: ReleaseTypeAlbum},
		{name: "ep primary", primary: "EP", want: ReleaseTypeEP},
		{name: "single primary", primary: "Single", want: ReleaseTypeSingle},
		{name: "album live", primary: "Album", secondary: []string{"Live"}, want: ReleaseTypeLive},
		{name: "album compilation live", primary: "Album", secondary: []string{"Compilation", "Live"}, want: ReleaseTypeLive},
		{name: "album soundtrack", primary: "Album", secondary: []string{"Soundtrack"}, want: ReleaseTypeSoundtrack},
		{name: "single remix", primary: "Single", secondary: []string{"Remix"}, want: ReleaseTypeRemix},
		{name: "broadcast", primary: "Broadcast", want: ReleaseTypeOther},
		{name: "empty", primary: "", secondary: nil, want: ""},
		{name: "bogus", primary: "Bogus", want: ""},
		{name: "unknown secondary only", primary: "Album", secondary: []string{"Audiobook"}, want: ReleaseTypeAlbum},
		{name: "empty primary with live", primary: "", secondary: []string{"Live"}, want: ReleaseTypeLive},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ReleaseTypeFromMusicBrainz(tc.primary, tc.secondary); got != tc.want {
				t.Errorf("ReleaseTypeFromMusicBrainz(%q, %v) = %q, want %q", tc.primary, tc.secondary, got, tc.want)
			}
		})
	}
}

func TestReleaseTypeGroupsCoverParsedValues(t *testing.T) {
	seen := map[string]bool{}
	for _, g := range ReleaseTypeGroups() {
		if g.Value == "" || g.Label["en"] == "" || g.Label["fr"] == "" {
			t.Fatalf("incomplete group %+v", g)
		}
		if seen[g.Value] {
			t.Fatalf("duplicate group %q", g.Value)
		}
		seen[g.Value] = true
	}
	for _, v := range []string{ReleaseTypeAlbum, ReleaseTypeEP, ReleaseTypeSingle, ReleaseTypeLive,
		ReleaseTypeCompilation, ReleaseTypeSoundtrack, ReleaseTypeRemix, ReleaseTypeOther} {
		if !seen[v] {
			t.Errorf("no group for %q", v)
		}
	}
}

func TestMapHydrationReleaseType(t *testing.T) {
	if got := MapHydration(map[string]string{"RELEASETYPE": "album; live"}, "").ReleaseType; got != ReleaseTypeLive {
		t.Errorf("RELEASETYPE live: got %q", got)
	}
	if got := MapHydration(map[string]string{"MusicBrainz Album Type": "single"}, "").ReleaseType; got != ReleaseTypeSingle {
		t.Errorf("MusicBrainz Album Type single: got %q", got)
	}
	if got := MapHydration(map[string]string{"TITLE": "x", "COMPILATION": "1"}, "").ReleaseType; got != ReleaseTypeCompilation {
		t.Errorf("compilation fallback: got %q", got)
	}
	if got := MapHydration(map[string]string{"TITLE": "x"}, "").ReleaseType; got != "" {
		t.Errorf("untagged: got %q", got)
	}
	if MapHydration(map[string]string{"RELEASETYPE": "ep"}, "").Empty() {
		t.Error("a release type alone is not empty")
	}
}
