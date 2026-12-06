//go:build darwin

package assets

import "embed"

//go:embed upscayl/upscayl-bin models/*.bin models/*.param
var EmbeddedRuntime embed.FS
