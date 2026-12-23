## ADDED Requirements
### Requirement: Recording metadata integrity
The plugin SHALL preserve artist identifier positions, exclude content advisories from ratings, reject ignored Last.fm submissions and validate only selected Navidrome categories.

#### Scenario: Artist identifier missing
- **WHEN** the first artist has an empty identifier before another artist's identifier
- **THEN** the second identifier stays associated with the second artist.

### Requirement: Music import and lookup fidelity
The plugin SHALL retain valid ordered playlist members, preserve validated artist IDs in order, expose MP4 content advisories separately from ratings, and require a positive front-cover signal before emitting artwork for an assigned release.

#### Scenario: A playlist mixes accessible and missing files
- **WHEN** a local playlist contains one missing file and one accessible recording
- **THEN** both import APIs return the accessible recording at its original position and report the skipped entry.

#### Scenario: Navidrome collection import
- **WHEN** only collections are selected
- **THEN** ordered track identities are included and unselected play counts do not consume the import budget.

#### Scenario: Generic track name
- **WHEN** an exact generic title matches but the candidate lacks a year
- **THEN** the score remains below the automatic match threshold.

### Requirement: Bounded release browsing and aggregate plays
The artist scraper SHALL request official releases in pages of 100 with offsets starting at zero, up to 500 releases. Album and track covers assigned from a selected release SHALL require it to confirm front artwork. Navidrome SHALL emit one record per identified track row with a positive integer play count, preserving that count and last-played time. Missing or zero counts SHALL emit no plays.

#### Scenario: Later release without a cover
- **WHEN** a release from the second page reports `cover-art-archive.front=false`
- **THEN** assigning its track preserves the release ID and supplies no album or track cover.

#### Scenario: Large play count
- **WHEN** a track has 100001 plays
- **THEN** one scrobble record carries `PlayCount=100001` and advances the checkpoint by one.

### Requirement: Recording lookup artwork
Recording lookups SHALL use the first listed release for artwork, because recording responses carry no front-cover signal.

#### Scenario: Recording with releases
- **WHEN** a recording lists a release
- **THEN** its artwork URL names that release.
