// Command gendocs regenerates docs/CLI_REFERENCE.md from the live cobra
// command definitions, so the CLI reference can never drift from the code.
//
// Usage:
//
//	go run ./cmd/gendocs
//
// The static prose (common patterns, exit codes, tips) lives in
// docs/cli-skeleton.md; everything between the <!-- CLI:TOC --> and
// <!-- CLI:COMMANDS --> markers is regenerated on every run.
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/sobhit-singh/xmlx/cmd/xmlx/commands"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	rootDir      = "." // repository root, relative to the working directory
	outputPath   = "docs/CLI_REFERENCE.md"
	skeletonPath = "docs/cli-skeleton.md"

	tocMarker         = "<!-- CLI:TOC -->"
	commandsMarker    = "<!-- CLI:COMMANDS -->"
	globalFlagsMarker = "<!-- CLI:GLOBAL-FLAGS -->"
)

func main() {
	root := commands.NewRootCommand()

	var sections []string
	var toc []string

	for _, cmd := range root.Commands() {
		// Skip cobra's hidden helpers (completion, help) and anything
		// explicitly hidden from the CLI surface.
		if cmd.Hidden {
			continue
		}
		sections = append(sections, renderCommand(cmd))
		toc = append(toc, fmt.Sprintf("- [%s](#%s)", cmd.Name(), cmd.Name()))
	}

	skeleton, err := os.ReadFile(skeletonPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "gendocs: read skeleton: %v\n", err)
		os.Exit(1)
	}

	doc := string(skeleton)
	doc = strings.ReplaceAll(doc, tocMarker, strings.Join(toc, "\n"))
	doc = strings.ReplaceAll(doc, globalFlagsMarker, renderFlagTable(root.PersistentFlags()))
	doc = strings.ReplaceAll(doc, commandsMarker, strings.Join(sections, "\n"))

	if err := os.WriteFile(outputPath, []byte(doc), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "gendocs: write: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("gendocs: regenerated %s (%d commands)\n", outputPath, len(toc))
}

// renderCommand produces the markdown section for a single subcommand.
func renderCommand(cmd *cobra.Command) string {
	var b strings.Builder

	fmt.Fprintf(&b, "## %s\n\n", cmd.Name())
	if cmd.Short != "" {
		fmt.Fprintf(&b, "%s\n\n", cmd.Short)
	}
	if cmd.Long != "" && cmd.Long != cmd.Short {
		fmt.Fprintf(&b, "%s\n\n", strings.TrimSpace(cmd.Long))
	}

	fmt.Fprintf(&b, "### Usage\n\n```\n%s\n```\n\n", cmd.UseLine())
	fmt.Fprint(&b, renderFlags("Flags", cmd.LocalFlags()))

	return b.String()
}

// renderFlags renders a pflag set as a markdown table with a heading.
func renderFlags(title string, flags *pflag.FlagSet) string {
	rows := flagRows(flags)
	if len(rows) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "### %s\n\n| Flag | Description |\n|------|-------------|\n", title)
	for _, r := range rows {
		b.WriteString(r)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	return b.String()
}

// renderFlagTable renders only the table without a heading, for the
// Global Options block inside the skeleton (which has its own heading).
func renderFlagTable(flags *pflag.FlagSet) string {
	rows := flagRows(flags)
	if len(rows) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("| Flag | Description |\n|------|-------------|\n")
	for _, r := range rows {
		b.WriteString(r)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	return b.String()
}

// flagRows converts a flag set into sorted table rows.
func flagRows(flags *pflag.FlagSet) []string {
	var rows []string
	flags.VisitAll(func(f *pflag.Flag) {
		name := flagSyntax(f)
		usage := f.Usage
		if f.DefValue != "" && f.DefValue != "false" && f.DefValue != "0" {
			usage = fmt.Sprintf("%s (default %s)", usage, f.DefValue)
		}
		rows = append(rows, fmt.Sprintf("| `%s` | %s |", name, usage))
	})
	sort.Strings(rows)
	return rows
}

// flagSyntax renders "-s, --name" or "--name" for a flag.
func flagSyntax(f *pflag.Flag) string {
	parts := []string{"--" + f.Name}
	if f.Shorthand != "" {
		parts = append([]string{"-" + f.Shorthand}, parts...)
	}
	return strings.Join(parts, ", ")
}
