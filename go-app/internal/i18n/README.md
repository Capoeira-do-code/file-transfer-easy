# Translating File Transfer Easy

The keys in `locales/en.json` are the original Spanish UI literals. Spanish uses
the keys directly. Each other catalog is a UTF-8 JSON object with the same keys.
`languages.json` maps supported language tags to their native display names.

For new text, add the same key to each catalog. Static labels and accessibility
attributes are translated when the page loads. Use `tr(...)` in either client
and `i18n.Text(...)` in Go for dynamic UI text. Keep names, paths, custom titles,
protocol values and keyboard shortcuts out of translation lookups.

These catalogs include translations generated locally with NLLB-200 distilled
600M and manual edits, particularly for access decisions. The application
contains only the resulting strings. It never loads a translation model or
contacts a translation service. Corrections from native speakers are welcome.

Run `go test ./internal/i18n` and `node scripts/test-sharing-features.mjs` from
`go-app` to check catalog coverage and independent language selection.
