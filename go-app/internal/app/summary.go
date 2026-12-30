package app

import (
	"fmt"
	"strings"
)

// summaryOf condenses a full snapshot into what the tray menu shows.
func summaryOf(state State) Summary {
	summary := Summary{
		Status:     ShareStatus(state.Share.Status),
		StatusText: state.Share.StatusText,
		URL:        state.Share.URL,
		LANURL:     state.Share.LanURL,
		Items:      state.Totals.Items,
		Files:      state.Totals.Files,
		BytesText:  state.Totals.BytesText,
		Receiving:  state.Settings.UploadsEnabled,
		LocalOnly:  state.Settings.LocalOnly,
	}
	for _, visitor := range state.Visitors {
		if visitor.Online {
			summary.Online++
		}
	}
	for _, transfer := range state.Transfers {
		if transfer.Status == "active" {
			summary.Active++
		}
	}
	return summary
}

// The UI and native menus distinguish a usable LAN fallback from a
// failed startup with no server. Don't offer to copy a stale link.
func (s Summary) IsPreparing() bool {
	switch s.Status {
	case StatusPreparing, StatusInstalling, StatusStarting, StatusChecking:
		return true
	}
	return false
}

func (s Summary) CanStart() bool {
	return (s.Items > 0 || s.Receiving) &&
		(s.Status == StatusIdle || s.Status == StatusStopped || s.Status == StatusError)
}

func (s Summary) CanStop() bool {
	return s.IsPreparing() || s.Status == StatusLive || (s.Status == StatusError && s.LANURL != "")
}

func (s Summary) CanCopyLocal() bool {
	return s.CanStop() && s.LANURL != "" && s.LANURL != s.URL && s.Status != StatusPreparing
}

// ContentLine describes what is being shared, e.g. "3 elementos · 12 archivos · 80 MB".
func (s Summary) ContentLine() string {
	if s.Items == 0 {
		if s.Receiving {
			return "Recepción de archivos activada"
		}
		return "Nada compartido todavía"
	}

	parts := []string{plural(s.Items, "elemento", "elementos")}
	// The file count only adds information once a folder is involved.
	if s.Files != s.Items {
		parts = append(parts, plural(s.Files, "archivo", "archivos"))
	}
	parts = append(parts, s.BytesText)
	return strings.Join(parts, " · ")
}

// ActivityLine describes the share status and who is on the other end.
func (s Summary) ActivityLine() string {
	if s.Status == StatusError && s.CanCopyLocal() {
		return "Solo disponible en la red local"
	}
	if s.Status != StatusLive {
		return s.StatusText
	}

	title := "Compartiendo"
	if s.LocalOnly {
		title = "Red local"
	}
	parts := []string{title}
	if s.Online > 0 {
		parts = append(parts, fmt.Sprintf("%d viendo", s.Online))
	}
	if s.Active > 0 {
		parts = append(parts, plural(s.Active, "transferencia", "transferencias"))
	}
	if len(parts) == 1 {
		return title + " · nadie conectado"
	}
	return strings.Join(parts, " · ")
}

// Tooltip is the hover text for the tray icon.
func (s Summary) Tooltip() string {
	return "File Transfer Easy · " + s.ActivityLine()
}

func plural(count int, one, many string) string {
	if count == 1 {
		return fmt.Sprintf("%d %s", count, one)
	}
	return fmt.Sprintf("%d %s", count, many)
}
