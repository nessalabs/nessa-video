package motion

import (
	"testing"

	"github.com/nessalabs/nessa-video/internal/resolve"
)

func TestSoundFollowsArrivalWithoutMovingTheCursor(t *testing.T) {
	const src = `video "Click"
scene route
  box #client
  box #api
  #client -> #api
  sound "room.wav" gain=0.3 loop=true for=8s across=true fade-in=50ms fade-out=200ms
  say "Fetch the items"
  send #client mark-end=arrival
    on arrive sound "hit.wav"
  sound "click.wav" at=@arrival+100ms
  focus #api
scene result 2s
  sound "finish.wav" at=1s
`
	r := resolve.Script(src)
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
	plain := plan(t, `video "Click"
scene route
  box #client
  box #api
  #client -> #api
  say "Fetch the items"
  send #client mark-end=arrival
  focus #api
scene result 2s`)
	auto := New(r.Video, DefaultTimings())
	if !near(auto.Total, plain.Total) || !near(auto.Scenes[0].Moments[0].Start, plain.Scenes[0].Moments[0].Start) {
		t.Fatal(auto.Total, plain.Total)
	}
	var prev float64
	for _, seconds := range []float64{2, 4} {
		r.Video.Scenes[0].Steps[1].Speech = seconds
		p := New(r.Video, DefaultTimings())
		if p.Diags.HasErrors() {
			t.Fatal(p.Diags)
		}
		route := p.Scenes[0]
		if len(route.Sounds) != 3 || len(p.Scenes[1].Sounds) != 1 || p.Scenes[1].Sounds[0].Start != 1 {
			t.Fatal(route.Sounds)
		}
		room, hit, click := route.Sounds[0], route.Sounds[1], route.Sounds[2]
		if room.Start != 0 || room.Gain != .3 || !room.Loop || !room.Across || room.Duration != 8 || room.FadeIn != .05 || room.FadeOut != .2 {
			t.Fatal(room)
		}
		arrival := route.Moments[0].Start
		if !near(hit.Start, arrival) || !near(click.Start, arrival+.1) || click.Path != "click.wav" || click.Gain != 1 || click.Duration != 0 || click.Across || click.Loop || !near(route.Timeline()[5].Start, arrival) {
			t.Fatal(route.Timeline())
		}
		if prev != 0 && !near(click.Start-prev, 2) {
			t.Fatal(prev, click)
		}
		prev = click.Start
	}
}

func TestSoundDiagnostics(t *testing.T) {
	for _, line := range []string{`sound`, `sound click.wav`, `sound "../a.wav"`, `sound "/a.wav"`, `sound "http://host/a.wav"`, `sound "a.mp3"`, `sound "a.wav" gain=NaN`, `sound "a.wav" gain=4.01`, `sound "a.wav" loop=yes`, `sound "a.wav" across=maybe`, `sound "a.wav" fade-in=-1s`, `sound "a.wav" for=0s`, `sound "a.wav" at=2s`, `sound "a.wav" at=@absent`, `sound "a.wav" on="hello" at=100ms`, `sound "a.wav" volume=1`, `sound "a.wav" gain=1 gain=2`} {
		r := resolve.Script("video \"sound\"\nscene first 2s\n  " + line + "\n")
		p := New(r.Video, DefaultTimings())
		if !r.Diags.HasErrors() && !p.Diags.HasErrors() {
			t.Errorf("accepted %s", line)
		}
	}
}
