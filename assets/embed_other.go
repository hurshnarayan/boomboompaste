//go:build !windows && !darwin

package assets

import "embed"

var EmbeddedRuntime embed.FS
