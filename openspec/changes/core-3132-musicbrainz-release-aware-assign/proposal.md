## Why

CORE-3132. Assign media can only search MusicBrainz recordings. Applying a recording takes the
album, track number and cover from whichever release the recording lookup lists first, so a Track
from the original album can end up filed under a compilation or a single. The operator has no way
to say which release the file came from.

## What Changes

- Bump `github.com/beamfall/plugin-sdk` to v0.7.7, which adds child-row grouping
  (`GroupsPath`, `GroupSequence`), row `Detail`, `{parent}` in `LookupTemplate`, ordinal and parent
  placeholders in FieldMap predicates, and `KindRelations` on entity maps.
- Add a manual-only `musicbrainz-artist` scraper beside `musicbrainz`:
  - search lists artists;
  - the first child level lists the chosen artist's releases, with country, format and release
    type as row details so alike releases can be told apart;
  - the second level lists the chosen release's tracks, grouped by disc, so each row carries the
    disc as its sequence and the track position as its index;
  - the lookup fetches the chosen release (`{parent}`) and maps one track by its disc and
    position: title, recording, release and release-group IDs, album title, disc and track
    numbers, year, and the release's Cover Art Archive front cover.
- Its entity maps hydrate the track's credited artists under `appears-on`, the release's credited
  artists under a new artist relation `release-artist`, and the release itself as the Track's
  album (`album-track`), linked to the release artists under `album-artist`.
- The scraper shares the `musicbrainz` endpoint and 1.1 s request interval and is listed after it,
  so automatic identification and the default Assign source stay on the recording search.

## Impact

- Hosts on SDK v0.7.7 or later with release-aware Assign (CORE-3814) show the new source. The
  bundle's SDK floor and ceiling stay 0.7.1, the SDK's compatibility version for v0.7.7.
- The `artist` kind gains the `release-artist` Media relation.
