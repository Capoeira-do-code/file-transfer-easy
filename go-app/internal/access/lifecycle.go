package access

// RevokeSessions retires browser permissions with their sharing session. Cookie
// paths alone cannot prevent a client replaying an old approval on a new link.
// Host settings, password hashes, names and visitor history remain unchanged.
func (m *Manager) RevokeSessions() {
	m.mu.Lock()
	m.revokeLocked()
	m.requests = make(map[string]Request)
	m.mu.Unlock()
	m.changed()
}

// RevokeLink retires an internet attempt without interrupting an approved
// visitor using the independent local link.
func (m *Manager) RevokeLink(link string) {
	m.mu.Lock()
	for id, session := range m.sessions {
		if session.Link == link {
			delete(m.requests, session.RequestID)
			delete(m.sessions, id)
		}
	}
	m.mu.Unlock()
	m.changed()
}
