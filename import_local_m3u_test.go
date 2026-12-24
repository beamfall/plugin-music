package music

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
)

func TestRecordingIDExtendedHeaderAndFlags(t *testing.T) {
	tag := id3v24TXXX("MusicBrainz Track Id", testRecordingID)
	tag[5] = 0x40
	tag = append(tag[:10:10], append([]byte{0, 0, 0, 6, 1, 0}, tag[10:]...)...)
	copy(tag[6:], synchsafeBytes(len(tag)-10))
	if got, err := musicBrainzRecordingID(t.Context(), bytes.NewReader(tag)); err != nil || got != testRecordingID {
		t.Fatalf("extended header: %q %v", got, err)
	}
	tag[16+9] = 0x04
	if got, err := musicBrainzRecordingID(t.Context(), bytes.NewReader(tag)); err != nil || got != "" {
		t.Fatalf("encrypted frame: %q %v", got, err)
	}
}

func TestPlaylistContainerRecordingIDs(t *testing.T) {
	comment := []byte("MUSICBRAINZ_TRACKID=" + testRecordingID)
	body := binary.LittleEndian.AppendUint32(nil, 0)
	body = binary.LittleEndian.AppendUint32(body, 1)
	body = binary.LittleEndian.AppendUint32(body, uint32(len(comment)))
	body = append(body, comment...)
	flac := append([]byte("fLaC\x84\x00\x00"), byte(len(body)))
	flac = append(flac, body...)

	atom := func(kind string, contents ...[]byte) []byte {
		payload := bytes.Join(contents, nil)
		out := binary.BigEndian.AppendUint32(nil, uint32(8+len(payload)))
		return append(append(out, kind...), payload...)
	}
	field := atom("----", atom("mean", []byte("\x00\x00\x00\x00com.apple.iTunes")),
		atom("name", []byte("\x00\x00\x00\x00MusicBrainz Track Id")),
		atom("data", make([]byte, 8), []byte(testRecordingID)))
	mp4 := append(atom("ftyp", []byte("M4A ")), atom("mdat", []byte("audio"))...)
	mp4 = append(mp4, atom("moov", atom("udta", atom("meta", make([]byte, 4), atom("ilst", field))))...)
	for name, data := range map[string][]byte{"flac": flac, "m4a": mp4} {
		got, err := musicBrainzRecordingID(t.Context(), bytes.NewReader(data))
		if err != nil || got != testRecordingID {
			t.Errorf("%s: id=%q err=%v", name, got, err)
		}
		for i := range data {
			if id, err := musicBrainzRecordingID(t.Context(), bytes.NewReader(data[:i])); id != "" || err != nil {
				t.Fatalf("%s truncated at %d: %q %v", name, i, id, err)
			}
		}
	}
}

func TestM3UPathDecodingStaysConfined(t *testing.T) {
	dir := t.TempDir()
	fileURL := "file:///" + strings.TrimPrefix(filepath.ToSlash(dir), "/") + "/disc/song%20one.flac"
	for _, path := range []string{`disc\song one.flac`, fileURL} {
		_, got, err := localM3UMediaPath(dir, path)
		if err != nil || got != filepath.Join(dir, "disc", "song one.flac") {
			t.Errorf("%q: %q %v", path, got, err)
		}
	}
	for _, path := range []string{"file://other.example/audio.mp3", `disc\..\song.flac`, "file:///tmp/%2E%2E/song.flac"} {
		if _, _, err := localM3UMediaPath(dir, path); err == nil {
			t.Errorf("accepted %q", path)
		}
	}
}

