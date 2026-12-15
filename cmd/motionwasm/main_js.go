//go:build js && wasm

package main

import (
	"encoding/json"
	"github.com/nessalabs/nessa-video/internal/movement"
	"syscall/js"
)

func main() {
	meta, _ := json.Marshal(movement.Controls)
	js.Global().Set("reelControls", string(meta))
	js.Global().Set("reelTracks", js.FuncOf(func(_ js.Value, a []js.Value) any {
		name := a[0].String()
		p := movement.Defaults(name)
		for _, c := range movement.Controls[name] {
			v := a[1].Get(c.Name)
			if v.Type() == js.TypeNumber && v.Float() >= c.Min && v.Float() <= c.Max {
				p[c.Name] = v.Float()
			}
		}
		data, _ := json.Marshal(movement.Compile(name, p))
		return string(data)
	}))
	select {}
}
