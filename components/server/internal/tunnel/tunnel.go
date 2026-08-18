// Package tunnel provides tunnel connection management for devbridged.
//
// A tunnel represents a persistent relay between a local port on the
// developer's machine and a remote endpoint accessible over the internet.
package tunnel

// Tunnel represents an active tunnel connection.
type Tunnel struct {
	ID       string
	LocalPort int
	RemotePort int
	Protocol  string // "tcp" or "udp"
}

// Manager manages active tunnel connections.
type Manager struct {
	tunnels map[string]*Tunnel
}

// NewManager creates a new tunnel manager.
func NewManager() *Manager {
	return &Manager{
		tunnels: make(map[string]*Tunnel),
	}
}

// Register adds a new tunnel to the manager.
func (m *Manager) Register(t *Tunnel) {
	m.tunnels[t.ID] = t
}

// Get retrieves a tunnel by ID.
func (m *Manager) Get(id string) (*Tunnel, bool) {
	t, ok := m.tunnels[id]
	return t, ok
}

// Remove deletes a tunnel from the manager.
func (m *Manager) Remove(id string) {
	delete(m.tunnels, id)
}
