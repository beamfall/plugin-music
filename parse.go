package music

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	sdk "github.com/beamfall/plugin-sdk"
)

// Parser implements sdk.FilenameParser for audio Media.
// Unlike the Film & TV parser, embedded tags are authoritative for music: when
// the FFmpeg probe carries a TITLE frame the parser trusts it (and the track /
// disc / date ordinals alongside it), reusing the same tag-mapping the
// hydration seam uses (MapHydration). The filename heuristics below are the
// *tag-poor rip* fallback: a bare "01 - Title.flac"
// or "1-05 Title.flac" with no usable TITLE tag still yields a Title and an
// ordinal to score on. Classical work/movement filenames and various-artists
// compilation tracks are handled as plain title text — this parser labels no
// Work/Movement structure.
type Parser struct{}

// NewParser returns a ready Parser. (Named NewParser, not New, so the two hooks
// read symmetrically at the composition root: NewParser() / NewScorer().)
func NewParser() *Parser { return &Parser{} }

var (
	// A stem that is only a 1–3 digit track ordinal ("07"), never a
	// 4-digit year-like title ("1979").
	reBareOrdinal = regexp.MustCompile(`^\d{1,3}$`)
	// A leading disc-track ("1-05", "1.05") or bare track ("05", "5.", "5 -")
	// ordinal prefix, the dominant tag-poor rip convention. The optional first
	// group is the disc; the second is the track. Anchored at the start after
	// separator trimming so a number inside the title (e.g. "Symphony No. 5")
	// is never mistaken for a track ordinal.
	reTrackPrefix = regexp.MustCompile(`^(?:(\d{1,2})[-.])?(\d{1,3})(?:[.\-–—)_]|\s)+`)
	// A track number between dashes, after the artist and maybe the album
	// ("Artist - Album - 05 - Title"). Group: the track.
	reTrackSegment = regexp.MustCompile(`^.*[^\s_.-].*[\s_]-[\s_]+(\d{1,2}|0\d{2})[\s_]+-[\s_]+`)
	// A 4-digit year token (1900–2099 range-guarded in code), optionally
	// parenthesized or bracketed — some rips fold the album year into the filename.
	reYear = regexp.MustCompile(`(?:[(\[]\s*)?\b(19\d{2}|20\d{2})\b\s*[)\]]?\s*$`)
	// A bracketed year and whatever follows it.
	reBracketYear = regexp.MustCompile(`[(\[]\s*(19\d{2}|20\d{2})\s*[)\]](.*)$`)
	// A tail of nothing but bracketed tags or qualifiers.
	reBracketTail = regexp.MustCompile(`^(?:\s*[(\[][^()\[\]]*[)\]])+\s*$`)
	// A dash suffix that qualifies the title before the year.
	reDashQualifier = regexp.MustCompile(`(?i)^[\s_.]*-[\s_.]*(?:live|demo|acoustic|remix|edit|mono|stereo|instrumental)\b`)
	// reDashEnd matches text that ends in a spaced dash with a name before it.
	reDashEnd      = regexp.MustCompile(`[^\s_.-][\s_.]+-[\s_.]*$`)
	reFormatTag    = regexp.MustCompile(`(?i)\s*[(\[]\s*(?:flac|mp3|aac|alac|ogg|wav|cd|web|vinyl|\d{2,4}\s*k(?:bps)?|\d{2}\s*-?\s*bit)\s*[)\]]`)
	reRemasterLead = regexp.MustCompile(`(?i)\bremaster(?:ed)?\s*$`)
	reRemaster     = regexp.MustCompile(`(?i)^(?:\d{4}\s+)?remaster(?:ed)?(?:\s+\d{4})?$`)
	// A disc folder of an album, maybe with the disc's own title: "CD1",
	// "Disk 2", "Disc 1 - The Early Years", "CD 2 (Live)".
	reDiscFolder      = regexp.MustCompile(`(?i)^(?:cd|dis[ck])[\s._-]*0*(\d{1,2})(?:\s*[-–—:(\[].*)?$`)
	reAlbumFolderYear = regexp.MustCompile(`^(.*?)\s*\((19\d{2}|20\d{2})\)\s*$`)
)

