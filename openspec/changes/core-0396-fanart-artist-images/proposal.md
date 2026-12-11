## Why

CORE-0396 (MUSIC-FANART-1). Artists show no picture: MusicBrainz serves no images and Cover Art
Archive covers releases only. fanart.tv carries artist thumbs, backgrounds, logos and banners keyed
by the artist's MusicBrainz ID. plugin-sdk v0.7.8 (CORE-4265) added entity-keyed enrichers,
multi-slot artwork on person kinds and a per-owner personal key, so this is now a declarative
bundle change.

## What Changes

- A `fanart-tv-artist` scraper: an entity-keyed enricher for the `artist` kind keyed on
  `musicbrainz-id`, through the documented v3 API only (`https://webservice.fanart.tv/v3`,
  `/music/{id}`). It fills `poster` (artistthumb), `backdrop` (artistbackground), `logo`
  (hdmusiclogo, else musiclogo) and `banner` (musicbanner), ranked first among artist enrichers.
- fanart.tv terms (owner 2026-12-11): the project key is the server-scoped `fanart-tv-api-key`
  setup credential, sent as `api_key`; it is never committed. The optional personal key
  `fanart-tv-personal-key` is sent as `client_key` beside it and omitted while unset. Without a
  project key the scraper is skipped (`OptionalAuth`). The scraper declares fanart.tv attribution
  with a link to https://fanart.tv, which clients show with the images.
- No bulk prefetch: core looks an artist up only after identification and on its refresh interval
  (core CORE-4265), never per scan.

## Not in this change

- TheAudioDB: its free key may not be used by apps published to an app store, and its keyed v2 API
  could not be verified. Adding it needs an owner decision on a paid key.
- Album disc art: fanart.tv returns album images under an object keyed by the release-group MBID,
  which a scraper path cannot address.

## Impact

- Bundle data only. No wire or contract change.
