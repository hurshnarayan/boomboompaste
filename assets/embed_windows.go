//go:build windows

package assets

import "embed"

//go:embed upscayl/upscayl-bin.exe models/*.bin models/*.param
var EmbeddedRuntime embed.FS
