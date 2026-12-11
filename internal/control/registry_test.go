package control

import (
	"testing"
	"time"
)

func newTestRegistry(staleAfter time.Duration) (*Registry, *time.Time) {
	reg := NewRegistry(staleAfter)
	current := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	reg.SetClock(func() time.Time { return current })
	return reg, &current
}

func TestRegisterAndGet(t *testing.T) {
	reg, _ := newTestRegistry(30 * time.Second)
	reg.Register(Registration{RadletID: "r1", Version: "0.1", Host: "h1"})

	got, ok := reg.Get("r1")
	if !ok {
		t.Fatal("expected radlet r1 to be found")
	}
	if got.Version != "0.1" || got.Host != "h1" {
		t.Errorf("unexpected radlet fields: %+v", got)
	}
	if !got.Healthy {
		t.Error("newly registered radlet should be healthy")
	}
}

func TestRegisterRefreshesExisting(t *testing.T) {
	reg, clock := newTestRegistry(30 * time.Second)
	reg.Register(Registration{RadletID: "r1", Version: "0.1"})
	*clock = clock.Add(5 * time.Second)
	reg.Register(Registration{RadletID: "r1", Version: "0.2"})

	if len(reg.List()) != 1 {
		t.Fatalf("expected 1 radlet, got %d", len(reg.List()))
	}
	got, _ := reg.Get("r1")
	if got.Version != "0.2" {
		t.Errorf("expected version 0.2, got %q", got.Version)
	}
}

func TestUpdateStatus(t *testing.T) {
	reg, _ := newTestRegistry(30 * time.Second)
	reg.Register(Registration{RadletID: "r1"})

	ok := reg.UpdateStatus("r1", StatusUpdate{
		Healthy:       true,
		RequestsTotal: 10,
		AcceptsTotal:  7,
		RejectsTotal:  3,
		LastError:     "none",
	})
	if !ok {
		t.Fatal("expected update to succeed")
	}
	got, _ := reg.Get("r1")
	if got.RequestsTotal != 10 || got.AcceptsTotal != 7 || got.RejectsTotal != 3 {
		t.Errorf("unexpected counters: %+v", got)
	}
}

func TestUpdateStatusUnknownRadlet(t *testing.T) {
	reg, _ := newTestRegistry(30 * time.Second)
	if reg.UpdateStatus("missing", StatusUpdate{}) {
		t.Error("expected update to fail for unknown radlet")
	}
}

func TestIsStale(t *testing.T) {
	reg, clock := newTestRegistry(30 * time.Second)
	reg.Register(Registration{RadletID: "r1"})

	fresh, _ := reg.Get("r1")
	if reg.IsStale(fresh) {
		t.Error("radlet should be fresh right after registration")
	}

	*clock = clock.Add(31 * time.Second)
	stale, _ := reg.Get("r1")
	if !reg.IsStale(stale) {
		t.Error("radlet should be stale after staleAfter window")
	}
}

func TestListSorted(t *testing.T) {
	reg, _ := newTestRegistry(30 * time.Second)
	reg.Register(Registration{RadletID: "b"})
	reg.Register(Registration{RadletID: "a"})
	reg.Register(Registration{RadletID: "c"})

	list := reg.List()
	if len(list) != 3 || list[0].ID != "a" || list[1].ID != "b" || list[2].ID != "c" {
		t.Errorf("expected sorted ids a,b,c, got %v", list)
	}
}

func TestGetReturnsCopy(t *testing.T) {
	reg, _ := newTestRegistry(30 * time.Second)
	reg.Register(Registration{RadletID: "r1", Version: "0.1"})

	got, _ := reg.Get("r1")
	got.Version = "mutated"

	fresh, _ := reg.Get("r1")
	if fresh.Version != "0.1" {
		t.Error("registry state should not be mutated through returned copy")
	}
}
