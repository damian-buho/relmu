// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

// Output formats --format takes; human is for a terminal, the others for scripts and documents.
const (
	formatHuman    = "human"
	formatJSON     = "json"
	formatYAML     = "yaml"
	formatMarkdown = "markdown"
	formatTSV      = "tsv"
)

// outputFormats lists every --format value in help order.
var outputFormats = []string{formatHuman, formatJSON, formatYAML, formatMarkdown, formatTSV}

// markdownAnnotation marks a command that renders --format markdown.
const markdownAnnotation = "relmu/markdown"

// textOnlyAnnotation marks a command whose output stays text whatever --format says, so its help hides the flag.
const textOnlyAnnotation = "relmu/text-only"

// textOnly marks cmd as printing text whatever --format says.
func textOnly(cmd *cobra.Command) *cobra.Command {
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations[textOnlyAnnotation] = annotationOn
	return cmd
}

// withMarkdown marks cmd as rendering --format markdown.
func withMarkdown(cmd *cobra.Command) *cobra.Command {
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations[markdownAnnotation] = annotationOn
	return cmd
}

// checkFormat refuses a --format value relmu does not know, or markdown on a command that has no Markdown form.
func checkFormat(cmd *cobra.Command, f string) error {
	if !slices.Contains(outputFormats, f) {
		return usageErr("--format takes %s, not %q.", strings.Join(outputFormats, ", "), f)
	}
	if f == formatMarkdown && cmd.Annotations[markdownAnnotation] == "" {
		return usageErr("relmu %s has no Markdown output; use human, json, yaml or tsv.", cmd.Name())
	}
	return nil
}

// structured says whether output is data (JSON or YAML) rather than text.
func (a *app) structured() bool { return a.format == formatJSON || a.format == formatYAML }

// tsv says whether output is one tab-separated record per line.
func (a *app) tsv() bool { return a.format == formatTSV }

// printData writes v to stdout as indented JSON or block YAML, per --format.
func (a *app) printData(v any) error { return a.encode(a.rawOut, v) }

// encode writes v to w as indented JSON, or as YAML keeping the JSON keys and their order.
func (a *app) encode(w io.Writer, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	if a.format != formatYAML {
		_, err := w.Write(buf.Bytes())
		return err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(buf.Bytes(), &doc); err != nil {
		return err
	}
	block(&doc)
	ye := yaml.NewEncoder(w)
	ye.SetIndent(2)
	return ye.Encode(&doc)
}

// block drops the flow style JSON parses into, so YAML prints one key per line and quotes only where it must.
func block(n *yaml.Node) {
	n.Style = 0
	for _, c := range n.Content {
		block(c)
	}
}
