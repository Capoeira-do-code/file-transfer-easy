package app

import (
	"fmt"
	"strings"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/i18n"
)

// summaryOf condenses a full snapshot into what the tray menu shows.
func summaryOf(state State) Summary {
	summary := Summary{
		Language:   state.Settings.Language,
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
	// Requests arrive newest first. Show the oldest pending one until
	// resolved, even when its name changes or more requests arrive.
	for _, r := range state.Requests {
		if r.Status == "pending" {
			summary.Pending = r
			summary.PendingCount++
		}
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

func (s Summary) Text(key string) string { return i18n.Text(s.Language, key) }

// ContentLine describes what is being shared, e.g. "3 elementos · 12 archivos · 80 MB".
func (s Summary) ContentLine() string {
	if s.Items == 0 {
		if s.Receiving {
			return s.Text("Recepción de archivos activada")
		}
		return s.Text("Nada compartido todavía")
	}

	parts := []string{s.plural(s.Items, "elemento", "elementos")}
	// The file count only adds information once a folder is involved.
	if s.Files != s.Items {
		parts = append(parts, s.plural(s.Files, "archivo", "archivos"))
	}
	parts = append(parts, s.BytesText)
	return strings.Join(parts, " · ")
}

// ActivityLine describes the share status and who is on the other end.
func (s Summary) ActivityLine() string {
	if s.Status == StatusError && s.CanCopyLocal() {
		return s.Text("Solo disponible en la red local")
	}
	if s.Status != StatusLive {
		return s.Text(s.StatusText)
	}

	title := s.Text("Compartiendo")
	if s.LocalOnly {
		title = s.Text("Red local")
	}
	parts := []string{title}
	if s.Online > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", s.Online, s.Text("viendo")))
	}
	if s.Active > 0 {
		parts = append(parts, s.plural(s.Active, "transferencia", "transferencias"))
	}
	if len(parts) == 1 {
		return title + " · " + s.Text("nadie conectado")
	}
	return strings.Join(parts, " · ")
}

// Tooltip is the hover text for the tray icon.
func (s Summary) Tooltip() string {
	if s.Pending.ID != "" {
		return s.Approval().Title + " · " + s.Pending.IP
	}
	return "File Transfer Easy · " + s.ActivityLine()
}

func (s Summary) plural(count int, one, many string) string {
	if count == 1 {
		return fmt.Sprintf("%d %s", count, s.Text(one))
	}
	return fmt.Sprintf("%d %s", count, s.Text(many))
}

// Approval contains only the data needed by the two tray implementations.
// Actions are bound to ID, never to an IP address or a position in the queue.
type Approval struct {
	ID, Name, IP, Title, Accept, Reject, Language, Direction string
}

func (s Summary) Approval() Approval {
	title := s.Text("Solicitud de acceso")
	if s.PendingCount > 1 {
		title = fmt.Sprintf("%s (%d)", s.Text("Solicitudes de acceso"), s.PendingCount)
	}
	language := s.Language
	if language == "" {
		language = "es"
	}
	return Approval{ID: s.Pending.ID, Name: s.Pending.Name, IP: s.Pending.IP, Title: title,
		Accept: s.Text("Aceptar"), Reject: s.Text("Rechazar"), Language: language, Direction: i18n.Direction(language)}
}

func (a *App) TrayApproval() Approval { return summaryOf(a.Snapshot()).Approval() }