// Parse derives a best-guess ParsedMedia for one audio file. Class is always
// "audio" on a successful parse (the single music MediaClass). ok is true only
// when a non-empty Title was recovered — from a TITLE tag when present, else
// from the filename after stripping the track-ordinal prefix and extension,
// else from the trimmed ordinal residue or stem (a bare number such as "07").
func (p *Parser) Parse(path string, probe sdk.ParseProbe) (sdk.ParsedMedia, bool) {
	var parsed sdk.ParsedMedia
	parsed.Class = "audio"

	tags := mapHydration(probe.Tags, path, false)
	parsed.Hints = recordingSearchHints(tags)
	parsed.Index = tags.TrackNumber
	if tags.DiscNumber > 0 {
		parsed.Sequence = strconv.Itoa(tags.DiscNumber)
	}
	if tags.ReleaseYear > 0 {
		parsed.Year = tags.ReleaseYear
	}
	// Identification scores against a recording's first-release-date, so the
	// original release year outranks a reissue's DATE. Hydration keeps its own
	// DATE-first order for the Track's release fields.
	if y := originalYear(probe.Tags); y > 0 {
		parsed.Year = y
	}

	// Tag TITLE is authoritative when present; the filename is the fallback.
	if tags.Title != "" && tags.Sources["title"] != HydrationSourcePath {
		parsed.Title = tags.Title
		return parsed, true
	}

	base := filepath.Base(path)
	name := strings.TrimSuffix(base, filepath.Ext(base))

	// Peel a leading disc-track / track ordinal prefix, filling Index/Sequence
	// only when the tags did not already supply them (tags win).
	rest, disc, track := stripTrackPrefix(name)
	if parsed.Index == 0 && track > 0 {
		parsed.Index = track
	}
	if parsed.Sequence == "" && disc > 0 {
		parsed.Sequence = strconv.Itoa(disc)
	}

	// A folded-in album year bounds the title and fills Year when tags lacked it.
	title, year := splitYear(rest)
	if t := cleanTitle(title); hasLetter(t) {
		parsed.Title = t
		if parsed.Year == 0 && year > 0 {
			parsed.Year = year
		}
		return parsed, true
	}
	// A bracketed year after a number is still the year ("1999 (1982)").
	if t := fallbackTitle(title); t != "" && year > 0 && reBracketYear.MatchString(rest) {
		parsed.Title = t
		if parsed.Year == 0 {
			parsed.Year = year
		}
		return parsed, true
	}

	// No letter-bearing title (CORE-2313): "05 - 1979.flac" is a numeric
	// title, not an album year, and "00 -.flac" has nothing after the
	// ordinal. Fall back to the ordinal-stripped residue, then the whole
	// stem, trimmed of separator punctuation — never the raw stem core would
	// otherwise store ("00 -"). The scorer keeps a letterless title from
	// auto-applying without a year.
	parsed.Title = fallbackTitle(rest)
	if parsed.Title == "" {
		parsed.Title = fallbackTitle(name)
	}
	if parsed.Title == "" {
		return sdk.ParsedMedia{}, false
	}
	// A bare ordinal stem ("07.flac") carries no separator for
	// stripTrackPrefix, but it is still the track number. After an artist
	// ("Artist - 22.flac") the number is the title alone.
	if parsed.Index == 0 && track == 0 && !hasLetter(name) && reBareOrdinal.MatchString(parsed.Title) {
		parsed.Index = atoi(parsed.Title)
	}
	return parsed, true
}

// originalYear returns the year of the ORIGINALDATE / ORIGINALYEAR tag, or 0.
func originalYear(tags map[string]string) int {
	_, year := parseReleaseDate(firstTagValue(normalizeTags(tags), "originaldate", "originalyear"))
	return year
}

