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

// ComponentRange identifies a placement and its consecutive draw objects in the world.
type ComponentRange struct {
	LayoutGroup
	First, Count int
	node         *LayoutNode
}

// SelectComponents resolves an exact 3d/... path, part name, inspect label, or
// world-relative alias chain (such as "rig.needle") without drawing the scene.
func (w *World) SelectComponents(selector string) ([]ComponentRange, error) {
	var rows []ComponentRange
	exact := strings.HasPrefix(selector, "3d/")
	var visit func([]LayoutNode, string, int, int, string) error
	visit = func(nodes []LayoutNode, parent string, base, count int, aliasPath string) error {
		head, tail, hasChild := strings.Cut(aliasPath, ".")
		for slot := range layoutSlots(nodes, parent) {
			n, meta, first := slot.node, slot.meta, slot.first
			if first < 0 || first > count || n.ObjectCount < 0 || n.ObjectCount > count-first {
				return fmt.Errorf("layout %s has an invalid draw range", meta.ID)
			}
			aliasMatch := n.Alias != "" && n.Alias == head
			if selector == meta.ID || !exact && (selector == n.Name || selector == n.Label || aliasMatch && !hasChild) {
				rows = append(rows, ComponentRange{meta, base + first, n.ObjectCount, n})
			}
			if len(n.Children) > 0 && (!exact || strings.HasPrefix(selector, meta.ID+"/")) {
				childPath := ""
				if aliasMatch {
					childPath = tail
				}
				if err := visit(n.Children, meta.ID, base+first, n.ObjectCount, childPath); err != nil {
					return err
				}
			}
		}
		return nil
	}
	err := visit(w.Layout, "3d", 0, len(w.Objects), selector)
	return rows, err
}

// ProjectComponent projects the same placements used by pixel and mesh queries.
// Counts include offscreen placements; boxes are conservative and ignore occlusion.
func (p *LayoutProjector) ProjectComponent(w *World, width, height int, seconds float64, selector string) ([]ProjectedGroup, error) {
	camera, t, err := p.view(w, width, height, seconds)
	if err != nil {
		return nil, err
	}
	components, err := w.SelectComponents(selector)
	if err != nil {
		return nil, err
	}
	var rows []ProjectedGroup
	for _, component := range components {
		bounds := projectedBounds{bounds: emptyBox2()}
		for i := component.First; i < component.First+component.Count; i++ {
			p.include(&bounds, &w.Objects[i], camera, t, w.Gravity, width, height)
		}
		row := bounds.row(component.LayoutGroup)
		n := component.node
		if len(n.Children) > 0 {
			row.Contents = n.contents()
			for child := range layoutSlots(n.Children, row.ID) {
				if len(child.node.Children) > 0 {
					row.Children = append(row.Children, child.meta)
				}
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}
