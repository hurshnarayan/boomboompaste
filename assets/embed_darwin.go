//go:build darwin

package assets

import "embed"

//go:embed upscayl/upscayl-bin models/upscayl-lite-4x.bin models/upscayl-lite-4x.param
var EmbeddedRuntime embed.FS
