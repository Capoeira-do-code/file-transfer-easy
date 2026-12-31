package uiserver

import (
	_ "embed"
	"html/template"
	"net/http"
)

//go:embed approval.html
var approvalHTML string

var approvalPage = template.Must(template.New("approval").Parse(approvalHTML))

func (s *Server) handleApproval(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
	if err := approvalPage.Execute(w, s.core.TrayApproval()); err != nil {
		s.core.Tracker.Logf("warn", "%s", err.Error())
	}
}
