package main

import (
	"bytes"
	"github.com/nessalabs/nessa-video/internal/app"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoomPoses(t *testing.T) {
	h := walkRoom("/walk/", nil)
	send := func(id string, status int) string {
		r := httptest.NewRequest("POST", "/walk/pose", strings.NewReader(`{"ID":"`+id+`","Z":3}`))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%d", w.Code)
		}
		return w.Body.String()
	}
	send("bad", 400)
	id := strings.Repeat("a", 24)
	if send(id, 200) != "[]\n" || !strings.Contains(send(strings.Repeat("b", 24), 200), id) {
		t.Fatal("expected peer pose")
	}
}
func TestWalkExport(t *testing.T) {
	rep := app.CheckWith("video \"Walk\"\nscene park 2s\n  world\n    terrain width=20 depth=20 resolution=10\n    camera eye=0,2,5 target=0,1,0\n", ".", offlineVoice)
	var dst bytes.Buffer
	if err := writeWalk(&dst, rep, "park", 0); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(dst.String(), "window.packed=\"H4s") || !strings.Contains(dst.String(), "\"terrain\":[") {
		t.Fatal("missing snapshot")
	}
	if writeWalk(&dst, rep, "absent", 0) == nil {
		t.Fatal("accepted missing scene")
	}
}

func TestBoardExport(t *testing.T) {
	rep := app.CheckWith("video \"Depot\"\nscene play\n  world game=island rules=boxes target=2 cues=finish:chime\n", ".", offlineVoice)
	var dst bytes.Buffer
	if err := writeWalk(&dst, rep, "play", 0); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{`"Rules":"boxes"`, `"Target":2`, `"finish":"chime"`, `window.packed=""`, "reelGame"} {
		if !strings.Contains(dst.String(), s) {
			t.Errorf("missing %s", s)
		}
	}
}
