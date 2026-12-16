//go:build js && wasm

// The browser uses the same frontend and evaluator as the native CLI.
package main

import (
	"fmt"
	"strings"
	"syscall/js"

	"github.com/im-anishraj/pluos/internal/lang"
)

type output struct{ strings.Builder }

func (w *output) Write(b []byte) (int, error) {
	if len(b)+w.Len() > 32768 {
		return 0, fmt.Errorf("output limit reached (32 KiB)")
	}
	return w.Builder.Write(b)
}
func run(_ js.Value, args []js.Value) any {
	source, input, action := args[0].String(), args[1].String(), args[2].String()
	var w output
	ds, err := lang.Parse("main.plu", source, "")
	for _, d := range ds {
		if d.Kind == "use" {
			err = fmt.Errorf("Use the native CLI for imports and packages.")
			break
		}
	}
	if err == nil {
		var p *lang.Program
		p, err = lang.Check(ds)
		if err == nil {
			switch action {
			case "run":
				err = p.Run(strings.NewReader(input), &w, 100_000)
			case "test":
				err = p.Test(&w, 100_000)
			case "check":
				w.WriteString("Check passed.")
			}
		}
	}
	text := w.String()
	if err != nil {
		text += err.Error()
	}
	return map[string]any{"success": err == nil, "text": text}
}
func main() { js.Global().Set("runPLUOS", js.FuncOf(run)); select {} }
