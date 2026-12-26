package resolve

import (
	"path/filepath"
	"strconv"
	"strings"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/script"
)

func (r *resolver) sound(n *script.Node) c.Step {
	cue := &c.Sound{Pos: n.Pos, Gain: 1}
	st := c.Step{Verb: n.Kind, Pos: n.Pos, With: n.With, Sound: cue}
	if len(n.Args) != 1 || !n.Args[0].Quoted {
		r.diags.Errorf(n.Pos, `e.g. sound "click.wav"`, "sound needs one quoted WAV path")
	} else {
		a := n.Args[0]
		cue.Path = r.assetPath(n, a.Text)
		if !filepath.IsLocal(cue.Path) || !strings.EqualFold(filepath.Ext(cue.Path), ".wav") || strings.ContainsAny(cue.Path, ":\\\x00") {
			r.diags.Errorf(a.Pos, "choose a WAV inside the project", "invalid sound path %q", a.Text)
		}
	}
	seen := map[string]bool{}
	for _, p := range n.Props {
		if seen[p.Key] {
			r.diags.Errorf(p.Pos, "supply the option once", "duplicate sound option %q", p.Key)
			continue
		}
		seen[p.Key] = true
		switch p.Key {
		case "at", "on":
			st.Decls = append(st.Decls, c.Decl{Key: p.Key, Value: p.Value, Pos: p.Pos})
			if p.Key == "at" && !strings.HasPrefix(p.Value, "@") {
				r.duration(p.Value, p.Pos, true)
			}
		case "for", "fade-in", "fade-out":
			d, ok := r.duration(p.Value, p.Pos, false)
			if !ok {
				continue
			}
			switch p.Key {
			case "for":
				if d == 0 {
					r.diags.Errorf(p.Pos, "choose a positive duration", "sound for must be positive")
				}
				cue.Duration = d.Seconds()
			case "fade-in":
				cue.FadeIn = d.Seconds()
			case "fade-out":
				cue.FadeOut = d.Seconds()
			}
		case "loop", "across":
			if !r.oneOf(p.Value, p.Pos, []string{"true", "false"}, p.Key) {
				continue
			}
			if p.Key == "loop" {
				cue.Loop = p.Value == "true"
			} else {
				cue.Across = p.Value == "true"
			}
		case "gain":
			gain, err := strconv.ParseFloat(p.Value, 64)
			if err != nil || !(gain >= 0 && gain <= 4) {
				r.diags.Errorf(p.Pos, "use a linear level from 0 to 4", "invalid sound gain %q", p.Value)
			} else {
				cue.Gain = gain
			}
		default:
			r.diags.Errorf(p.Pos, "use at, gain, for, fade-in, fade-out, loop or across", "unknown sound option %q", p.Key)
		}
	}
	return st
}
