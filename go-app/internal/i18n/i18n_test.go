package i18n

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestAllCatalogsCoverDesktopPublicAndTray(t *testing.T) {
	reference := messages("en")
	if len(reference) == 0 || !Supported("es") {
		t.Fatal("missing source languages")
	}
	files, err := catalogs.ReadDir("locales")
	if err != nil || len(files)+1 != len(names) {
		t.Fatalf("catalogs %d, names %d: %v", len(files), len(names), err)
	}
	for language, name := range names {
		if name == "" || Browser(language, "") != language {
			t.Errorf("unselectable language %q", language)
		}
		if language == "es" {
			continue
		}
		d := messages(language)
		if len(d) != len(reference) {
			t.Errorf("%s has %d messages, want %d", language, len(d), len(reference))
		}
		for key := range reference {
			if strings.Contains(d[key], "://") || strings.Contains(d[key], "www.") {
				t.Errorf("%s unexpected URL in %q", language, key)
			}
			if strings.HasSuffix(key, " (HTTP") && !strings.HasSuffix(d[key], " (HTTP") {
				t.Errorf("%s broken HTTP status in %q", language, key)
			}
			if strings.TrimSpace(d[key]) == "" {
				t.Errorf("%s missing %q", language, key)
			}
		}
		for _, pair := range [][2]string{{"Aceptar", "Rechazar"}, {"Activado", "Desactivado"}, {"Bloquear", "Desbloquear"}, {"Compartir", "Dejar de compartir"}} {
			if strings.EqualFold(d[pair[0]], d[pair[1]]) {
				t.Errorf("%s has identical actions %q, %q", language, pair[0], pair[1])
			}
		}
	}
	// The clients deliberately call tr only for authored labels.
	pattern := regexp.MustCompile(`\btr\((?:'([^']+)'|"([^"]+)")\)`)
	for _, area := range []string{"frontend", "public"} {
		data, err := os.ReadFile(filepath.Join("..", "..", area, "app.js"))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range pattern.FindAllStringSubmatch(string(data), -1) {
			key := strings.TrimSpace(m[1] + m[2])
			if reference[key] == "" {
				t.Errorf("%s missing %q", area, key)
			}
		}
	}
}

func TestBrowserLanguageAndSafeInjection(t *testing.T) {
	for _, tc := range []struct{ choice, header, want string }{
		{"", "", "es"}, {"", "pt-BR,fr;q=0.9", "pt"}, {"es", "en", "es"},
		{"", "fr;q=0.2, de-AT;q=0.8", "de"}, {"", "fr;q=0,xx,ja-JP;q=0.4", "ja"},
		{"zh-Hant-HK", "zh", "zh-TW"}, {"zh-CN", "en", "zh"}, {"", "xx", "en"},
		{"../../x", "en-US", "en"}, {"iw", "de", "he"}, {"no-NO", "", "nb"},
	} {
		if got := Browser(tc.choice, tc.header); got != tc.want {
			t.Errorf("%+v: %q", tc, got)
		}
	}
	const template = `<html lang="es"><body><!--locale--></body></html>`
	html := Page(template, "ar")
	if !strings.Contains(html, `lang="ar" dir="rtl"`) || !strings.Contains(html, Text("ar", "Aceptar")) || strings.Count(html, "</script>") != 1 {
		t.Fatal("missing localization or unsafe script")
	}
	if strings.Contains(Page(template, `"><script>danger()`), "danger") {
		t.Error("untrusted locale inserted")
	}
}
