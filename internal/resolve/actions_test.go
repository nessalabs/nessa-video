package resolve

import (
	"math"
	"strings"
	"testing"
)

const placementExample = `import place from "std:actions"
video "Delivery"
part boxcar
  box scale=.3,.2,.25
  landmark seat at=.25,.25,0
part parcel
  sphere scale=.18
part station
  use parcel as=load
    do place from=lift.seat to=rail.seat via=guide duration=2s delay=1s
  path guide
    point -9 7 0
    point 8 5 0
  use boxcar as=rail
    pose 0s at=0,0,0
    pose 4s at=2,0,0
  use boxcar as=lift
    pose 0s at=-1.5,0,0
    pose 1s at=-1,0,0
    pose 4s at=-.7,0,0
scene delivery 4s
  world
    use station as=rig scale=.8 rotate=10,0,15 mirror=z
    camera follow=rig.load eye=1,.9,5 target=0,0,0 fov=34`

func TestPlaceMatchesDirectPosesAcrossBothHandoffs(t *testing.T) {
	// The two guide endpoints are rebound to the independently moving seats.
	// At pickup the first is at X=-.75. At landing the other is at X=1.75.
	direct := strings.Replace(placementExample, "    do place from=lift.seat to=rail.seat via=guide duration=2s delay=1s",
		"    pose 0s at=-1.25,.25,0\n    pose 1s at=-.75,.25,0\n    pose 3s at=1.75,.25,0\n    pose 4s at=2.25,.25,0", 1)
	got, want := referenceWorld(t, placementExample), referenceWorld(t, direct)
	if len(got.Objects) != 3 || len(got.Layout) != 1 || len(got.Layout[0].Children) != 3 {
		t.Fatalf("forward placements emitted more than once: %+v", got.Layout)
	}
	sameReferenceFrames(t, got, want, 3.5, .5, 1, .25, 2.375, 3, 4, 0)
}

func TestPlaceKeepsAuthorGuideInteriorAndCamera(t *testing.T) {
	src := `import place from "std:actions"
video "Curved transfer"
part parcel
  sphere scale=.18
scene road 4s
  world
    path road
      point -7 -1 0
      point -.35 .65 .1
      point .34 .8 -.3
      point 5 6 1
    landmark pickup at=-1,0,0
    landmark socket at=1,.2,0
    use parcel as=item
      do place from=pickup to=socket via=road duration=2s delay=1s
    camera follow=item eye=.25,1,4 target=0,0,0 orbit=12
    box at=.2,-1,0`
	manual := strings.NewReplacer(
		"point -7 -1 0", "point -1 0 0",
		"point 5 6 1", "point 1 .2 0",
		"as=item\n      do place from=pickup to=socket via=road", "as=item follow=road",
	).Replace(src)
	sameReferenceFrames(t, referenceWorld(t, src), referenceWorld(t, manual), 0, 1, 1.33, 1.89, 2.44, 2.99, 3, 4)
}

func TestActionAliasesAndPinRemainLexical(t *testing.T) {
	// The hidden "deliver" name is resolved in the imported action's module.
	// The route and destination belong to the shot that invoked the action.
	files := moduleFiles(map[string]string{"movements.reel": `import {place as deliver} from "std:actions"
action unload socket lane grip time=800ms
  do deliver from=pickup to={socket} via={lane} duration={time} pin={grip}`}, nil)
	src := `import {unload as drop} from "./movements.reel"
video "Warehouse"
action deliver
  pose 0s at=9,8,7
part parcel
  landmark handle at=.25,.1,0
  box
scene shop 3s
  world
    camera follow=item.handle
    use parcel as=item rotate=0,0,45 mirror=x scale=2
      do drop socket=landing lane=route grip=handle
    landmark pickup at=-1,0,0
    landmark landing at=.6,.7,0
    callout "Landing" target=landing
    path route
      point -1 0 0
      point -.1 1.5 .12
      point 1 0 0`
	result := ScriptWith(src, files)
	if result.Diags.HasErrors() {
		t.Fatal(result.Diags)
	}
	w := result.Video.Scenes[0].World
	for _, at := range []float64{.8, 1.3, 2.75} {
		tips := w.CalloutTips(640, 360, at)
		if len(tips) != 1 || math.Hypot(tips[0].X-320, tips[0].Y-180) > 1e-7 {
			t.Fatalf("at %.2f, landing not centered on pin: %+v", at, tips)
		}
	}
}

