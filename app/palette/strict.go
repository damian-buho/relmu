// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"fmt"
	"reflect"
	"strings"

	"go.yaml.in/yaml/v3"
)

// yamlElem is what Ordered exposes to strict: the type of its values.
type yamlElem interface{ yamlElem() reflect.Type }

// yamlElem returns the type of V.
func (o Ordered[V]) yamlElem() reflect.Type { return reflect.TypeOf(*new(V)) }

// strictValues rejects unknown fields in every value of a mapping.
func (o *Ordered[V]) strictValues(n *yaml.Node) error {
	for i := 1; i < len(n.Content); i += 2 {
		if err := strict(n.Content[i], reflect.TypeOf(*new(V))); err != nil {
			return err
		}
	}
	return nil
}

// strict rejects mapping keys t does not declare, as KnownFields does at the top level, and follows the yaml tags into nested shapes.
func strict(n *yaml.Node, t reflect.Type) error {
	if t == nil {
		return nil
	}
	for n.Kind == yaml.AliasNode && n.Alias != nil {
		n = n.Alias
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if o, ok := reflect.Zero(t).Interface().(yamlElem); ok {
		if n.Kind != yaml.MappingNode {
			return nil
		}
		for i := 1; i < len(n.Content); i += 2 {
			if err := strict(n.Content[i], o.yamlElem()); err != nil {
				return err
			}
		}
		return nil
	}
	switch n.Kind {
	case yaml.MappingNode:
		switch t.Kind() {
		case reflect.Struct:
			fields := strictFields(t)
			for i := 0; i+1 < len(n.Content); i += 2 {
				key := n.Content[i]
				if key.Value == "<<" {
					if err := strictMerged(n.Content[i+1], t); err != nil {
						return err
					}
					continue
				}
				f, ok := fields[key.Value]
				if !ok {
					return fmt.Errorf("line %d: field %s not found in type %s", key.Line, key.Value, t)
				}
				if err := strict(n.Content[i+1], f.Type); err != nil {
					return err
				}
			}
		case reflect.Map:
			for i := 1; i < len(n.Content); i += 2 {
				if err := strict(n.Content[i], t.Elem()); err != nil {
					return err
				}
			}
		}
	case yaml.SequenceNode:
		if t.Kind() == reflect.Slice || t.Kind() == reflect.Array {
			for _, item := range n.Content {
				if err := strict(item, t.Elem()); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// strictMerged checks every mapping a `<<` merge brings into t.
func strictMerged(n *yaml.Node, t reflect.Type) error {
	if n.Kind != yaml.SequenceNode {
		return strict(n, t)
	}
	for _, item := range n.Content {
		if err := strict(item, t); err != nil {
			return err
		}
	}
	return nil
}

// yamlFields maps the names a struct declares in its yaml tags to their fields.
func strictFields(t reflect.Type) map[string]reflect.StructField {
	fields := map[string]reflect.StructField{}
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
		switch name {
		case "-":
			continue
		case "":
			name = strings.ToLower(f.Name)
		}
		fields[name] = f
	}
	return fields
}
