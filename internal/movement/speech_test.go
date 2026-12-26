package movement

import (
	"math"
	"slices"
	"testing"
)

func TestSpeechContacts(t *testing.T) {
	for _, text := range []string{"Pop!", "Bob", "MOM."} {
		poses := SpeechShapes([]SpeechWord{{text, 1, 1.45}}, []float64{.88, .96, 1.03, 1.21, 1.36, 1.56})
		if poses[0] != (MouthShape{}) || poses[5] != (MouthShape{}) || poses[1].Close <= 0 || poses[1].Close >= 1 {
			t.Errorf("%s anticipation and rest: %+v", text, poses)
		}
		for _, i := range []int{2, 4} {
			if poses[i].Close < .99 || poses[i].Open > .01 {
				t.Errorf("%s failed to seal lips: %+v", text, poses[i])
			}
		}
		if poses[3].Open < .55 || poses[3].Round < .7 {
			t.Errorf("%s missing vowel: %+v", text, poses[3])
		}
	}
}

func TestSpeechSentence(t *testing.T) {
	words := []SpeechWord{{"Feed", 0, .35}, {"me", .35, .62}, {"the", .62, .79}, {"blue", .79, 1.16}, {"berries.", 1.16, 1.63}, {"Very", 2, 2.33}, {"nice!", 2.33, 2.7}}
	p := SpeechShapes(words, []float64{.025, .16, .37, .49, .64, 1.01, 1.18, 1.8, 2.02, 2.46, 2.84})
	if p[0].Bite < .9 || p[1].Wide < .9 || p[2].Close < .9 || p[3].Wide < .9 ||
		p[4].Tongue < .9 || p[5].Round < .9 || p[6].Close < .9 || p[7] != (MouthShape{}) ||
		p[8].Bite < .9 || p[9].Open < .8 || p[10] != (MouthShape{}) {
		t.Fatalf("unexpected articulation: %+v", p)
	}
}

func TestSpeechFrameSampling(t *testing.T) {
	words := []SpeechWord{{"Please", 0, .25}, {"bring", .25, .47}, {"me", .47, .59}, {"five", .61, .83}, {"maps.", .83, 1.11}}
	var times []float64
	for frame := 0; frame < 32; frame++ {
		times = append(times, float64(frame)/24)
	}
	p := SpeechShapes(words, times)
	if !slices.Equal(p, SpeechShapes(words, times)) {
		t.Fatal("inconsistent replay")
	}
	var closures int
	for i, s := range p {
		if s != SpeechShapes(words, times[i:i+1])[0] {
			t.Fatalf("frame %d depends on previous samples", i)
		}
		for _, v := range []float64{s.Open, s.Wide, s.Round, s.Close, s.Bite, s.Tongue} {
			if v < 0 || v > 1 || math.IsNaN(v) {
				t.Fatalf("frame %d out of range: %+v", i, s)
			}
		}
		if s.Close > .75 && (i == 0 || p[i-1].Close <= .75) {
			closures++
		}
	}
	if closures != 5 {
		t.Errorf("got %d of 5 closures at 24fps: %+v", closures, p)
	}
}

func TestSpeechSilentInput(t *testing.T) {
	for _, p := range SpeechShapes([]SpeechWord{{"...", 0, .6}, {"a", .2, .2}, {"b", .5, .1}}, []float64{0, .2, .3, .4, .5}) {
		if p != (MouthShape{}) {
			t.Errorf("unexpected motion: %+v", p)
		}
	}
}

func TestSpeechHi(t *testing.T) {
	// The lips prepare the open part of the glide during the initial breath.
	p := SpeechShapes([]SpeechWord{{"Hi!", 0, .36}}, []float64{.03, .18, .27})
	if p[0].Open < .8 || p[1].Wide <= p[0].Wide || p[2].Wide < .9 || p[2].Open > .3 {
		t.Fatalf("expected an open-to-wide glide: %+v", p)
	}
}
