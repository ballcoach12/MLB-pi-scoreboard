package assets

import "embed"

// Static embeds for WASM/JS/CSS will be added here.
// Embed static directory (contains a README placeholder until real assets are added)
//
//go:embed static
var StaticFS embed.FS
