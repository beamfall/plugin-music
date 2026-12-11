## ADDED Requirements

### Requirement: Artist images come from fanart.tv under its terms

The bundle SHALL declare a fanart.tv enricher for the `artist` kind, keyed on the artist's
MusicBrainz ID, that requests only `https://webservice.fanart.tv/v3/music/{id}`, sends the
server-configured project key as `api_key` and the optional personal key as `client_key`, declares
fanart.tv attribution linking to https://fanart.tv, and fills the artist's poster, backdrop, logo
and banner slots.

#### Scenario: Artist lookup

- **WHEN** an artist with MusicBrainz ID `{id}` is enriched
- **THEN** the only request is `GET https://webservice.fanart.tv/v3/music/{id}` with `api_key` and `client_key` in the query
- **AND** the first artistthumb, artistbackground, hdmusiclogo and musicbanner URLs fill poster, backdrop, logo and banner

#### Scenario: Standard-definition logo fallback

- **WHEN** the lookup has no hdmusiclogo but has a musiclogo
- **THEN** the musiclogo URL fills the logo slot

#### Scenario: No project key

- **WHEN** the server has no fanart.tv project key
- **THEN** the enricher is optional and is skipped without failing a scan

### Requirement: fanart.tv keys are configuration, never code

The project key and the personal key SHALL be optional server-scoped setup credentials whose refs
match the scraper's AuthRef and ClientAuth AuthRef; the bundle SHALL carry no key value.

#### Scenario: Setup credentials

- **WHEN** the music library type's setup fields are read
- **THEN** `fanart-tv-api-key` and `fanart-tv-personal-key` are optional secret fields with server-scoped credentials
