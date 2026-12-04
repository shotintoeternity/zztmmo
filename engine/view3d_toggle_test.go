package zztgo

import "testing"

// The 3D view lives in the regular client.
//
// It is not a separate app with its own socket: it is a second painter for
// the board half of the text screen this client already draws, so the world
// picker, chat and profile all stay. What has to be true is small and easy
// to get wrong in a way that still looks plausible: pressing V must turn the
// board columns into a window onto a scene, and pressing it again must put the
// text screen back, with the sidebar drawn by drawScreen throughout.
//
// The script asserts that three ways at once -- the 2D canvas's board columns
// going transparent while the sidebar keeps its pixels, the lazily-imported
// three.js chunk actually arriving, and the rendered page changing -- because
// each of them alone is satisfiable by a client that draws nothing. See
// web/test/view3d.test.mjs.
func TestBrowserView3DTogglesInTheRegularClient(t *testing.T) {
	goldensParallel(t)
	h := browserControlsNewHarness(t)
	out := h.runBrowserScript("view3d.test.mjs")
	t.Logf("3D view in the regular client:\n%s", out)
}
