![Banner](doc/go_warframe_data_tools_banner.jpg)

# Warframe Data Tools

Go utilities to fetch and decode data from Warframe Public Export.

## What is Public Export

Public Export is the endpoint family used by Warframe services and tools to expose game data as JSON manifests.

- Root index (language specific, LZMA compressed):
  - `https://origin.warframe.com/PublicExport/index_<language>.txt.lzma`
- Manifest/content host (hashed asset names):
  - `http://content.warframe.com/PublicExport/Manifest/<asset_location>`

The index contains hashed filenames like `ExportWeapons_en.json!00_...`.
Those hashes change when the underlying content changes, so clients should refresh the index frequently to discover the latest manifest URLs.

Reference: [WARFRAME Wiki - Public Export](https://wiki.warframe.com/w/Public_Export)

## Current implementation

This repository currently implements the following flow:

1. Download `index_en.txt.lzma` from the origin host.
2. Decompress the response with LZMA.
3. Parse index entries and find a manifest by prefix (for example, `ExportManifest`).
4. Build the content URL under `/PublicExport/Manifest/`.
5. Fetch and decode the JSON payload.

Implemented code paths:

- `GetIndex(ctx)`
  - Fetches and decompresses `index_en.txt.lzma`
  - Returns the parsed `Index`
- `Index.GetURL(key)`
  - Resolves the hashed manifest URL for a given export key
- `GetExport[T](index, key)`
  - Generic JSON fetch/decode for supported exported types

## Data model currently supported

The typed model currently includes:

- `Manifest`
  - `Manifest []ManifestItems`
- `ManifestItems`
  - `uniqueName`
  - `textureLocation`

This matches `ExportManifest.json`, which can be used to build image URLs by appending `textureLocation` to:

- `http://content.warframe.com/PublicExport/`

## Example

Running the project executes:

1. `GetIndex(...)`
2. `GetExport(index, "Manifest")`
3. Prints decoded `Manifest` data

## Available language indexes

The API supports multiple language indexes, including:

- `en`, `de`, `es`, `fr`, `it`, `ja`, `ko`, `pl`, `pt`, `ru`, `tc`, `th`, `tr`, `uk`, `zh`

Current code is hardcoded to `en`.

## Notes

- Origin index should be requested over HTTPS.
- Content manifests can be requested over HTTP or HTTPS.
- Hashed assets are cache friendly because new content is published with new hash suffixes.

## References

- [Public Export Wiki Page](https://wiki.warframe.com/w/Public_Export)
- [Profile data sample](https://api.warframe.com/cdn/getProfileViewingData.php?playerId=6658a9d905d7195e3605c05a)

## Implementation checklist

- [x] Fetch and decompress language index (`index_en.txt.lzma`)
- [x] Resolve hashed manifest URL from index lines
- [x] Decode `ExportManifest.json` into typed structs
- [ ] Support selecting language dynamically (not only `en`)
- [ ] Add typed models for additional exports (`ExportWeapons`, `ExportWarframes`, `ExportUpgrades`, etc.)
- [ ] Add context support and timeout handling to all network requests (including export fetch)
- [ ] Add retry/backoff for transient HTTP failures
- [ ] Validate and normalize index parsing (line endings, empty lines, malformed entries)
- [ ] Add tests for index parsing, URL resolution, and export decoding
- [ ] Add CLI flags for export key, language, and output format
- [ ] Add optional caching layer for index and fetched manifests
- [ ] Add examples/docs for image URL extraction from `textureLocation`

