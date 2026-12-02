package music

import (
	"errors"
	"reflect"
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
)

// The streaming readers walk the JSON token by token while the compatibility
// Items path hands the same document to encoding/json. Fuzzing found two
// documents the two paths read differently: object keys that differ only in
// case (encoding/json matches them, the token walk did not), and repeated
// keys (encoding/json keeps the last, the token walk read every one).

func TestStreamingReadersMatchItemsForKeysDifferingInCase(t *testing.T) {
	dir := t.TempDir()
	for name, source := range map[string]sdk.Source{ //nolint:staticcheck // deliberate SDK 0.x compatibility assertion
		"navidrome": NewNavidromeSource(writeImportFixture(t, dir, "n.json",
			`{"Playlists":[{"Name":"Mix","Tracks":[{}, {}]}],"PLAYS":[{"artist":"A","track":"T","play_count":2}]}`)),
		"listenbrainz payload": NewListenBrainzSource(writeImportFixture(t, dir, "lb1.json",
			`{"Payload":{"Listens":[{"listened_at":1700000000,"track_metadata":{"artist_name":"A","track_name":"T"}}]}}`)),
		"listenbrainz direct": NewListenBrainzSource(writeImportFixture(t, dir, "lb2.json",
			`{"LISTENS":[{"listened_at":1700000000,"track_metadata":{"artist_name":"A","track_name":"T"}}]}`)),
	} {
		items, err := source.Items(t.Context()) //nolint:staticcheck // deliberate SDK 0.x compatibility assertion
		if err != nil || len(items) == 0 {
			t.Fatalf("%s: Items = %v, %v; want items", name, items, err)
		}
		streamed, err := collectMusicStream(source)
		if err != nil || !reflect.DeepEqual(streamed, items) {
			t.Fatalf("%s: stream = %#v, %v; want %#v", name, streamed, err, items)
		}
	}
}

func TestStreamingReadersRejectRepeatedKeys(t *testing.T) {
	dir := t.TempDir()
	for name, source := range map[string]sdk.Source{ //nolint:staticcheck // deliberate SDK 0.x compatibility assertion
		"navidrome playlists": NewNavidromeSource(writeImportFixture(t, dir, "n1.json",
			`{"playlists":[{"name":"A"}],"playlists":[{"name":"B"}]}`)),
		"navidrome plays": NewNavidromeSource(writeImportFixture(t, dir, "n2.json",
			`{"plays":[{"artist":"A","track":"T","play_count":1}],"Plays":[{"artist":"B","track":"U","play_count":1}]}`)),
		"listenbrainz listens": NewListenBrainzSource(writeImportFixture(t, dir, "lb1.json",
			`{"listens":[{"listened_at":1,"track_metadata":{"artist_name":"A","track_name":"T"}}],"listens":[]}`)),
		"listenbrainz payload": NewListenBrainzSource(writeImportFixture(t, dir, "lb2.json",
			`{"payload":{"listens":[{"listened_at":1,"track_metadata":{"artist_name":"A","track_name":"T"}}]},"payload":{}}`)),
		"listenbrainz payload listens": NewListenBrainzSource(writeImportFixture(t, dir, "lb3.json",
			`{"payload":{"listens":[{"listened_at":1,"track_metadata":{"artist_name":"A","track_name":"T"}}],"listens":[]}}`)),
	} {
		if streamed, err := collectMusicStream(source); !errors.Is(err, errDuplicateJSONKey) {
			t.Fatalf("%s: stream = %#v, %v; want errDuplicateJSONKey", name, streamed, err)
		}
	}
}

func TestJSONFieldKeyIgnoresCase(t *testing.T) {
	if got := jsonFieldKey("PlayLists", "plays", "playlists"); got != "playlists" {
		t.Fatalf("jsonFieldKey = %q, want playlists", got)
	}
	if got := jsonFieldKey("other", "plays"); got != "" {
		t.Fatalf("jsonFieldKey = %q, want none", got)
	}
	if got := jsonFieldKey(nil, "plays"); got != "" {
		t.Fatalf("jsonFieldKey(nil) = %q, want none", got)
	}
}
