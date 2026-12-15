package main

import (
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/internal/resolve"
)

func TestGameAssetSearch(t *testing.T) {
	var out, stderr strings.Builder
	if status := assetsCommand(strings.Fields("--game star player car parcel delivery hero stars vehicle"), &out, &stderr); status != 0 {
		t.Fatal(stderr.String())
	}
	want := `    asset collectible-star role=pickup
    asset cloud-pilot role=player
    asset rally-car role=car
    asset parcel role=parcel # game=city
    asset mailbox role=delivery # game=city
`
	if out.String() != want {
		t.Fatal(out.String())
	}
	r := resolve.Script("video \"Search\"\nscene play\n  world game=city\n" + out.String())
	if r.Diags.HasErrors() {
		t.Fatal(r.Diags)
	}
}

func TestGameAssetQueries(t *testing.T) {
	for _, tc := range []struct {
		query, match string
		status       int
	}{
		{"Delivery Van", "asset delivery-van role=car", 0},
		{"package", "asset parcel role=parcel", 0},
		{"cargo", "unknown asset", 1},
		{"collectible-starr", "did you mean asset collectible-star?", 1},
		{"ramp", "asset ramp role=ramp", 0},
	} {
		var out, stderr strings.Builder
		status := assetsCommand([]string{"--game", tc.query}, &out, &stderr)
		if status != tc.status || !strings.Contains(out.String()+stderr.String(), tc.match) {
			t.Errorf("%s: %d %s %s", tc.query, status, out.String(), stderr.String())
		}
	}
	r := resolve.Script("video \"Search\"\nscene play\n  world game=island\n    asset cloud-pilot\n    asset star\n")
	if !r.Diags.HasErrors() || !strings.Contains(r.Diags[0].Msg, "collectible-star") {
		t.Fatal(r.Diags)
	}
}
