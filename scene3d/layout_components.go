package scene3d

import (
	"fmt"
	"iter"
	"strconv"
	"strings"
)

// LayoutNode describes one authored placement. Its ObjectCount consecutive
// draw objects may include several materials, or both a pendulum rod and bob.
// Children partition that range in draw order. A part shares its immutable
// child descriptions with other uses of the same variant.
type LayoutNode struct {
	Name, Kind, Label string
	Alias             string // optional reference name, independent of the numbered layout path
	ObjectCount       int
	Children          []LayoutNode
}

// Group numbers instances of the same name among siblings, starting at one.
// The resulting path is unique within one scene and does not depend on time.
func (n *LayoutNode) Group(parent string, ordinal int) LayoutGroup {
	return LayoutGroup{ID: parent + "/" + n.Name + "-" + strconv.Itoa(ordinal), Kind: n.Kind, Label: n.Label}
}

// InstanceCount counts placed leaf objects with a common kind and label.
type InstanceCount struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

type layoutSlot struct {
	node  *LayoutNode
	meta  LayoutGroup
	first int
}

// layoutSlots walks siblings in source order with the same numbering used
// for the world overview. The draw offset is relative to the parent node.
func layoutSlots(nodes []LayoutNode, parent string) iter.Seq[layoutSlot] {
	return func(yield func(layoutSlot) bool) {
		ordinals := make(map[string]int)
		offset := 0
		for i := range nodes {
			n := &nodes[i]
			ordinals[n.Name]++
			if !yield(layoutSlot{n, n.Group(parent, ordinals[n.Name]), offset}) {
				return
			}
			offset += n.ObjectCount
		}
	}
}

func (n *LayoutNode) contents() []InstanceCount {
	var counts []InstanceCount
	indices := make(map[[2]string]int)
	var count func(*LayoutNode)
	count = func(node *LayoutNode) {
		if len(node.Children) == 0 {
			key := [2]string{node.Kind, node.Label}
			i, found := indices[key]
			if !found {
				i = len(counts)
				indices[key] = i
				counts = append(counts, InstanceCount{Kind: node.Kind, Label: node.Label})
			}
			counts[i].Count++
			return
		}
		for i := range node.Children {
			count(&node.Children[i])
		}
	}
	count(n)
	return counts
}

// ProjectComponent inspects only matching placements. A selector is an exact
// 3d/... instance path, a part name, an authored inspect label, or a
// world-relative chain of named instances such as "rig.needle".
// Counts include offscreen placements. Boxes use the same clipped, conservative
// projection as Project. A selector absent from this world returns zero rows.
func (p *LayoutProjector) ProjectComponent(w *World, width, height int, seconds float64, selector string) ([]ProjectedGroup, error) {
	camera, t, err := p.view(w, width, height, seconds)
	if err != nil {
		return nil, err
	}
	var rows []ProjectedGroup
	exact := strings.HasPrefix(selector, "3d/")
	var visit func([]LayoutNode, string, []Object, string) error
	visit = func(nodes []LayoutNode, parent string, objects []Object, aliasPath string) error {
		head, tail, hasChild := strings.Cut(aliasPath, ".")
		for slot := range layoutSlots(nodes, parent) {
			n, meta, first := slot.node, slot.meta, slot.first
			if first < 0 || first > len(objects) || n.ObjectCount < 0 || n.ObjectCount > len(objects)-first {
				return fmt.Errorf("layout %s has an invalid draw range", meta.ID)
			}
			placed := objects[first : first+n.ObjectCount]
			aliasMatch := n.Alias != "" && n.Alias == head
			matches := selector == meta.ID || !exact && (selector == n.Name || selector == n.Label || aliasMatch && !hasChild)
			if matches {
				bounds := projectedBounds{bounds: emptyBox2()}
				for i := range placed {
					p.include(&bounds, &placed[i], camera, t, w.Gravity, width, height)
				}
				row := bounds.row(meta)
				if len(n.Children) > 0 {
					row.Contents = n.contents()
					for child := range layoutSlots(n.Children, meta.ID) {
						if len(child.node.Children) > 0 {
							row.Children = append(row.Children, child.meta)
						}
					}
				}
				rows = append(rows, row)
			}
			if len(n.Children) > 0 && (!exact || strings.HasPrefix(selector, meta.ID+"/")) {
				childPath := ""
				if aliasMatch {
					childPath = tail
				}
				if err := visit(n.Children, meta.ID, placed, childPath); err != nil {
					return err
				}
			}
		}
		return nil
	}
	err = visit(w.Layout, "3d", w.Objects, selector)
	return rows, err
}
