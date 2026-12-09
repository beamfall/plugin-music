# player-spec Specification

## Purpose

The Player Specs this plugin declares, which tell core and the clients how the player presents its Media (ADR-0246).

## Requirements

### Requirement: The bundle declares its Player Spec

This plugin SHALL declare a Player Spec (`track`) with `schemaVersion` 1 and an explicit `requiredCapabilities`: the `audio-track` host preset: lyrics and visualizer controls, the up-next queue and track-by-track Left/Right. The specs SHALL pass the plugin-sdk validator with no diagnostics.

#### Scenario: Play a track

- **WHEN** a client resolves the Player Spec for a track
- **THEN** the player offers lyrics, visualizer and up-next controls
