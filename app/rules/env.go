// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package rules

import (
	"fmt"
	"reflect"
	"strings"

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/common/types"
	"cel.dev/cel-go/common/types/ref"
	"cel.dev/cel-go/ext"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/gamut"
)

const (
	// CostLimit caps the runtime cost of one evaluation.
	CostLimit = 100_000
	// NestingLimit caps the parser recursion depth of one expression.
	NestingLimit = 32
	// colourType is the CEL name NativeTypes gives Colour.
	colourType = "rules.Colour"
)

// newEnv builds the CEL environment: Colour, the colour functions and the given double variables.
func newEnv(doubles []string) (*cel.Env, error) {
	var adapter types.Adapter
	colourT := cel.ObjectType(colourType)
	opts := []cel.EnvOption{
		ext.NativeTypes(reflect.TypeFor[*Colour](), ext.ParseStructTag("json")),
		ext.Math(),
		cel.ParserRecursionLimit(NestingLimit),
		cel.Variable("fg", colourT),
		cel.Variable("bg", colourT),
		pairFunc("wcag", colourT, contrast.WCAG),
		pairFunc("apca", colourT, contrast.APCA),
		pairFunc("deltaE", colourT, contrast.DeltaEOK),
		pairFunc("deltaE00", colourT, contrast.DeltaE00),
		cel.Function("inGamut", cel.Overload("inGamut_colour_string", []*cel.Type{colourT, cel.StringType}, cel.BoolType,
			cel.BinaryBinding(func(c, space ref.Val) ref.Val {
				s := gamut.Lookup(fmt.Sprint(space.Value()))
				if s == nil {
					return types.NewErr("inGamut: unknown space %q, expected one of %s", space.Value(), spaceNames())
				}
				return types.Bool(gamut.In(colourOf(c), s, gamut.Eps))
			}))),
		cel.Function("mix",
			cel.Overload("mix_colour_colour_double", []*cel.Type{colourT, colourT, cel.DoubleType}, colourT,
				cel.FunctionBinding(func(a ...ref.Val) ref.Val { return mixVal(adapter, a[0], a[1], a[2], string(color.SpaceOKLab)) })),
			cel.Overload("mix_colour_colour_double_string", []*cel.Type{colourT, colourT, cel.DoubleType, cel.StringType}, colourT,
				cel.FunctionBinding(func(a ...ref.Val) ref.Val { return mixVal(adapter, a[0], a[1], a[2], fmt.Sprint(a[3].Value())) }))),
		cel.Function("cvd",
			cel.Overload("cvd_colour_string", []*cel.Type{colourT, cel.StringType}, colourT,
				cel.BinaryBinding(func(c, d ref.Val) ref.Val { return cvdVal(adapter, c, d, types.Double(1)) })),
			cel.Overload("cvd_colour_string_double", []*cel.Type{colourT, cel.StringType, cel.DoubleType}, colourT,
				cel.FunctionBinding(func(a ...ref.Val) ref.Val { return cvdVal(adapter, a[0], a[1], a[2]) }))),
	}
	for _, d := range doubles {
		opts = append(opts, cel.Variable(d, cel.DoubleType))
	}
	env, err := cel.NewEnv(opts...)
	if err != nil {
		return nil, err
	}
	adapter = env.CELTypeAdapter()
	return env, nil
}

// pairFunc exposes a measure of two colours as a CEL double function.
func pairFunc(name string, colourT *cel.Type, f func(a, b color.Color) float64) cel.EnvOption {
	return cel.Function(name, cel.Overload(name+"_colour_colour", []*cel.Type{colourT, colourT}, cel.DoubleType,
		cel.BinaryBinding(func(a, b ref.Val) ref.Val { return types.Double(f(colourOf(a), colourOf(b))) })))
}

// mixVal is CEL `mix(a, b, p, space)`: p is b’s share 0…1.
func mixVal(adapter types.Adapter, a, b, p ref.Val, space string) ref.Val {
	sp, err := color.ParseSpace(space)
	if err != nil {
		return types.NewErr("mix: %v", err)
	}
	out, err := color.Mix(colourOf(a), colourOf(b), float64(p.(types.Double)), sp)
	if err != nil {
		return types.NewErr("mix: %v", err)
	}
	return adapter.NativeToValue(NewColour(out))
}

// cvdVal is CEL `cvd(c, type[, severity])`: c as seen with protan, deutan or tritan deficiency, severity 1 by default.
func cvdVal(adapter types.Adapter, c, d, severity ref.Val) ref.Val {
	out, err := contrast.Simulate(colourOf(c), fmt.Sprint(d.Value()), float64(severity.(types.Double)))
	if err != nil {
		return types.NewErr("cvd: %v", err)
	}
	return adapter.NativeToValue(NewColour(out))
}

// colourOf unwraps a CEL Colour value.
func colourOf(v ref.Val) color.Color {
	switch c := v.Value().(type) {
	case *Colour:
		return c.c
	case Colour:
		return c.c
	}
	return color.Color{}
}

// spaceNames lists the gamut names inGamut accepts, comma-separated.
func spaceNames() string {
	names := make([]string, len(gamut.Spaces))
	for i, s := range gamut.Spaces {
		names[i] = s.Name
	}
	return strings.Join(names, ", ")
}
