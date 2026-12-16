//go:build !js

package rt

import "embed"

// Sources is the same runtime used by the CLI. Native builds require no checkout.
//
//go:embed runtime.go data.go driver.go
var Sources embed.FS
