package resolve

import (
	"regexp"
	"strings"
	"time"

	c "github.com/nessalabs/nessa-video/internal/composition"
)

var momentName = regexp.MustCompile("^[A-Za-z_][A-Za-z_0-9]*$")

func (r *resolver) checkMoments(sc *c.Scene) {
	owners := map[string]int{}
	for i := range sc.Steps {
		st := &sc.Steps[i]
		for _, d := range st.Decls {
			if d.Key != "mark-start" && d.Key != "mark-end" {
				continue
			}
			if !momentName.MatchString(d.Value) {
				r.diags.Errorf(d.Pos, "use a name like arrival_1", "invalid moment name %q", d.Value)
			} else if first, dup := owners[d.Value]; dup {
				r.diags.Errorf(d.Pos, "use a distinct name per sequence call", "ambiguous moment %q, first declared at %s", d.Value, sc.Steps[first].Pos)
			} else {
				owners[d.Value] = i
			}
		}
		at, timed := st.Lookup("at")
		if st.Sound != nil && timed {
			if _, on := st.Lookup("on"); on || st.Hook != "" {
				r.diags.Errorf(st.Pos, "choose one time source", "cannot combine sound at and on")
				continue
			}
		}
		if !strings.HasPrefix(at, "@") {
			continue
		}
		if _, on := st.Lookup("on"); on || st.Hook != "" {
			r.diags.Errorf(st.Pos, "choose one timing source", "cannot combine a moment reference with on")
		}
		name := at[1:]
		if n := strings.IndexAny(name, "+-"); n >= 0 {
			offset, err := time.ParseDuration(name[n:])
			if err != nil {
				r.diags.Errorf(st.Pos, "e.g. at=@arrival-100ms", "invalid moment offset %q", name[n:])
			}
			st.MomentOffset = offset.Seconds()
			name = name[:n]
		}
		if !momentName.MatchString(name) {
			r.diags.Errorf(st.Pos, "e.g. at=@arrival", "invalid moment reference %q", at)
			continue
		}
		st.MomentRef = name
	}
	visited := map[int]int{}
	for i, st := range sc.Steps {
		if st.MomentRef == "" {
			continue
		}
		owner, ok := owners[st.MomentRef]
		if !ok {
			r.missingMoment(st)
			continue
		}
		if owner < i {
			continue
		}
		for j := i; ; {
			if pass, seen := visited[j]; seen {
				if pass == i {
					r.diags.Errorf(sc.Steps[j].Pos, "break the reference chain", "moment cycle through %q", sc.Steps[j].MomentRef)
				}
				break
			}
			visited[j] = i
			next, found := owners[sc.Steps[j].MomentRef]
			if !found {
				break
			}
			j = next
		}
		r.diags.Errorf(st.Pos, "define moments before using them", "moment %q is declared at %s", st.MomentRef, sc.Steps[owner].Pos)
	}
}

func (r *resolver) missingMoment(st c.Step) {
	r.diags.Errorf(st.Pos, "declare a mark-start or mark-end in this scene", "unknown moment %q", st.MomentRef)
}
