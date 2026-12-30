package email

import (
	"embed"

	"github.com/localitas/localitas-go/assets"
)

// staticFS is the app's own static files: the libraries its page loads,
// vendored under static/lib, so the page needs no CDN.
//
//go:embed static
var staticFS embed.FS

var staticFiles = assets.Handler(staticFS)
