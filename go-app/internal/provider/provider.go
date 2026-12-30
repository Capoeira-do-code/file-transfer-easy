// Package provider defines the internet services selectable in desktop settings.
// A provider ID never doubles as a network address supplied by the UI.
package provider

const (
	Cloudflare = "cloudflare"
	Pinggy     = "pinggy"
	Localhost  = "localhost.run"
)

func Name(id string) string {
	switch id {
	case Cloudflare:
		return "Cloudflare"
	case Pinggy:
		return "Pinggy"
	case Localhost:
		return "localhost.run"
	}
	return ""
}
