package zztgo

import (
	"context"
	"fmt"
	"sort"
	"testing"
)

func idleCapHost(t *testing.T, server *WebSocketServer, names ...string) {
	t.Helper()
	for _, name := range names {
		world := testEmptyWorld(t)
		world.Info.Name = name
		if err := server.HostGeneratedWorld(name, world); err != nil {
			t.Fatalf("host %s: %v", name, err)
		}
	}
}

func idleCapHosted(server *WebSocketServer) []string {
	server.mu.Lock()
	defer server.mu.Unlock()
	var names []string
	for name, inst := range server.Instances {
		if inst != server.DefaultInstance {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// The idle clock is far from running out for any of these worlds; only the
// count can release them.
func idleCapServer(t *testing.T, max int) *WebSocketServer {
	t.Helper()
	server := NewWebSocketServer(testEmptyWorld(t), 1)
	server.InstanceEvictIdleTicks = 1 << 30
	server.InstanceIdleMax = max
	return server
}

func TestIdleWorldsPastTheCountAreReleasedLongestIdleFirst(t *testing.T) {
	server := idleCapServer(t, 3)
	idleCapHost(t, server, "OLD1", "OLD2", "OLD3")
	server.Tick(context.Background())
	if got := fmt.Sprint(idleCapHosted(server)); got != "[OLD1 OLD2 OLD3]" {
		t.Fatalf("at the count, hosted = %s, want all three kept", got)
	}

	idleCapHost(t, server, "NEW1", "NEW2")
	server.Tick(context.Background())
	// Five idle worlds, room for three: the two idle longest go, and between
	// worlds idle equally long the choice is by name, not by map order.
	if got := fmt.Sprint(idleCapHosted(server)); got != "[NEW1 NEW2 OLD3]" {
		t.Fatalf("hosted = %s, want [NEW1 NEW2 OLD3]", got)
	}
}

func TestAHostingBurstCannotGrowPastTheIdleCount(t *testing.T) {
	server := idleCapServer(t, 4)
	for round := 0; round < 10; round++ {
		var names []string
		for i := 0; i < 5; i++ {
			names = append(names, fmt.Sprintf("W%02d%d", round, i))
		}
		idleCapHost(t, server, names...)
		server.Tick(context.Background())
		if n := len(idleCapHosted(server)); n > 4 {
			t.Fatalf("round %d: %d idle worlds loaded, want at most 4", round, n)
		}
	}
}

func TestAWorldInUseIsNeverReleasedForTheCount(t *testing.T) {
	server := idleCapServer(t, 1)
	idleCapHost(t, server, "BUSY", "IDLE1", "IDLE2")
	server.mu.Lock()
	busy := server.Instances["BUSY"]
	server.mu.Unlock()
	// Progress not yet on disk is one of the things that makes a world in use.
	busy.mu.Lock()
	busy.unsaved = true
	busy.mu.Unlock()

	server.Tick(context.Background())
	server.Tick(context.Background())
	hosted := idleCapHosted(server)
	if len(hosted) != 2 || hosted[0] != "BUSY" {
		t.Fatalf("hosted = %v, want BUSY and one idle world", hosted)
	}
}

func TestAReleasedWorldIsMarkedSoAJoinResolvesItAgain(t *testing.T) {
	server := idleCapServer(t, 1)
	idleCapHost(t, server, "AAA")
	server.mu.Lock()
	first := server.Instances["AAA"]
	server.mu.Unlock()
	server.Tick(context.Background())
	idleCapHost(t, server, "BBB")
	server.Tick(context.Background())
	if got := fmt.Sprint(idleCapHosted(server)); got != "[BBB]" {
		t.Fatalf("hosted = %s, want [BBB]", got)
	}
	first.mu.Lock()
	evicted := first.evicted
	first.mu.Unlock()
	if !evicted {
		t.Fatal("the released instance is not marked evicted")
	}
}

// Released for the count, not for the clock, and the progress is still there.
func TestAWorldReleasedForTheCountComesBackWithItsProgress(t *testing.T) {
	server := evictionProgressServer(t)
	server.InstanceEvictIdleTicks = 1 << 30
	server.InstanceIdleMax = 1
	first := evictionProgressPlay(t, server)
	// The tick after the last player leaves writes the autosave; BETA is then
	// idle, and alone it is within the count.
	server.Tick(context.Background())
	server.Tick(context.Background())
	if got := fmt.Sprint(idleCapHosted(server)); got != "[BETA]" {
		t.Fatalf("hosted = %s, want [BETA] kept while it is the only idle world", got)
	}

	idleCapHost(t, server, "OTHER")
	server.Tick(context.Background())
	if got := fmt.Sprint(idleCapHosted(server)); got != "[OTHER]" {
		t.Fatalf("hosted = %s, want BETA released for the count", got)
	}

	again, err := server.GetOrCreateInstance("BETA")
	if err != nil {
		t.Fatalf("GetOrCreateInstance(BETA): %v", err)
	}
	if again == first {
		t.Fatal("the count did not release the instance")
	}
	again.mu.Lock()
	world := again.RoomManager.FrozenWorld()
	again.mu.Unlock()
	evictionProgressAssertProgress(t, world, true)
}
