package zztgo

import "testing"

// A board change, seen from inside the board.
//
// A passage is the one moment the 3D view has to survive the whole model being
// replaced underneath it: new cells, a new player square, a fresh full snapshot,
// and the fill-then-reveal fade playing over the top of all of it. The text
// screen draws that fade and it is fine there. This asks what it
// looks like from eye level.
func TestBrowserView3DPassage(t *testing.T) {
	goldensParallel(t)
	h := view3dFeaturesNewHarness(t)
	out := h.runBrowserScript("view3d_passage.test.mjs")
	t.Logf("3D board change:\n%s", out)
}
