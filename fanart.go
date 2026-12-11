package music

import sdk "github.com/beamfall/plugin-sdk"

// fanart.tv artist images (CORE-0396). fanart.tv's terms bind this
// declaration (owner 2026-12-11): only the documented v3 API, the project key
// as server configuration and never in code, an optional personal key sent as
// client_key beside it, visible credit with a link, and no bulk prefetch —
// core looks an artist up after identification and on its refresh interval
// only.
const (
	// FanartTVArtistScraperID is the artist-image enricher.
	FanartTVArtistScraperID = "fanart-tv-artist"
	// FanartTVAPIKeyRef holds the server's fanart.tv project key.
	FanartTVAPIKeyRef = "fanart-tv-api-key"
	// FanartTVPersonalKeyRef holds the owner's optional personal key.
	FanartTVPersonalKeyRef = "fanart-tv-personal-key"
)

// fanartTVSignupURL is where both the project key and a personal key are
// requested.
const fanartTVSignupURL = "https://fanart.tv/get-an-api-key/"

// fanartTVArtistScraper declares the entity-keyed enricher that fills an
// artist's poster, backdrop, logo and banner from GET /v3/music/{mbid}. It
// identifies no Media. Without a project key it is skipped (OptionalAuth).
// Ranked first, it replaces identification art but never local artwork or
// the owner's own picks.
func fanartTVArtistScraper() sdk.ScraperSpec {
	return sdk.ScraperSpec{
		ID:             FanartTVArtistScraperID,
		DisplayName:    sdk.L("fanart.tv"),
		Kind:           "http-json",
		Endpoint:       "https://webservice.fanart.tv/v3",
		LookupTemplate: "/music/{id}",
		AuthRef:        FanartTVAPIKeyRef,
		AuthStyle:      "query:api_key",
		OptionalAuth:   true,
		CredentialHelp: &sdk.CredentialHelp{
			Label:     sdk.LocaleString{"en": "fanart.tv project API key", "fr": "Clé d'API de projet fanart.tv"},
			HelpURL:   fanartTVSignupURL,
			HelpLabel: sdk.LocaleString{"en": "Get a fanart.tv API key", "fr": "Obtenir une clé d'API fanart.tv"},
		},
		ClientAuth: &sdk.ClientAuthSpec{
			AuthRef:   FanartTVPersonalKeyRef,
			AuthStyle: "query:client_key",
			CredentialHelp: &sdk.CredentialHelp{
				Label:     sdk.LocaleString{"en": "Personal fanart.tv key", "fr": "Clé personnelle fanart.tv"},
				HelpURL:   fanartTVSignupURL,
				HelpLabel: sdk.LocaleString{"en": "Get a personal fanart.tv key", "fr": "Obtenir une clé personnelle fanart.tv"},
			},
		},
		// Pace lookups well under one a second
		// per server.
		MinRequestIntervalMS: 500,
		Attribution: &sdk.Attribution{
			Text: sdk.LocaleString{"en": "Artist images from fanart.tv", "fr": "Images d'artistes de fanart.tv"},
			URL:  "https://fanart.tv",
		},
		EntityEnrichment: &sdk.EntityEnrichmentSpec{
			Kind:     "artist",
			KeyField: "musicbrainz-id",
			// Each image list is ordered by fanart.tv; the first entry wins.
			ArtworkMap: map[string]string{
				"poster":   "artistthumb.0.url",
				"backdrop": "artistbackground.0.url",
				"logo":     "hdmusiclogo.0.url||musiclogo.0.url",
				"banner":   "musicbanner.0.url",
			},
			ArtworkPrecedence: 1,
		},
	}
}

// fanartTVCredentialFields offers the project key and the personal key as
// optional server-scoped secrets. Their refs are the scraper's AuthRef and
// ClientAuth AuthRef, so one stored value serves both.
func fanartTVCredentialFields() []sdk.LibrarySetupField {
	degraded := sdk.LocaleString{"en": "No fanart.tv artist images", "fr": "Pas d'images d'artistes fanart.tv"}
	field := func(ref string, label, description sdk.LocaleString) sdk.LibrarySetupField {
		return sdk.LibrarySetupField{
			Name:        ref,
			Type:        sdk.SetupFieldSecret,
			Label:       label,
			Description: description,
			Advanced:    true,
			Secret:      true,
			Credential: &sdk.SetupCredential{
				Ref:         ref,
				Scope:       sdk.CredentialScopeServer,
				SignupURL:   fanartTVSignupURL,
				SignupLabel: sdk.LocaleString{"en": "Get a fanart.tv API key", "fr": "Obtenir une clé d'API fanart.tv"},
				Degraded:    degraded,
			},
		}
	}
	return []sdk.LibrarySetupField{
		field(FanartTVAPIKeyRef,
			sdk.LocaleString{"en": "fanart.tv API key", "fr": "Clé d'API fanart.tv"},
			sdk.LocaleString{
				"en": "Optional. The server's fanart.tv project key turns on artist images. Stored write-only.",
				"fr": "Facultatif. La clé de projet fanart.tv du serveur active les images d'artistes. Stockée en écriture seule.",
			}),
		field(FanartTVPersonalKeyRef,
			sdk.LocaleString{"en": "Personal fanart.tv key", "fr": "Clé personnelle fanart.tv"},
			sdk.LocaleString{
				"en": "Optional. Your personal fanart.tv key, sent with the project key, gets you newer images sooner. Stored write-only.",
				"fr": "Facultatif. Votre clé personnelle fanart.tv, envoyée avec la clé de projet, donne accès plus tôt aux nouvelles images. Stockée en écriture seule.",
			}),
	}
}
