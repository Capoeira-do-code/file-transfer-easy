// Package i18n serves embedded translations. Spanish UI literals are stable
// lookup keys. No user content or network access is needed to translate them.
package i18n

import (
	"embed"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
)

//go:embed locales/*.json
var catalogs embed.FS

//go:embed languages.json
var languages []byte

//go:embed page.js
var script string

var names map[string]string
var cache sync.Map

func init() {
	if err := json.Unmarshal(languages, &names); err != nil {
		panic(err)
	}
}

func Supported(code string) bool { return names[code] != "" }

func messages(code string) map[string]string {
	if code == "" || code == "es" || !Supported(code) {
		return nil
	}
	if v, ok := cache.Load(code); ok {
		return v.(map[string]string)
	}
	data, err := catalogs.ReadFile("locales/" + code + ".json")
	var result map[string]string
	if err != nil || json.Unmarshal(data, &result) != nil {
		return nil
	}
	cache.Store(code, result)
	return result
}

func Text(code, key string) string {
	if s := messages(code)[key]; s != "" {
		return s
	}
	return key
}

// Match common regional and legacy browser tags without guessing a language
// for an unsupported code (a later preference might be supported).
func match(tag string) string {
	tag = strings.ToLower(strings.TrimSpace(tag))
	base, region, _ := strings.Cut(tag, "-")
	switch base {
	case "zh":
		if strings.HasPrefix(region, "hant") || region == "tw" || region == "hk" || region == "mo" {
			return "zh-TW"
		}
	case "no":
		base = "nb"
	case "iw":
		base = "he"
	case "in":
		base = "id"
	case "fil":
		base = "tl"
	}
	if Supported(base) {
		return base
	}
	return ""
}

func Browser(choice, header string) string {
	if code := match(choice); code != "" && Supported(code) {
		return code
	}
	if header == "" {
		return "es"
	}
	best, quality := "en", 0.0
	for _, part := range strings.Split(header, ",") {
		tag, params, weighted := strings.Cut(part, ";")
		weight := 1.0
		if weighted {
			value, ok := strings.CutPrefix(strings.TrimSpace(params), "q=")
			if !ok {
				continue
			}
			var err error
			if weight, err = strconv.ParseFloat(value, 64); err != nil || weight > 1 {
				continue
			}
		}
		if code := match(tag); code != "" && Supported(code) && weight > quality {
			best, quality = code, weight
		}
	}
	return best
}

func Direction(code string) string {
	switch code {
	case "ar", "he", "fa", "ur", "ps":
		return "rtl"
	}
	return "ltr"
}

// Page runs before either client renders API data. json.Marshal also escapes
// HTML delimiters, keeping catalog entries inside the inline script.
func Page(page, code string) string {
	if !Supported(code) {
		code = "es"
	}
	data, _ := json.Marshal(struct {
		Language string            `json:"language"`
		Names    map[string]string `json:"names"`
		Strings  map[string]string `json:"strings"`
	}{code, names, messages(code)})
	page = strings.Replace(page, `<html lang="es"`, `<html lang="`+code+`" dir="`+Direction(code)+`"`, 1)
	return strings.Replace(page, "<!--locale-->", "<script>("+script+")("+string(data)+");</script>", 1)
}
