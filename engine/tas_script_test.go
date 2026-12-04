package zztgo

// M38.1: the TAS input script and its admission. One test per refusal class,
// a fuzz test that admission never panics and never admits a script it cannot
// re-encode identically, and a round trip from a live challenge recording.

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"nhooyr.io/websocket"
)

func tasScriptDef() ChallengeDefinition {
	def := gemDashFixture()
	return def
}

func tasScriptScript(def ChallengeDefinition, ticks ...TASTick) TASScript {
	for i := range ticks {
		ticks[i].Tick = i
	}
	return TASScript{Challenge: def.ID, Version: def.Version, Ticks: ticks}
}

func tasScriptEncode(t *testing.T, s TASScript) []byte {
	t.Helper()
	data, err := EncodeTASScript(s)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func tasScriptWantRefusal(t *testing.T, data []byte, def ChallengeDefinition, class string) {
	t.Helper()
	_, err := AdmitTASScript(data, def)
	var refusal *TASRefusal
	if !errors.As(err, &refusal) || refusal.Class != class {
		t.Fatalf("admitting %s: err = %v, want a %q refusal", tasScriptHead(data), err, class)
	}
}

func tasScriptHead(data []byte) string {
	if len(data) > 160 {
		return string(data[:160]) + "…"
	}
	return string(data)
}

func TestAnOrdinaryScriptIsAdmitted(t *testing.T) {
	def := tasScriptDef()
	script := tasScriptScript(def,
		TASTick{DeltaX: 1, Key: KEY_RIGHT},
		TASTick{DeltaY: -1, Key: KEY_UP, Shift: true},
		TASTick{Key: ' ', Shift: true},
		TASTick{Key: 'T'},
		TASTick{Key: 'p'},
		TASTick{Key: 'B'},
		TASTick{Key: '\r'},
		TASTick{Replies: []TASReply{{StatID: 3, Label: "yes"}}},
		TASTick{},
	)
	got, err := AdmitTASScript(tasScriptEncode(t, script), def)
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if !reflect.DeepEqual(got, script) {
		t.Fatalf("admitted %+v, want %+v", got, script)
	}
	if got.Ticks[1].Input() != (PlayerInput{DeltaY: -1, Key: KEY_UP, Shift: true}) {
		t.Fatalf("Input() = %+v", got.Ticks[1].Input())
	}
}

func TestTasScriptEveryRefusalClass(t *testing.T) {
	def := tasScriptDef()
	ok := func(ticks ...TASTick) TASScript { return tasScriptScript(def, ticks...) }
	enc := func(s TASScript) []byte { return tasScriptEncode(t, s) }

	t.Run("too-large", func(t *testing.T) {
		tasScriptWantRefusal(t, bytes.Repeat([]byte(" "), TASByteCeiling+1), def, TASRefuseTooLarge)
	})
	t.Run("malformed", func(t *testing.T) {
		for _, data := range []string{
			`not json`,
			`{"challenge":"gem-dash","version":1,"ticks":[{"tick":0}],"ticks_claimed":300}`,
			`{"challenge":"gem-dash","version":1,"ticks":[{"tick":0,"evidence":"x"}]}`,
			`{"challenge":"gem-dash","version":1,"ticks":[{"tick":0,"op":"join"}]}`,
			`{"challenge":"gem-dash","version":1,"ticks":[{"tick":0}]} {"more":1}`,
			`{"challenge":"gem-dash","version":1,"ticks":[{"tick":0,"key":300}]}`,
		} {
			tasScriptWantRefusal(t, []byte(data), def, TASRefuseMalformed)
		}
	})
	t.Run("wrong-challenge", func(t *testing.T) {
		s := ok(TASTick{})
		s.Challenge = "another"
		tasScriptWantRefusal(t, enc(s), def, TASRefuseChallenge)
	})
	t.Run("stale-version", func(t *testing.T) {
		s := ok(TASTick{})
		s.Version = def.Version + 1
		tasScriptWantRefusal(t, enc(s), def, TASRefuseVersion)
	})
	t.Run("empty", func(t *testing.T) {
		tasScriptWantRefusal(t, enc(ok()), def, TASRefuseEmpty)
	})
	t.Run("tick-order", func(t *testing.T) {
		gap := ok(TASTick{}, TASTick{}, TASTick{})
		gap.Ticks[2].Tick = 3
		tasScriptWantRefusal(t, enc(gap), def, TASRefuseTickOrder)
		late := ok(TASTick{})
		late.Ticks[0].Tick = 1
		tasScriptWantRefusal(t, enc(late), def, TASRefuseTickOrder)
	})
	t.Run("too-long", func(t *testing.T) {
		tasScriptWantRefusal(t, enc(ok(make([]TASTick, TASTickCeiling+1)...)), def, TASRefuseTooLong)
		if _, err := AdmitTASScript(enc(ok(make([]TASTick, TASTickCeiling)...)), def); err != nil {
			t.Fatalf("a script exactly at the ceiling: %v", err)
		}
	})
	t.Run("bad-delta", func(t *testing.T) {
		for _, tick := range []TASTick{{DeltaX: 2}, {DeltaY: -2}, {DeltaX: 300}} {
			tasScriptWantRefusal(t, enc(ok(TASTick{}, tick)), def, TASRefuseDelta)
		}
	})
	t.Run("refused-key", func(t *testing.T) {
		for _, key := range []byte{'S', 's', 'Q', 'q', 27, 'H', 'h', '?', 'X', 1} {
			tasScriptWantRefusal(t, enc(ok(TASTick{Key: key})), def, TASRefuseKey)
		}
	})
	t.Run("bad-reply", func(t *testing.T) {
		for _, replies := range [][]TASReply{
			{{StatID: 1, Label: ""}},
			{{StatID: -1, Label: "yes"}},
			{{StatID: 1, Label: strings.Repeat("x", TASMaxLabel+1)}},
			{{StatID: 1, Label: "a\nb"}},
			{{StatID: 1, Label: "a"}, {StatID: 1, Label: "b"}, {StatID: 1, Label: "c"}, {StatID: 1, Label: "d"}, {StatID: 1, Label: "e"}},
		} {
			tasScriptWantRefusal(t, enc(ok(TASTick{Replies: replies})), def, TASRefuseReply)
		}
	})
}

// FuzzAdmitTASScript: admission never panics, and whatever it admits re-encodes
// to bytes that admit to the same script and encode the same again.
func FuzzAdmitTASScript(f *testing.F) {
	def := tasScriptDef()
	seed := func(s TASScript) {
		data, err := EncodeTASScript(s)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	seed(tasScriptScript(def, TASTick{DeltaX: 1, Key: KEY_RIGHT}, TASTick{Replies: []TASReply{{StatID: 2, Label: "go"}}}))
	seed(tasScriptScript(def, TASTick{Key: 'S'}))
	f.Add([]byte(`{"challenge":"gem-dash","version":1,"ticks":[{"tick":0,"dx":-1,"shift":true}]}`))
	f.Add([]byte(`{"challenge":"gem-dash","version":1,"ticks":[{"tick":0,"replies":[{"stat":0,"label":"é"}]}]}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`[`))
	f.Fuzz(func(t *testing.T, data []byte) {
		script, err := AdmitTASScript(data, def)
		if err != nil {
			return
		}
		again, err := EncodeTASScript(script)
		if err != nil {
			t.Fatalf("an admitted script does not encode: %v", err)
		}
		readmitted, err := AdmitTASScript(again, def)
		if err != nil {
			t.Fatalf("an admitted script's encoding is refused: %v\n%s", err, again)
		}
		if !reflect.DeepEqual(readmitted, script) {
			t.Fatalf("re-admitted %+v, want %+v", readmitted, script)
		}
		third, _ := EncodeTASScript(readmitted)
		if !bytes.Equal(third, again) {
			t.Fatalf("the encoding is not stable:\n%s\n%s", again, third)
		}
	})
}

// A live challenge run, recorded by the real server, projects to a script that
// carries its inputs tick for tick, and that script admits and round-trips.
func TestALiveRecordingProjectsToAnAdmittedScript(t *testing.T) {
	h := challengeServer(t)
	conn, snap := h.run(t, "?challenge=gem-dash", &challengeAda)
	inst, ok := h.server.ChallengeRunInstance(snap.ChallengeRun)
	if !ok {
		t.Fatal("no run instance")
	}
	run := challengeFinish(t, h, inst, snap.You.ID)
	conn.Close(websocket.StatusNormalClosure, "")
	h.server.CloseRecorders()

	path := filepath.Join(h.recordDir, run.RecordingID+".jsonl")
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	script, err := ProjectRecordingToTAS(f)
	if err != nil {
		t.Fatalf("project: %v", err)
	}
	def := tasScriptDef()
	if script.Challenge != def.ID || script.Version != def.Version {
		t.Fatalf("projected %s v%d", script.Challenge, script.Version)
	}
	moving := 0
	for _, tick := range script.Ticks {
		if tick.DeltaX == 1 {
			moving++
		}
		if tick.DeltaY != 0 || tick.DeltaX < 0 {
			t.Fatalf("tick %d moves %+v; the run only walked east", tick.Tick, tick)
		}
	}
	if moving == 0 || len(script.Ticks) < run.Result.Ticks {
		t.Fatalf("projected %d ticks (%d moving) from a %d-tick run", len(script.Ticks), moving, run.Result.Ticks)
	}

	data := tasScriptEncode(t, script)
	admitted, err := AdmitTASScript(data, def)
	if err != nil {
		t.Fatalf("the projected live run is refused: %v", err)
	}
	if !reflect.DeepEqual(admitted, script) {
		t.Fatal("the projected script does not round-trip through admission")
	}

	// A world's ordinary recording is not a challenge run.
	var plain bytes.Buffer
	plain.WriteString(`{"v":2,"world":"TOWN","worldHash":0,"worldBytes":"","seed":1}` + "\n")
	var refusal *TASRefusal
	if _, err := ProjectRecordingToTAS(&plain); !errors.As(err, &refusal) || refusal.Class != TASRefuseNotChallenge {
		t.Fatalf("projecting a non-challenge recording: %v", err)
	}
}
