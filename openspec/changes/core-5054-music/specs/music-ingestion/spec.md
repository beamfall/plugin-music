## ADDED Requirements
### Requirement: Recording metadata integrity
The plugin SHALL preserve artist identifier positions, exclude content advisories from ratings, reject ignored Last.fm submissions and validate only selected Navidrome categories.

#### Scenario: Artist identifier missing
- **WHEN** the first artist has an empty identifier before another artist's identifier
- **THEN** the second identifier stays associated with the second artist.
