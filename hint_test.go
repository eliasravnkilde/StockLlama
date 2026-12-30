package main

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/notnil/chess"
)

type hintEngine struct {
	countEngine
	calls int
	move  string
	err   error
}

func (e *hintEngine) Analyse(string, int) (evaluation, error) {
	e.calls++
	return evaluation{Move: e.move}, e.err
}

func TestHintReturnsTextAndUCIFromOneSuggestion(t *testing.T) {
	engine := &hintEngine{move: "g1f3"}
	old := startEngine
	startEngine = func(string, engineOptions) (searchEngine, error) { return engine, nil }
	t.Cleanup(func() { startEngine = old })
	a := newApp(t.TempDir())
	a.current = fixture(t)
	a.current.Puzzles = []puzzle{{FEN: chess.StartingPosition().String(), Best: "e2e4", Played: "a2a3"}}

	check := func(wantMove, wantText string, calls int) {
		t.Helper()
		code, data := request(t, a, "POST", "/api/hint", map[string]any{})
		var got struct {
			Text string `json:"text"`
			Move string `json:"move"`
		}
		if err := json.Unmarshal(data, &got); err != nil || code != 200 || got.Move != wantMove || !strings.Contains(got.Text, wantText) || engine.calls != calls {
			t.Fatalf("hint = %d %s, error %v, searches %d; want move %q, text containing %q, searches %d", code, data, err, engine.calls, wantMove, wantText, calls)
		}
	}
	check("e2e4", "Play e4", 0)
	a.current.Puzzles = nil
	check("g1f3", "Play Nf3", 1)
	engine.err = errors.New("unavailable")
	check("", "Stockfish unavailable", 2)
}

func TestHintIsEmptyAfterADraw(t *testing.T) {
	engine := &hintEngine{move: "g1f3"}
	old := startEngine
	startEngine = func(string, engineOptions) (searchEngine, error) { return engine, nil }
	t.Cleanup(func() { startEngine = old })
	a := newApp(t.TempDir())
	a.current = fixture(t)
	a.current.Puzzles = []puzzle{{FEN: chess.StartingPosition().String(), Best: "e2e4", Played: "a2a3"}}
	// The starting position occurs five times, so the game is drawn with legal moves left.
	for range 4 {
		for _, m := range []string{"Nf3", "Nf6", "Ng1", "Ng8"} {
			if err := a.game.MoveStr(m); err != nil {
				t.Fatal(err)
			}
		}
	}
	check := func(body map[string]any, wantMove, wantText string) {
		t.Helper()
		code, data := request(t, a, "POST", "/api/hint", body)
		var got map[string]string
		if err := json.Unmarshal(data, &got); err != nil || code != 200 || got["move"] != wantMove || !strings.Contains(got["text"], wantText) || engine.calls != 0 {
			t.Fatalf("hint = %d %s, error %v, searches %d; want move %q, text containing %q, no search", code, data, err, engine.calls, wantMove, wantText)
		}
	}
	check(map[string]any{}, "", "Game finished")
	// A saved mistake can still be practised after the game ends.
	check(map[string]any{"mode": "drill", "index": 0}, "e2e4", "Play e4")
}

func TestCoachStillReturnsOnlyText(t *testing.T) {
	a := newApp(t.TempDir())
	a.current = fixture(t)
	a.current.Puzzles = []puzzle{{FEN: chess.StartingPosition().String(), Best: "e2e4", Played: "a2a3"}}
	code, data := request(t, a, "POST", "/api/coach", map[string]any{})
	var got map[string]string
	if err := json.Unmarshal(data, &got); err != nil || code != 200 || len(got) != 1 || !strings.Contains(got["text"], "e4") {
		t.Fatalf("coach = %d %s, error %v", code, data, err)
	}
}
