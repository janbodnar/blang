//go:build js && wasm

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"syscall/js"

	"blang/b"
)

type result struct {
	Diagnostics []b.Diagnostic `json:"diagnostics"`
	Error       *b.Diagnostic  `json:"error"`
	Statistics  b.Statistics   `json:"statistics"`
	Value       int64          `json:"value"`
}

func main() {
	// Keep the callback and its Go runtime alive for the life of the worker.
	js.Global().Set("bRun", js.FuncOf(run))
	select {}
}

func run(_ js.Value, args []js.Value) any {
	var output bytes.Buffer
	response := result{Diagnostics: []b.Diagnostic{}}
	if err := execute(args, &response, &output); err != nil {
		if !errors.As(err, &response.Error) {
			response.Error = &b.Diagnostic{
				Phase: b.PhaseHost, Code: b.CodeIO, Message: err.Error(),
			}
		}
	}

	// Decode the raw bytes with browser UTF-8 rules, preserving an emitted BOM.
	raw := js.Global().Get("Uint8Array").New(output.Len())
	js.CopyBytesToJS(raw, output.Bytes())
	decoder := js.Global().Get("TextDecoder").New("utf-8", map[string]any{"ignoreBOM": true})

	// The response only contains JSON primitives and Go structs of primitives.
	metadata, _ := json.Marshal(response)
	value := js.Global().Get("JSON").Call("parse", string(metadata))
	value.Set("output", decoder.Call("decode", raw))
	return value
}

func execute(args []js.Value, response *result, output *bytes.Buffer) error {
	if len(args) < 3 || len(args) > 4 ||
		args[0].Type() != js.TypeString || args[1].Type() != js.TypeString ||
		args[2].Type() != js.TypeString {
		return usage("expected bRun(source, input, profile, options?) with three strings")
	}
	profile, err := b.ParseProfile(args[2].String())
	if err != nil {
		return err
	}
	options, err := b.ResolveOptions(profile, b.Options{})
	if err != nil {
		return err
	}
	if len(args) == 4 && !args[3].IsUndefined() {
		if err := applyLimits(args[3], &options); err != nil {
			return err
		}
	}

	source := b.Source{Filename: "editor.b", Text: args[0].String()}
	program, err := b.Compile(source, profile, options)
	if err != nil {
		return err
	}
	response.Diagnostics = program.Warnings()
	execution, err := b.Run(program, strings.NewReader(args[1].String()), output, options)
	response.Statistics = execution.Statistics
	response.Value = execution.Value
	return err
}

func applyLimits(value js.Value, options *b.Options) error {
	if value.Type() != js.TypeObject || js.Global().Get("Array").Call("isArray", value).Bool() {
		return usage("options must be an object")
	}
	limits := map[string]*int64{
		"maxSteps": &options.MaxSteps, "maxMemory": &options.MaxMemory,
		"maxDepth": &options.MaxDepth, "maxOutput": &options.MaxOutput,
	}
	keys := js.Global().Get("Object").Call("keys", value)
	for i := 0; i < keys.Length(); i++ {
		name := keys.Index(i).String()
		limit, ok := limits[name]
		if !ok {
			return usage(fmt.Sprintf("unknown option %q", name))
		}
		setting := value.Get(name)
		if setting.Type() != js.TypeNumber {
			return invalidLimit(name, *limit)
		}
		number := setting.Float()
		if math.IsNaN(number) || number < 1 || number > float64(*limit) || math.Trunc(number) != number {
			return invalidLimit(name, *limit)
		}
		*limit = int64(number)
	}
	return nil
}

func invalidLimit(name string, max int64) error {
	return usage(fmt.Sprintf("%s must be an integer from 1 to %d", name, max))
}

func usage(message string) error {
	return &b.Diagnostic{Phase: b.PhaseHost, Code: b.CodeUsage, Message: message}
}
