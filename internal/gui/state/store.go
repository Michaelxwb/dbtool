package state

import "sync"

type Tab struct {
	ID    string
	Title string
	SQL   string
}

type Snapshot struct {
	ConnectedDB string
	Selected    string
	ActiveTabID string
	Tabs        []Tab
}

type Store struct {
	mu          sync.RWMutex
	connectedDB string
	selected    string
	activeTabID string
	tabs        []Tab
}

func New() *Store {
	return &Store{
		tabs: []Tab{{ID: "tab-1", Title: "SQL 1"}},
	}
}

func (s *Store) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := Snapshot{
		ConnectedDB: s.connectedDB,
		Selected:    s.selected,
		ActiveTabID: s.activeTabID,
		Tabs:        make([]Tab, len(s.tabs)),
	}
	copy(out.Tabs, s.tabs)
	return out
}

func (s *Store) SetConnectedDB(v string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.connectedDB = v
}

func (s *Store) SetSelected(v string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.selected = v
}

func (s *Store) AddTab(t Tab) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tabs = append(s.tabs, t)
	s.activeTabID = t.ID
}

func (s *Store) UpdateTabSQL(id string, sql string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tabs {
		if s.tabs[i].ID == id {
			s.tabs[i].SQL = sql
			return
		}
	}
}

func (s *Store) RemoveTab(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.tabs) == 1 {
		return
	}
	next := make([]Tab, 0, len(s.tabs)-1)
	for _, one := range s.tabs {
		if one.ID != id {
			next = append(next, one)
		}
	}
	if len(next) == 0 {
		return
	}
	s.tabs = next
	if s.activeTabID == id {
		s.activeTabID = s.tabs[len(s.tabs)-1].ID
	}
}

func (s *Store) SetActiveTab(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activeTabID = id
}
