//go:build ignore

// create-skill generates a SKILL.md for the micro editor and writes it to
// stdout. The skill inlines the complete text of every help topic in
// runtime/help plus the README, so that an agent invoking the skill has micro's
// entire user-facing documentation in context and can give expert advice on
// usage and configuration.
//
// Regenerate the skill whenever the docs change:
//
//	go run tools/create-skill.go > path/to/micro/SKILL.md
//
// All factual content about micro comes from the copied docs; only the
// evergreen scaffolding below is authored here, so the skill can never diverge
// from the documentation it ships with.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// helpOrder is the pedagogical order in which known help topics are presented:
// overview first, then configuration from the ground up. Any topic present in
// runtime/help but absent here is appended alphabetically, so a newly added
// doc is never silently dropped.
var helpOrder = []string{
	"help.md",
	"tutorial.md",
	"defaultkeys.md",
	"keybindings.md",
	"commands.md",
	"options.md",
	"copypaste.md",
	"colors.md",
	"plugins.md",
}

const frontmatter = `---
name: micro
description: Expert reference for the micro terminal-based text editor (github.com/zyedidia/micro) — the ` + "`micro`" + ` command. Use this skill whenever the user asks about micro the editor: configuring it, keybindings and rebinding keys, the command bar and commands, options/settings, colorschemes and syntax highlighting, writing or managing plugins, copy/paste (including over SSH), or how any micro feature works. Trigger it even when the user does not say "skill" — any question about using or configuring the micro editor qualifies.
---
`

const orientation = `# micro editor expert reference

This skill turns you into an expert on the [micro](https://github.com/zyedidia/micro)
terminal-based text editor. The complete text of micro's built-in help topics
(everything reachable via ` + "`> help <topic>`" + ` inside the editor) and the
project README are inlined below, copied verbatim from the micro source tree.

Read the relevant sections before answering, then advise the user precisely.

## How to use this reference

- Answer from the inlined docs below, not from memory. When micro's behavior is
  in question, the text here is authoritative.
- Use exact names: micro's key names (e.g. ` + "`Ctrl-e`, `Alt-g`" + `), command
  names, option keys, and colorscheme group names are precise. Quote them exactly
  as written in the docs.
- When the user wants to change behavior, point them at the concrete mechanism:
  a ` + "`bindings.json`" + ` entry, a ` + "`settings.json`" + ` option, a
  ` + "`> command`" + `, or an ` + "`init.lua`" + ` snippet — with the exact syntax
  from the docs.
- Distinguish default keybindings (see the defaultkeys topic) from the full
  rebinding system (the keybindings topic).
- For anything the docs do not cover, say so plainly rather than guessing.

`

func main() {
	root := repoRoot()
	helpDir := filepath.Join(root, "runtime", "help")
	helpFiles := orderedHelpFiles(helpDir)

	var b strings.Builder
	b.WriteString(frontmatter)
	b.WriteString(orientation)

	b.WriteString("## Contents\n\n")
	b.WriteString("The following documents are reproduced verbatim below, in order:\n\n")
	b.WriteString("1. `README.md` — project overview and feature summary\n")
	for i, f := range helpFiles {
		fmt.Fprintf(&b, "%d. `runtime/help/%s`\n", i+2, f)
	}
	b.WriteString("\n")

	writeDoc(&b, "README.md", mustRead(filepath.Join(root, "README.md")))
	for _, f := range helpFiles {
		writeDoc(&b, "runtime/help/"+f, mustRead(filepath.Join(helpDir, f)))
	}

	fmt.Print(b.String())
}

// writeDoc appends a doc verbatim, preceded by a rule and a provenance marker so
// a reader can see which source file each section came from.
func writeDoc(b *strings.Builder, source, content string) {
	b.WriteString("\n---\n\n")
	fmt.Fprintf(b, "<!-- Verbatim copy of %s from the micro source tree. -->\n\n", source)
	b.WriteString(strings.TrimRight(content, "\n"))
	b.WriteString("\n")
}

// orderedHelpFiles returns the .md files in helpDir sorted by helpOrder, with
// any unlisted files appended in alphabetical order.
func orderedHelpFiles(helpDir string) []string {
	entries, err := os.ReadDir(helpDir)
	if err != nil {
		fatal(err)
	}

	present := map[string]bool{}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			present[e.Name()] = true
		}
	}

	var ordered []string
	rank := map[string]int{}
	for i, name := range helpOrder {
		rank[name] = i
		if present[name] {
			ordered = append(ordered, name)
			delete(present, name)
		}
	}

	var rest []string
	for name := range present {
		rest = append(rest, name)
	}
	sort.Strings(rest)
	return append(ordered, rest...)
}

func repoRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		fatal(fmt.Errorf("cannot determine source location"))
	}
	return filepath.Dir(filepath.Dir(file))
}

func mustRead(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		fatal(err)
	}
	return string(data)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "create-skill:", err)
	os.Exit(1)
}