func TestLocalM3USource(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.mp3")
	second := filepath.Join(dir, "second.mp3")
	const mbid = "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	if err := os.WriteFile(first, id3v24TXXX("MusicBrainz Recording Id", mbid), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	m3u := filepath.Join(dir, "Favourites.m3u")
	if err := os.WriteFile(m3u, []byte("#EXTM3U\nfirst.mp3\n"+second+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	source := NewLocalM3USource(m3u)
	if got := source.Categories(); len(got) != 1 || got[0] != "collections" {
		t.Fatalf("Categories() = %v, want [collections]", got)
	}
	items, err := source.Items(context.Background()) //nolint:staticcheck // deliberate SDK 0.x compatibility assertion
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	if items[0].Path != first || items[1].Path != second {
		t.Fatalf("paths = [%q %q], want [%q %q]", items[0].Path, items[1].Path, first, second)
	}
	for i, item := range items {
		if !item.CollectionMember.Present ||
			item.CollectionMember.Name != "Favourites" ||
			item.CollectionMember.Position != i {
			t.Errorf("items[%d].CollectionMember = %+v, want Favourites at %d", i, item.CollectionMember, i)
		}
	}
	if len(items[0].ExternalIDs) != 1 ||
		items[0].ExternalIDs[0].Scheme != recordingMBIDScheme ||
		items[0].ExternalIDs[0].Value != mbid {
		t.Errorf("items[0].ExternalIDs = %+v, want MusicBrainz recording ID %q", items[0].ExternalIDs, mbid)
	}
	if len(items[1].ExternalIDs) != 0 {
		t.Errorf("items[1].ExternalIDs = %+v, want none", items[1].ExternalIDs)
	}
}

func TestMusicBrainzRecordingIDOversizedTagIgnored(t *testing.T) {
	path := filepath.Join(t.TempDir(), "oversized.mp3")
	header := append([]byte{'I', 'D', '3', 4, 0, 0}, synchsafeBytes(maxImportBytes+1)...)
	if err := os.WriteFile(path, header, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	got, err := musicBrainzRecordingID(context.Background(), f)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("musicBrainzRecordingID = %q, want empty for oversized tag", got)
	}
}

func TestMusicBrainzRecordingIDCancellationBetweenBoundedReads(t *testing.T) {
	size := localM3UReadChunkBytes + 1
	header := append([]byte{'I', 'D', '3', 4, 0, 0}, synchsafeBytes(size)...)
	contents := append(header, make([]byte, size)...)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reader := &cancelOnSecondRead{
		Reader: bytes.NewReader(contents),
		cancel: cancel,
	}
	_, err := musicBrainzRecordingID(ctx, reader)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("musicBrainzRecordingID() error = %v, want context.Canceled", err)
	}
	if reader.maxRead > localM3UReadChunkBytes {
		t.Fatalf("largest read = %d, want at most %d", reader.maxRead, localM3UReadChunkBytes)
	}
}

func TestLocalM3USourceRejectsPathsOutsidePlaylistRoot(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "music")
	sibling := filepath.Join(parent, "music-backup")
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(sibling, 0o700); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(root, "inside.mp3")
	outside := filepath.Join(parent, "outside.mp3")
	siblingFile := filepath.Join(sibling, "sibling.mp3")
	for _, path := range []string{inside, outside, siblingFile} {
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	tests := map[string]string{
		"relative traversal":          "../outside.mp3",
		"relative internal traversal": "sub/../inside.mp3",
		"absolute traversal": root + string(filepath.Separator) + "sub" +
			string(filepath.Separator) + ".." + string(filepath.Separator) + "inside.mp3",
		"absolute outside": outside,
		"sibling prefix":   siblingFile,
	}
	for name, entry := range tests {
		t.Run(name, func(t *testing.T) {
			playlist := filepath.Join(root, strings.ReplaceAll(name, " ", "-")+".m3u")
			if err := os.WriteFile(playlist, []byte(entry+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := NewLocalM3USource(playlist).Items(context.Background()) //nolint:staticcheck // deliberate SDK 0.x compatibility assertion
			requireLocalM3UError(t, err, ErrLocalM3UOutsideRoot)
		})
	}
}

func TestLocalM3URootHelperRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	root, err := openLocalM3URoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	for _, path := range []string{
		".." + string(filepath.Separator) + "outside.mp3",
		"sub" + string(filepath.Separator) + ".." + string(filepath.Separator) + "inside.mp3",
		filepath.Join(string(filepath.Separator), "absolute.mp3"),
	} {
		_, err := root.openRegular(path, maxLocalM3UMediaBytes)
		requireLocalM3UError(t, err, ErrLocalM3UOutsideRoot)
	}
}

func TestLocalM3USourceRejectsNonRegularAndBoundedInputs(t *testing.T) {
	t.Run("directory", func(t *testing.T) {
		dir := t.TempDir()
		playlist := writeLocalM3U(t, dir, "subdir\n")
		if err := os.Mkdir(filepath.Join(dir, "subdir"), 0o700); err != nil {
			t.Fatal(err)
		}
		_, err := NewLocalM3USource(playlist).Items(context.Background()) //nolint:staticcheck // deliberate SDK 0.x compatibility assertion
		requireLocalM3UError(t, err, ErrLocalM3UNotRegular)
	})

	t.Run("sparse large media header-capped", func(t *testing.T) {
		dir := t.TempDir()
		media := filepath.Join(dir, "large.flac")
		if err := os.WriteFile(media, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(media, maxLocalM3UMediaBytes+1); err != nil {
			t.Fatal(err)
		}
		playlist := writeLocalM3U(t, dir, "large.flac\n")
		items, err := NewLocalM3USource(playlist).Items(context.Background()) //nolint:staticcheck // deliberate SDK 0.x compatibility assertion
		if err != nil || len(items) != 1 {
			t.Fatalf("large FLAC items=%+v err=%v, want 1 item and nil error", items, err)
		}
	})

	t.Run("sparse oversized playlist", func(t *testing.T) {
		dir := t.TempDir()
		playlist := filepath.Join(dir, "large.m3u")
		if err := os.WriteFile(playlist, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(playlist, maxLocalM3UPlaylistBytes+1); err != nil {
			t.Fatal(err)
		}
		_, err := NewLocalM3USource(playlist).Items(context.Background()) //nolint:staticcheck // deliberate SDK 0.x compatibility assertion
		requireLocalM3UError(t, err, ErrLocalM3UTooLarge)
	})

	t.Run("overlong line", func(t *testing.T) {
		dir := t.TempDir()
		playlist := writeLocalM3U(t, dir, strings.Repeat("a", maxLocalM3ULineBytes+1)+"\n")
		_, err := NewLocalM3USource(playlist).Items(context.Background()) //nolint:staticcheck // deliberate SDK 0.x compatibility assertion
		requireLocalM3UError(t, err, ErrLocalM3ULineTooLong)
	})

	t.Run("excessive entries", func(t *testing.T) {
		dir := t.TempDir()
		playlist := writeLocalM3U(t, dir, strings.Repeat("track.mp3\n", maxLocalM3UEntries+1))
		source := localM3USource{path: playlist}
		err := source.Stream(
			context.Background(),
			strconv.Itoa(maxLocalM3UEntries),
			func(context.Context, []sdk.ForeignItem, string) error {
				t.Fatal("emit called past maximum checkpoint")
				return nil
			},
		)
		requireLocalM3UError(t, err, ErrLocalM3UTooManyEntries)
	})
}

func TestLocalM3USourceAllowsInRootHardlink(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "root")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	const mbid = "d9428888-122b-11e1-b85c-61cd3cbb3210"
	original := filepath.Join(parent, "original.mp3")
	if err := os.WriteFile(original, id3v24TXXX("MusicBrainz Recording Id", mbid), 0o600); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(root, "linked.mp3")
	if err := os.Link(original, linked); err != nil {
		t.Fatal(err)
	}
	playlist := writeLocalM3U(t, root, "linked.mp3\n")

	items, err := NewLocalM3USource(playlist).Items(context.Background()) //nolint:staticcheck // deliberate SDK 0.x compatibility assertion
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || len(items[0].ExternalIDs) != 1 || items[0].ExternalIDs[0].Value != mbid {
		t.Fatalf("items = %+v, want in-root hardlink with recording ID %q", items, mbid)
	}

	largeOriginal := filepath.Join(parent, "oversized.flac")
	if err := os.WriteFile(largeOriginal, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(largeOriginal, maxLocalM3UMediaBytes+1); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(largeOriginal, filepath.Join(root, "oversized.flac")); err != nil {
		t.Fatal(err)
	}
	largePlaylist := writeLocalM3U(t, root, "oversized.flac\n")
	largeItems, err := NewLocalM3USource(largePlaylist).Items(context.Background()) //nolint:staticcheck // deliberate SDK 0.x compatibility assertion
	if err != nil || len(largeItems) != 1 {
		t.Fatalf("large FLAC hard link items=%+v err=%v, want 1 item", largeItems, err)
	}
}

func TestLocalM3USourceUFIDAndSkipBadEntries(t *testing.T) {
	dir := t.TempDir()
	const mbid = "12345678-1234-4234-8234-1234567890ab"
	// Build an ID3v2.4 tag with a UFID frame for http://musicbrainz.org.
	ufidPayload := append([]byte("http://musicbrainz.org\x00"), []byte(mbid)...)
	frameHeader := []byte{'U', 'F', 'I', 'D', 0, 0, 0, byte(len(ufidPayload)), 0, 0}
	frame := append(frameHeader, ufidPayload...)
	tagSize := len(frame)
	id3 := []byte{'I', 'D', '3', 4, 0, 0, byte((tagSize >> 21) & 0x7f), byte((tagSize >> 14) & 0x7f), byte((tagSize >> 7) & 0x7f), byte(tagSize & 0x7f)}
	id3 = append(id3, frame...)
	if err := os.WriteFile(filepath.Join(dir, "ufid.mp3"), id3, 0o600); err != nil {
		t.Fatal(err)
	}
	playlist := writeLocalM3U(t, dir, "missing.mp3\nufid.mp3\n")
	var emitted []sdk.ForeignItem
	err := localM3USource{path: playlist}.Stream(context.Background(), "", func(_ context.Context, page []sdk.ForeignItem, _ string) error {
		emitted = append(emitted, page...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(emitted) != 1 || len(emitted[0].ExternalIDs) != 1 || emitted[0].ExternalIDs[0].Value != mbid {
		t.Fatalf("emitted = %+v, want ufid.mp3 with mbid %s", emitted, mbid)
	}
	items, err := (localM3USource{path: playlist}).Items(t.Context())
	if err != nil || len(items) != 1 || items[0].CollectionMember.Position != 1 || items[0].Path != emitted[0].Path {
		t.Fatalf("mixed playlist Items = %+v, %v", items, err)
	}
}

func TestLocalM3USourceCancellationBetweenBoundedReads(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "track.mp3"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	playlist := writeLocalM3U(t, dir, strings.Repeat("track.mp3\n", musicImportPageItems+1))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	emits := 0
	err := (localM3USource{path: playlist}).Stream(
		ctx,
		"",
		func(context.Context, []sdk.ForeignItem, string) error {
			emits++
			cancel()
			return nil
		},
	)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Stream() error = %v, want context.Canceled", err)
	}
	if emits != 1 {
		t.Fatalf("emit calls = %d, want 1", emits)
	}
}

func writeLocalM3U(t *testing.T, dir, contents string) string {
	t.Helper()
	path := filepath.Join(dir, "playlist.m3u")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func requireLocalM3UError(t *testing.T, err, target error) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want %v", target)
	}
	var typed *LocalM3UError
	if !errors.As(err, &typed) {
		t.Fatalf("error type = %T, want *LocalM3UError: %v", err, err)
	}
	if !errors.Is(err, target) {
		t.Fatalf("error = %v, want errors.Is(_, %v)", err, target)
	}
}

type cancelOnSecondRead struct {
	*bytes.Reader
	cancel  context.CancelFunc
	reads   int
	maxRead int
}

func (r *cancelOnSecondRead) Read(p []byte) (int, error) {
	r.reads++
	if len(p) > r.maxRead {
		r.maxRead = len(p)
	}
	n, err := r.Reader.Read(p)
	if r.reads == 2 {
		r.cancel()
	}
	return n, err
}

func id3v24TXXX(description, value string) []byte {
	payload := append([]byte{3}, []byte(description)...)
	payload = append(payload, 0)
	payload = append(payload, value...)
	frame := append([]byte("TXXX"), synchsafeBytes(len(payload))...)
	frame = append(frame, 0, 0)
	frame = append(frame, payload...)
	tag := append([]byte{'I', 'D', '3', 4, 0, 0}, synchsafeBytes(len(frame))...)
	return append(tag, frame...)
}

func synchsafeBytes(n int) []byte {
	return []byte{byte(n >> 21), byte(n >> 14 & 0x7f), byte(n >> 7 & 0x7f), byte(n & 0x7f)}
}

// A truncated or hostile file whose ID3 header claims a large tag must not make
// the importer allocate the claimed size up front: the read is bounded by the
// bytes actually present.
func TestMusicBrainzRecordingIDTagSizeBeyondFileDoesNotAllocateClaimedSize(t *testing.T) {
	const claimed = maxImportBytes - 1
	header := append([]byte{'I', 'D', '3', 4, 0, 0}, synchsafeBytes(claimed)...)

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	got, err := musicBrainzRecordingID(context.Background(), bytes.NewReader(header))
	runtime.ReadMemStats(&after)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("musicBrainzRecordingID = %q, want empty for truncated tag", got)
	}
	if allocated := after.TotalAlloc - before.TotalAlloc; allocated > 8<<20 {
		t.Fatalf("allocated %d bytes for a %d-byte file claiming a %d-byte tag", allocated, len(header), claimed)
	}
}

// Picard writes the MusicBrainz *release track* id as
// TXXX:MusicBrainz Release Track Id. It names a different entity than the
// recording, so it must never be returned as the recording MBID.
func TestMusicBrainzRecordingIDIgnoresReleaseTrackID(t *testing.T) {
	const releaseTrack = "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	data := id3v24TXXX("MusicBrainz Release Track Id", releaseTrack)
	got, err := musicBrainzRecordingID(context.Background(), bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("musicBrainzRecordingID = %q, want empty: a release track id is not a recording id", got)
	}
}

func TestLocalM3UPercent20PrefersLiteralName(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"song%20one.mp3", "song one.mp3", "song two.mp3"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	m3u := filepath.Join(dir, "list.m3u")
	if err := os.WriteFile(m3u, []byte("song%20one.mp3\nsong%20two.mp3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	items, err := NewLocalM3USource(m3u).Items(context.Background()) //nolint:staticcheck // deliberate SDK 0.x compatibility assertion
	if err != nil || len(items) != 2 || filepath.Base(items[0].Path) != "song%20one.mp3" || filepath.Base(items[1].Path) != "song two.mp3" {
		t.Fatalf("items = %+v, err = %v", items, err)
	}
}