func TestUserActionCanReuseAnOrdinaryPoseTrack(t *testing.T) {
	src := `video "Opening"
action turn angle time=1s
  pose 0s rotate=0,0,0
  pose {time} rotate=0,0,{angle}
part door
  box at=.5,0,0 scale=1,.3,.12
scene s 2s
  world
    use door
      do turn angle=70 time=1.5s`
	direct := strings.Replace(src, "do turn angle=70 time=1.5s", "pose 0s rotate=0,0,0\n      pose 1.5s rotate=0,0,70", 1)
	sameReferenceFrames(t, referenceWorld(t, src), referenceWorld(t, direct), 0, .5, 1.3, 1.9)
}

func TestPlacementActionDiagnostics(t *testing.T) {
	const call = "do place from=lift.seat to=rail.seat via=guide duration=2s delay=1s"
	for _, tc := range []struct{ replace, with, problem string }{
		{call, "do nowhere", "unknown action"},
		{call, "do place from=lift.seat to=rail.seat", "missing action parameter"},
		{call, call + " speed=1", "invalid speed="},
		{call, call + " delay=3s", "duplicate do property"},
		{"via=guide", "via=missing", "invalid via="},
		{"from=lift.seat", "from=lost", "invalid from="},
		{"to=rail.seat", "to=rail.missing", "invalid to="},
		{"delay=1s", "delay=-1s", "bad duration"},
		{"duration=2s", "duration=0s", "invalid transfer"},
		{call, call + " pin=absent", "invalid pin="},
		{"as=load", "as=load at=.1,0,0", "invalid transfer"},
		{call, call + "\n    pose 1s rotate=0,2,0", "mixed placement motions"},
		{"to=rail.seat", "to=load", "cyclic placement"},
		{"    pose 0s at=0,0,0\n    pose 4s at=2,0,0", "    do place from=lift.seat to=load via=guide duration=1s", "cyclic placement"},
		{"part station", "action loopA\n  do loopB\naction loopB\n  do loopA\npart station", "cyclic action"},
	} {
		t.Run(tc.with, func(t *testing.T) {
			src := strings.Replace(placementExample, tc.replace, tc.with, 1)
			if tc.problem == "cyclic action" {
				src = strings.Replace(src, call, "do loopA", 1)
			}
			result := Script(src)
			for _, d := range result.Diags {
				if strings.Contains(d.Msg, tc.problem) && d.Pos.Line > 0 && d.Hint != "" {
					return
				}
			}
			t.Fatalf("wanted %q, got %v", tc.problem, result.Diags)
		})
	}
}

func TestShortPlaceRoutesMatchNamedGuidesWithMovingContacts(t *testing.T) {
	const guide = "  path guide\n    point -9 7 0\n    point 8 5 0\n"
	for _, c := range []struct{ name, via, points string }{
		{"straight", "", ""},
		{"one", " via=0,.9,.12", "    point 0 .9 .12\n"},
		{"two", " via=\"-.3,.6,.2 .8,.85,-.15\"", "    point -.3 .6 .2\n    point .8 .85 -.15\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			short := strings.Replace(strings.Replace(placementExample, guide, "", 1), " via=guide", c.via, 1)
			named := strings.Replace(placementExample, guide, strings.Replace(guide, "    point 8 5 0", c.points+"    point 8 5 0", 1), 1)
			want := referenceWorld(t, named)
			sameReferenceFrames(t, referenceWorld(t, short), want, .25, 1, 1.25, 2.5, 3, 3.75)
			// Forward the same anonymous value across a user module as a property.
			imported := strings.Replace(short, `import place from "std:actions"`, `import placeItem from "./handling.reel"`, 1)
			imported = strings.Replace(imported, "do place ", "do placeItem ", 1)
			files := moduleFiles(map[string]string{"handling.reel": `import place from "std:actions"
action placeItem from to duration via="" delay=0s
  do place from={from} to={to} duration={duration} via={via} delay={delay}`}, nil)
			result := ScriptWith(imported, files)
			if result.Diags.HasErrors() {
				t.Fatal(result.Diags)
			}
			sameReferenceFrames(t, result.Video.Scenes[0].World, want, .25, 1.87, 3.75)
		})
	}
}

func TestBadInlinePlaceRouteNamesTupleProperty(t *testing.T) {
	for _, via := range []string{"1,2", "1,2,3,4", "0,NaN,0", "0,0,bend", "\"1,2,3 0,0,\""} {
		r := Script(strings.Replace(placementExample, "via=guide", "via="+via, 1))
		found := false
		for _, d := range r.Diags {
			found = found || strings.Contains(d.Msg, "invalid via=") && d.Pos.File == "" && d.Pos.Line == 10
		}
		if !found {
			t.Errorf("via=%s needs a positioned tuple diagnostic at its call site: %v", via, r.Diags)
		}
	}
}
