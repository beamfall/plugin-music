## ADDED Requirements
### Requirement: Recording metadata integrity
The plugin SHALL preserve artist identifier positions, exclude content advisories from ratings, reject ignored Last.fm submissions and validate only selected Navidrome categories.

#### Scenario: Artist identifier missing
- **WHEN** the first artist has an empty identifier before another artist's identifier
- **THEN** the second identifier stays associated with the second artist.

### Requirement: Music import and lookup fidelity
The plugin SHALL retain valid ordered playlist members, preserve validated artist IDs in order, expose MP4 content advisories separately from ratings, and require a positive front-cover signal before emitting artwork.

#### Scenario: A playlist mixes accessible and missing files
- **WHEN** a local playlist contains one missing file and one accessible recording
- **THEN** both import APIs return the accessible recording at its original position and report the skipped entry.

#### Scenario: Navidrome collection import
- **WHEN** only collections are selected
- **THEN** ordered track identities are included and unselected play counts do not consume the import budget.

#### Scenario: Generic track name
- **WHEN** an exact generic title matches but the candidate lacks a year
- **THEN** the score remains below the automatic match threshold.
