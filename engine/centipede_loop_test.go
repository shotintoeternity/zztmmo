package zztgo

import (
	"testing"
	"time"
)

// A centipede whose segments follow each other in a circle has no last
// segment for the walk down the chain to stop at. Each tick still ends.
func TestACentipedeWhoseSegmentsLinkInACircleDoesNotHangTheTick(t *testing.T) {
	for _, walled := range []bool{false, true} {
		e := playableEngine(t)
		e.AddStat(10, 10, E_CENTIPEDE_HEAD, 0x0F, 1, StatTemplateDefault)
		head := e.Board.StatCount
		e.AddStat(11, 10, E_CENTIPEDE_SEGMENT, 0x0F, 1, StatTemplateDefault)
		first := e.Board.StatCount
		e.AddStat(12, 10, E_CENTIPEDE_SEGMENT, 0x0F, 1, StatTemplateDefault)
		second := e.Board.StatCount
		e.Board.Stats[head].StepX = -1
		e.Board.Stats[head].Follower = first
		e.Board.Stats[first].Leader = head
		e.Board.Stats[first].Follower = second
		e.Board.Stats[second].Leader = first
		e.Board.Stats[second].Follower = first
		if walled {
			// Boxed in, the head cannot move and the centipede reverses,
			// which walks the same chain.
			for _, at := range [][2]int16{{9, 10}, {10, 9}, {10, 11}} {
				e.Board.Tiles[at[0]][at[1]].Element = E_SOLID
			}
		}

		done := make(chan struct{})
		go func() {
			defer close(done)
			for i := 0; i < 50; i++ {
				e.GameStep(nil)
			}
		}()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatalf("walled=%v: fifty ticks did not finish", walled)
		}
	}
}

// A segment tile with no stat behind it is not adopted by a passing
// centipede: the Leader vanilla reads for it is the board edge tile's bytes,
// which are not negative.
func TestACentipedeDoesNotAdoptASegmentTileWithNoStat(t *testing.T) {
	e := playableEngine(t)
	e.AddStat(10, 10, E_CENTIPEDE_HEAD, 0x0F, 1, StatTemplateDefault)
	head := e.Board.StatCount
	e.Board.Stats[head].StepX = -1
	e.Board.Tiles[11][10].Element = E_CENTIPEDE_SEGMENT
	e.Board.Tiles[12][10].Element = E_CENTIPEDE_SEGMENT
	if got := e.leaderOfStatAt(11, 10); got != int16(E_BOARD_EDGE) {
		t.Fatalf("leaderOfStatAt on a segment with no stat = %d, want the edge tile's %d", got, E_BOARD_EDGE)
	}
	for i := 0; i < 20; i++ {
		e.GameStep(nil)
	}
	if e.Board.Stats[head].Follower > 0 {
		t.Fatalf("head adopted follower %d from a tile with no stat", e.Board.Stats[head].Follower)
	}
}
