package email

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/localitas/localitas-go/assettest"
)

// The app loads nothing from another host: no template, script or Go file
// names one, each static/ path named is a file it embeds, and each vendored
// library sits beside its license at its version.
func TestAssets_NothingLoadsFromAnotherHost(t *testing.T) {
	assettest.NoExternalLoads(t, ".")
	assettest.StaticPathsExist(t, ".")
	assettest.LibrariesLicensed(t, staticFS)
}

// The index page, served by the app's routes under core's proxy prefix,
// loads every script and stylesheet from the app.
func TestAssets_TheIndexPageLoadsOnlyFromTheApp(t *testing.T) {
	const base = "/apps/ext/email/"
	mux := http.NewServeMux()
	(&App{BasePath: base}).RegisterRoutes(mux)
	srv := httptest.NewServer(http.StripPrefix(strings.TrimSuffix(base, "/"), mux))
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL + base)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: %d", base, resp.StatusCode)
	}
	loaded := assettest.PageLoadsOnlyFrom(t, srv.Client(), srv.URL, base, string(page), staticFS)
	for _, want := range []string{
		"static/lib/lucide@1.96.0/lucide.min.js",
		"static/lib/tailwindcss@2.2.19/tailwind.min.css",
	} {
		if !slices.Contains(loaded, want) {
			t.Errorf("the page does not load %s from the app; it loads %v", want, loaded)
		}
	}
}
