package app

import (
	"testing"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/access"
)

func TestSummaryOfCountsOnlyLiveActivity(t *testing.T) {
	state := State{
		Totals: TotalsView{Items: 2, Files: 9, BytesText: "80 MB"},
		Share:  ShareView{Status: string(StatusLive), StatusText: "Compartiendo"},
		Visitors: []VisitorView{
			{Online: true}, {Online: false}, {Online: true},
		},
		Transfers: []TransferView{
			{Status: "active"}, {Status: "done"}, {Status: "cancelled"},
		},
	}

	summary := summaryOf(state)
	if summary.Online != 2 {
		t.Errorf("visitantes en línea: esperaba 2, hay %d", summary.Online)
	}
	if summary.Active != 1 {
		t.Errorf("descargas activas: esperaba 1, hay %d", summary.Active)
	}
	if summary.Files != 9 || summary.BytesText != "80 MB" {
		t.Errorf("totales mal copiados: %+v", summary)
	}
}

func TestContentLine(t *testing.T) {
	cases := []struct {
		name    string
		summary Summary
		want    string
	}{
		{"vacío", Summary{}, "Nada compartido todavía"},
		{
			// One loose file: repeating the file count would add nothing.
			"un archivo suelto",
			Summary{Items: 1, Files: 1, BytesText: "180 KB"},
			"1 elemento · 180 KB",
		},
		{
			// A folder makes the file count meaningful.
			"carpeta con varios archivos",
			Summary{Items: 2, Files: 12, BytesText: "80 MB"},
			"2 elementos · 12 archivos · 80 MB",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.summary.ContentLine(); got != testCase.want {
				t.Errorf("esperaba %q, hubo %q", testCase.want, got)
			}
		})
	}
}

func TestActivityLine(t *testing.T) {
	cases := []struct {
		name    string
		summary Summary
		want    string
	}{
		{
			"aún no comparte",
			Summary{Status: StatusStarting, StatusText: "Creando el enlace…"},
			"Creando el enlace…",
		},
		{
			"compartiendo sin nadie",
			Summary{Status: StatusLive},
			"Compartiendo · nadie conectado",
		},
		{
			"con visitantes",
			Summary{Status: StatusLive, Online: 3},
			"Compartiendo · 3 viendo",
		},
		{
			"con visitantes y descargas",
			Summary{Status: StatusLive, Online: 2, Active: 1},
			"Compartiendo · 2 viendo · 1 transferencia",
		},
		{
			"varias descargas",
			Summary{Status: StatusLive, Online: 2, Active: 4},
			"Compartiendo · 2 viendo · 4 transferencias",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := testCase.summary.ActivityLine(); got != testCase.want {
				t.Errorf("esperaba %q, hubo %q", testCase.want, got)
			}
		})
	}
}

func TestTooltipFallsBackToStatus(t *testing.T) {
	idle := Summary{Status: StatusIdle, StatusText: "Listo"}
	if got := idle.Tooltip(); got != "File Transfer Easy · Listo" {
		t.Errorf("tooltip inesperado: %q", got)
	}

	live := Summary{Status: StatusLive, Online: 1}
	if got := live.Tooltip(); got != "File Transfer Easy · Compartiendo · 1 viendo" {
		t.Errorf("tooltip inesperado: %q", got)
	}
}

func TestTrayAvailability(t *testing.T) {
	for _, step := range []struct {
		s                             Summary
		start, stop, local, preparing bool
	}{
		{Summary{Status: StatusIdle}, false, false, false, false},
		{Summary{Status: StatusIdle, Receiving: true}, true, false, false, false},
		{Summary{Status: StatusStopped, Items: 1}, true, false, false, false},
		{Summary{Status: StatusChecking, LANURL: "lan"}, false, true, true, true},
		{Summary{Status: StatusError, Items: 1, LANURL: "lan"}, true, true, true, false},
		{Summary{Status: StatusError, Items: 1}, true, false, false, false},
		{Summary{Status: StatusLive, URL: "lan", LANURL: "lan", LocalOnly: true}, false, true, false, false},
		{Summary{Status: StatusLive, URL: "public", LANURL: "lan"}, false, true, true, false},
		{Summary{Status: StatusStopping, LANURL: "lan"}, false, false, false, false},
	} {
		s := step.s
		if s.CanStart() != step.start || s.CanStop() != step.stop || s.CanCopyLocal() != step.local || s.IsPreparing() != step.preparing {
			t.Errorf("wrong tray actions for %+v", s)
		}
	}
}

func TestApprovalQueueShowsOldestPendingWithLocalizedControls(t *testing.T) {
	state := State{Requests: []access.Request{
		{ID: "new", Status: "pending", IP: "192.0.2.1"},
		{ID: "old", Status: "pending", IP: "192.0.2.2", Name: "Ana"},
		{ID: "past", Status: "approved"},
	}}
	state.Settings.Language = "en"
	s := summaryOf(state)
	n := s.Approval()
	if s.PendingCount != 2 || n.ID != "old" || n.IP != "192.0.2.2" || n.Name != "Ana" || n.Accept != "Accept" || n.Reject != "Reject" || n.Title != "Access requests (2)" {
		t.Fatalf("notification: %+v", n)
	}
	state.Requests[1].Status = "denied"
	state.Settings.Language = "ar"
	n = summaryOf(state).Approval()
	if n.ID != "new" || n.Name != "" || n.IP != "192.0.2.1" || n.Direction != "rtl" {
		t.Fatalf("next: %+v", n)
	}
	state.Requests = nil
	if summaryOf(state).Approval().ID != "" {
		t.Fatal("phantom notification")
	}
}
