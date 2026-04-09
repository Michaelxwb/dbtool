package state

import "testing"

func TestStoreTabsLifecycle(t *testing.T) {
	s := New()
	snap := s.Snapshot()
	if len(snap.Tabs) != 1 {
		t.Fatalf("tabs=%d want=1", len(snap.Tabs))
	}

	s.AddTab(Tab{ID: "tab-2", Title: "SQL 2"})
	s.UpdateTabSQL("tab-2", "select 1")
	s.SetSelected("users")
	s.SetConnectedDB("/tmp/app.db")
	s.SetActiveTab("tab-2")
	s.RemoveTab("tab-1")

	got := s.Snapshot()
	if got.ActiveTabID != "tab-2" {
		t.Fatalf("active=%q", got.ActiveTabID)
	}
	if got.ConnectedDB != "/tmp/app.db" {
		t.Fatalf("connected=%q", got.ConnectedDB)
	}
	if got.Selected != "users" {
		t.Fatalf("selected=%q", got.Selected)
	}
	if len(got.Tabs) != 1 || got.Tabs[0].SQL != "select 1" {
		t.Fatalf("tabs=%+v", got.Tabs)
	}
}
