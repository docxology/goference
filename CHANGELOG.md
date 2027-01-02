# Changelog

All notable changes to `goference` are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and
[Calendar Versioning](https://calver.org/).

## [Unreleased]

### Fixed

- Render a belief evolution PNG for a one-sample history without panicking.

- Reject stale manuscript renders when the configuration or bibliography changes.
- Report malformed render manifests and missing source or output digest maps.

- Average conditional observation entropies under the current belief when
  scoring actions. This can change the selected action.
- Use the applied action for prediction and deterministic observation selection
  in the CLI. Equal probabilities follow the configured observation order.
- Propagate beliefs alongside hidden states in navigation and exploration.
  The reports record simulated outcomes, including actual goal arrival.
- Align the CodeMeta license with the MIT license and citation.

## [2026.12.29] (planned)

### Changed

- Adopt calendar versions for development. Keep existing release identifiers.

## [0.1.0] - 2026-12-26

### Added

- Docxology public-repository standard surfaces: `docs/`, `docs/manuscript/`,
  `docs/api/`, `docs/guides/`, verification notes, citation metadata, tests/CI
  baseline, and version alignment.
