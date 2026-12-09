package music

import sdk "github.com/beamfall/plugin-sdk"

// playerSpecs declares how the player presents a track (ADR-0246): the
// audio-track host preset, which carries the lyrics and visualizer controls,
// the up-next queue and track-by-track Left/Right. It selects every play.
func playerSpecs() []sdk.PlayerSpec {
	return []sdk.PlayerSpec{{
		SchemaVersion:        sdk.PlayerSpecSchemaVersion,
		ID:                   "track",
		Extends:              "audio-track",
		RequiredCapabilities: []string{},
	}}
}
