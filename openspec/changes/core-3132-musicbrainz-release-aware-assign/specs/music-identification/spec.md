## ADDED Requirements

### Requirement: Assign picks artist, release and track from MusicBrainz

The bundle SHALL declare a manual-only `musicbrainz-artist` scraper whose search lists MusicBrainz
artists, whose first child level lists the chosen artist's releases and whose second child level
lists the chosen release's tracks grouped by disc, each track row carrying its disc position as
its sequence and its track position as its index.

#### Scenario: Release rows tell alike releases apart

- **WHEN** the operator opens the releases of `Radiohead`
- **THEN** each release row shows its title and year, and its country, format and release type as
  details

#### Scenario: Multi-disc track rows

- **WHEN** the operator opens a two-disc release of `The Bends`
- **THEN** the first disc's seventh track `Just` is listed with sequence 1 and index 7
- **AND** the second disc's tracks are listed with sequence 2

### Requirement: Automatic identification keeps the recording search

The `musicbrainz-artist` scraper SHALL share the `musicbrainz` scraper's endpoint and request
interval and SHALL be declared after it, so automatic identification and the default Assign source
keep using the recording search.

#### Scenario: Default source

- **WHEN** a Track is identified automatically
- **THEN** the `musicbrainz` recording search is used

### Requirement: Applying a track uses the chosen release

Applying a track SHALL set the chosen release as the Track's album, SHALL set the disc and track
numbers from that release, SHALL link the album to the release's credited artists and SHALL use
that release's Cover Art Archive front cover. The track's own credited artists SHALL be linked
under `appears-on`; the release's credited artists SHALL be linked under `release-artist`.

#### Scenario: Original album

- **WHEN** the operator applies disc 1 track 7 of the two-disc `The Bends`
- **THEN** the Track's title is `Just`, its album is `The Bends`, its disc number is 1 and its track
  number is 7
- **AND** the album `The Bends` is linked to `Radiohead` as album artist
- **AND** the cover is the front cover of that release

#### Scenario: Compilation chosen

- **WHEN** the operator applies the same recording from the compilation `MTV Fresh`
- **THEN** the Track's album is `MTV Fresh` with track number 5
- **AND** the album artist is `Various Artists` while the Track still appears on `Radiohead`