// fallbackTitle cleans raw and trims leading and trailing characters that are
// neither letters nor digits, so "00 -" yields "00" and "-" yields "".
func fallbackTitle(raw string) string {
	return strings.TrimFunc(cleanTitle(raw), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// hasLetter reports whether s carries at least one Unicode letter — the signal
// that a residue is a real (possibly non-Latin) title rather than a bare number.
func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

// stripTrackPrefix removes a leading "D-TT" / "TT" ordinal prefix, returning the
// remainder plus the parsed disc (0 when absent) and track ordinals. With no
// leading ordinal, a track number between dashes ("Artist - 05 - Title") is
// read, and the text after it returned. Any other name is returned unchanged
// with (0, 0).
func stripTrackPrefix(name string) (rest string, disc, track int) {
	m := reTrackPrefix.FindStringSubmatchIndex(name)
	if m == nil {
		if m := reTrackSegment.FindStringSubmatchIndex(name); m != nil {
			return name[m[1]:], 0, atoi(name[m[2]:m[3]])
		}
		return name, 0, 0
	}
	if m[2] >= 0 {
		disc = atoi(name[m[2]:m[3]])
	}
	track = atoi(name[m[4]:m[5]])
	return name[m[1]:], disc, track
}

// splitYear returns the title fragment with any album-year token removed and the
// parsed year (0 when none). A "Remaster 2011" year stays in the title: it is
// not the release year. A bracketed year, or a trailing 1900–2099 token, cuts
// the title at its start so the year does not leak into the title text. The
// match runs over raw itself, never a case-folded copy: ToLower can change the
// byte length of multi-byte case pairs (e.g. "İ"→"i", "Ⱥ"→"ⱥ"), so offsets from
// a folded copy would mis-slice raw or panic — and the pattern is all digits
// and punctuation, so folding buys nothing anyway.
func splitYear(raw string) (title string, year int) {
	if m := reBracketYear.FindStringSubmatchIndex(raw); m != nil && !reRemasterLead.MatchString(raw[:m[0]]) {
		head, tail, y := raw[:m[0]], raw[m[4]:m[5]], atoi(raw[m[2]:m[3]])
		if reBracketTail.MatchString(tail) {
			return head + strings.TrimSpace(reFormatTag.ReplaceAllString(tail, "")), y
		}
		// Loose tags such as "FLAC" or "feat. X" end the title at the year. A
		// dash usually starts the title proper, unless it only qualifies it.
		dashed := strings.HasPrefix(strings.TrimLeft(tail, " _."), "-")
		if strings.TrimSpace(head) != "" && (!dashed || reDashQualifier.MatchString(tail)) {
			return head, y
		}
	}
	loc := reYear.FindStringSubmatchIndex(raw)
	if loc == nil {
		return raw, 0
	}
	y := atoi(raw[loc[2]:loc[3]])
	head := raw[:loc[0]]
	if y < 1900 || y > 2099 || reRemasterLead.MatchString(head) || yearIsTitleText(head) {
		return raw, 0
	}
	return head, y
}

// yearIsTitleText reports whether a year that ends a name belongs to its title,
// given the text before it: the whole of a dashed segment ("Prince - 1999"), or
// the end of a qualifier whose bracket opened earlier ("Song (Live 1999)").
func yearIsTitleText(head string) bool {
	open := 0
	for _, r := range head {
		switch r {
		case '(', '[':
			open++
		case ')', ']':
			open = max(open-1, 0)
		}
	}
	return open > 0 || reDashEnd.MatchString(head)
}

// cleanTitle turns a raw title fragment into a display title: "."/"_" → spaces,
// whitespace collapsed, and a leading "Artist - " credit prefix dropped when the
// name follows the "NN - Artist - Title" rip convention (the last " - " segment
// is the title). Unicode-safe — non-Latin scripts pass through unchanged.
func cleanTitle(raw string) string {
	replaced := strings.NewReplacer(".", " ", "_", " ").Replace(raw)
	collapsed := strings.Join(strings.Fields(replaced), " ")
	collapsed = strings.NewReplacer(" – ", " - ", " — ", " - ").Replace(collapsed)
	if segs := splitDash(collapsed); len(segs) >= 2 {
		if reRemaster.MatchString(segs[len(segs)-1]) {
			return strings.Join(segs[len(segs)-2:], " - ")
		}
		return strings.TrimSpace(segs[len(segs)-1])
	}
	return strings.TrimSpace(collapsed)
}

// splitDash splits on " - " (a spaced hyphen), the rip-convention field
// separator, keeping hyphenated words like "Jean-Luc" intact.
func splitDash(s string) []string {
	parts := strings.Split(s, " - ")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
