package static

import _ "embed"

//go:embed icon_default.png
var IconDefault []byte

//go:embed icon_running.png
var IconRunning []byte

//go:embed icon_inactive.png
var IconInactive []byte
