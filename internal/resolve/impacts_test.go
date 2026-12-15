package resolve

import (
	"encoding/json"
	"maps"
	"testing"
)

func TestImpactOverrides(t *testing.T) {
	const prefix = "video \"Impacts\"\nscene test\n  world "
	const suffix = "\n    asset cloud-pilot\n    asset rally-car at=4,0,0\n"
	const rules = "wood+metal:thud,rally-car+cloud-pilot:mute,soft+rally-car:knock,glass+glass:crack,rubber+plastic:clink,stone+soft:mute"
	for _, tc := range []struct {
		props string
		want  map[string]string
	}{
		{"game=island", nil},
		{"game=island impacts=" + rules, map[string]string{
			"metal/wood": "thud", "cloud-pilot/rally-car": "mute", "rally-car/soft": "knock", "glass/glass": "crack", "plastic/rubber": "clink", "soft/stone": "mute",
		}},
	} {
		r := Script(prefix + tc.props + suffix)
		if r.Diags.HasErrors() {
			t.Fatal(r.Diags)
		}
		data, err := json.Marshal(r.Video.Scenes[0].World.Game)
		if err != nil {
			t.Fatal(err)
		}
		var game struct{ Impacts map[string]string }
		if err := json.Unmarshal(data, &game); err != nil {
			t.Fatal(err)
		}
		if !maps.Equal(game.Impacts, tc.want) || (game.Impacts == nil) != (tc.want == nil) {
			t.Errorf("got %v, want %v", game.Impacts, tc.want)
		}
	}
	for _, bad := range []string{"wood", "wood+metal", "wood:thud", "+metal:thud", "wood+:thud", "wood+metal:boom", "wood+unknown:thud", "wood+metal:thud,", "wood+metal:thud,metal+wood:mute"} {
		if !Script(prefix + "game=island impacts=" + bad + suffix).Diags.HasErrors() {
			t.Errorf("accepted %q", bad)
		}
	}
	if !Script(prefix + "impacts=wood+metal:thud" + suffix).Diags.HasErrors() {
		t.Error("accepted impact overrides outside a game")
	}
}

func TestGameCues(t *testing.T) {
	const prefix = "video \"Cues\"\nscene test\n  world "
	const suffix = "\n    asset cloud-pilot\n"
	const rules = "pickup:chime,jump:mute,land:jump,finish:checkpoint,fail:error,enter:splash,exit:footstep,swing:rustle,climb:click,glide:boost,cast:hit,hit:select,select:cast,footstep:mute,checkpoint:bow,talk:drop,drop:alert,alert:blast"
	r := Script(prefix + "game=island impacts=metal+wood:knock cues=" + rules + suffix)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	data, err := json.Marshal(r.Video.Scenes[0].World.Game)
	if err != nil {
		t.Fatal(err)
	}
	var game struct{ Cues, Impacts map[string]string }
	if err := json.Unmarshal(data, &game); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"pickup": "chime", "jump": "mute", "land": "jump", "finish": "checkpoint",
		"fail": "error", "enter": "splash", "exit": "footstep", "swing": "rustle",
		"climb": "click", "glide": "boost", "cast": "hit", "hit": "select", "select": "cast",
		"footstep": "mute", "checkpoint": "bow", "talk": "drop", "drop": "alert", "alert": "blast",
	}
	if !maps.Equal(game.Cues, want) || game.Impacts["metal/wood"] != "knock" {
		t.Errorf("unexpected audio config %+v", game)
	}
	for _, bad := range []string{"jump", "land:", ":mute", "chime:jump", "jump:unknown", "jump:mute,", "jump:chime,jump:mute", "pickup:chime:mute"} {
		if !Script(prefix + "game=island cues=" + bad + suffix).Diags.HasErrors() {
			t.Errorf("accepted %q", bad)
		}
	}
	if !Script(prefix + "cues=jump:mute" + suffix).Diags.HasErrors() {
		t.Error("accepted cues outside a game")
	}
}
