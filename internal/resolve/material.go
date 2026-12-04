package resolve

import (
	"crypto/sha256"
	"fmt"
	"image/color"
	"path/filepath"

	"github.com/nessalabs/nessa-video/scene3d"
)

type namedMaterial struct {
	name   string
	file   string
	finish string
	tint   color.RGBA
}

func (p worldProps) declaredMaterial() namedMaterial {
	if p.With || len(p.Args) != 1 || p.Args[0].Quoted || !identifierRE.MatchString(p.Args[0].Text) {
		p.r.diags.Errorf(p.Pos, "use material walnut finish=wood color=#805239", "material needs a single unquoted name")
		return namedMaterial{}
	}
	p.noChildren()
	p.uniqueProps()
	p.propertyKeys("color finish")
	finish, hasFinish := p.Prop("finish")
	if hasFinish && !scene3d.SupportsFinish(finish) {
		p.bad("finish", "use wood, stone, metal or brushed-metal, or omit finish for the default surface")
	}
	if _, ok := p.Prop("color"); !ok {
		p.r.diags.Errorf(p.Pos, "set a base color such as color=#805239", "material %q needs a color", p.Args[0].Text)
	}
	return namedMaterial{name: p.Args[0].Text, file: p.r.materialFile(p.File), finish: finish, tint: p.color("color", color.RGBA{})}
}

func (r *resolver) materialFile(path string) string {
	if !filepath.IsAbs(path) {
		return filepath.ToSlash(path)
	}
	if r.opt.EntryDir != "" {
		if dir, err := filepath.Abs(r.opt.EntryDir); err == nil {
			if rel, err := filepath.Rel(dir, path); err == nil {
				return filepath.ToSlash(rel)
			}
		}
	}
	// Some custom readers only supply an absolute resource name. Keep the
	// two sources distinct even if both files have the same basename.
	return fmt.Sprintf("external:%x/%s", sha256.Sum256([]byte(path)), filepath.Base(path))
}

func (m namedMaterial) bind(o *scene3d.Object) {
	o.MaterialFile, o.MaterialName, o.Finish = m.file, m.name, m.finish
}

// Object properties resolve in the file that declared the geometry, including
// after a part substitutes its parameters. An explicit tint keeps the finish.
func (p worldProps) surface(fallback color.RGBA) (namedMaterial, bool) {
	mat := namedMaterial{tint: fallback}
	if name, ok := p.Prop("material"); ok {
		decl, found := p.r.scope(p.File).materials[name]
		if found {
			mat = decl
		} else {
			p.r.diags.Errorf(p.Pos, "declare the material at the top level or import it in this file", "unknown material %q", name)
		}
	}
	_, hasTint := p.Prop("color")
	mat.tint = p.color("color", mat.tint)
	return mat, hasTint || mat.name != ""
}
