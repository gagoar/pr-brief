// Package config reads, merges, validates and writes the two-key pr-brief
// configuration. Everything else is fixed convention (see package convention).
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gagoar/pr-brief/internal/convention"
	"github.com/gagoar/pr-brief/internal/theme"
	"github.com/gagoar/pr-brief/internal/tickets"
)

// SchemaURL is the published JSON Schema location.
const SchemaURL = "https://raw.githubusercontent.com/gagoar/pr-brief/main/schema/pr-brief.schema.json"

// Scope names a config file location.
type Scope string

const (
	ScopeRepo Scope = "repo"
	ScopeUser Scope = "user"
)

// Source names where a resolved value came from.
const (
	SourceFlag    = "flag"
	SourceRepo    = "repo"
	SourceUser    = "user"
	SourceDefault = "default"
	// SourceWorkflow is a value the CI workflow passes in. The repo file wins over it.
	SourceWorkflow = "workflow"
)

// AllowedKeys lists the settings, for messages.
const AllowedKeys = "style, improve.previous, diagram.theme, diagram.format, diagram.layout, diagram.parts.process, diagram.parts.flows, tickets.pattern"

// File is the on-disk shape. Unknown keys are rejected on load.
type File struct {
	Schema  string   `json:"$schema,omitempty"`
	Version int      `json:"version"`
	Style   string   `json:"style,omitempty"`
	Improve *Improve `json:"improve,omitempty"`
	Diagram *Diagram `json:"diagram,omitempty"`
	Tickets *Tickets `json:"tickets,omitempty"`
}

// Tickets holds the ticket setting.
type Tickets struct {
	// Pattern is a regular expression (RE2) for a ticket key in text and in a branch name, such
	// as (PAY|OPS)-[0-9]+ or AB#[0-9]+. Empty means the built-in guess for Jira and Linear keys.
	Pattern string `json:"pattern,omitempty"`
}

// Diagram holds the diagram settings.
type Diagram struct {
	// Theme is a built-in theme name, or a path to a JSON theme file.
	Theme string `json:"theme,omitempty"`
	// Format is how a flow is drawn: auto (the host decides), mermaid or ascii.
	Format string `json:"format,omitempty"`
	// Layout is big-picture, code-first or custom. The two presets bundle the two parts of the
	// Change map; custom reads Parts.
	Layout string `json:"layout,omitempty"`
	// Parts chooses each part of the Change map. It needs Layout custom.
	Parts *Parts `json:"parts,omitempty"`
}

// Parts chooses what the Change map holds when the layout is custom.
type Parts struct {
	// Process is on or off: the Before and after view.
	Process string `json:"process,omitempty"`
	// Flows is visible, folded or off: the Input -> Functions -> Output diagrams.
	Flows string `json:"flows,omitempty"`
}

// Improve holds the settings of `pr-brief improve`.
type Improve struct {
	Previous string `json:"previous,omitempty"`
}

// Resolved is the merged result with the origin of each field.
type Resolved struct {
	Style          string `json:"style"`
	StyleSource    string `json:"styleSource"`
	Previous       string `json:"improve.previous"`
	PreviousSource string `json:"improve.previousSource"`
	Theme          string `json:"diagram.theme"`
	ThemeSource    string `json:"diagram.themeSource"`
	// Format is auto, mermaid or ascii. auto means the host decides (host.ResolveFormat).
	Format       string `json:"diagram.format"`
	FormatSource string `json:"diagram.formatSource"`
	// Layout is big-picture, code-first or custom. Process and Flows are what it means:
	// the two parts of the Change map (convention.PartsOf).
	Layout       string `json:"diagram.layout"`
	LayoutSource string `json:"diagram.layoutSource"`
	Process      string `json:"diagram.parts.process"`
	Flows        string `json:"diagram.parts.flows"`
	// TicketsPattern is the team's ticket pattern. Empty means the built-in guess.
	TicketsPattern       string `json:"tickets.pattern"`
	TicketsPatternSource string `json:"tickets.patternSource"`
	themeBase            string // directory of the config file that set the theme
	// Shadowed names the workflow values the repo file overrode ("style", "diagram.theme").
	Shadowed []string `json:"shadowed,omitempty"`
}

// Options controls Resolve.
type Options struct {
	RepoPath  string // path to .pr-brief.json; "" means none
	UserPath  string // path to the user file; "" means none
	FlagStyle string // --style value; "" means unset
	CI        bool   // CI ignores the user file and flags
	// Workflow holds the style and theme a CI workflow passes in, for a repo with no
	// .pr-brief.json. It applies only when CI is set, and the repo file wins over it.
	Workflow File
}

// Parse decodes and validates config bytes. Unknown keys are errors.
func Parse(data []byte) (File, error) {
	var f File
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return File{}, fmt.Errorf("invalid config: %w", err)
	}
	if dec.More() {
		return File{}, errors.New("invalid config: trailing data after JSON value")
	}
	if err := f.Validate(); err != nil {
		return File{}, err
	}
	return f, nil
}

// Validate checks the values against the allowed sets.
func (f File) Validate() error {
	if f.Version != convention.ConfigVersion {
		return fmt.Errorf("invalid config: version must be %d, got %d", convention.ConfigVersion, f.Version)
	}
	if f.Style != "" && !slices.Contains(convention.Styles, f.Style) {
		return fmt.Errorf("invalid config: style %q must be one of %s", f.Style, strings.Join(convention.Styles, ", "))
	}
	if f.Improve != nil && f.Improve.Previous != "" && !slices.Contains(convention.PreviousModes, f.Improve.Previous) {
		return fmt.Errorf("invalid config: improve.previous %q must be one of %s", f.Improve.Previous, strings.Join(convention.PreviousModes, ", "))
	}
	if f.Diagram != nil && f.Diagram.Theme != "" {
		if err := ValidThemeValue(f.Diagram.Theme); err != nil {
			return fmt.Errorf("invalid config: %w", err)
		}
	}
	if f.Diagram != nil && f.Diagram.Format != "" && !slices.Contains(convention.Formats, f.Diagram.Format) {
		return fmt.Errorf("invalid config: diagram.format %q must be one of %s", f.Diagram.Format, strings.Join(convention.Formats, ", "))
	}
	if f.Diagram != nil {
		if err := f.Diagram.validateLayout(); err != nil {
			return err
		}
	}
	if f.Tickets != nil {
		if err := tickets.ValidatePattern(f.Tickets.Pattern); err != nil {
			return fmt.Errorf("invalid config: tickets.pattern: %w", err)
		}
	}
	return nil
}

func (d *Diagram) validateLayout() error {
	if d.Layout != "" && !slices.Contains(convention.Layouts, d.Layout) {
		return fmt.Errorf("invalid config: diagram.layout %q must be one of %s", d.Layout, strings.Join(convention.Layouts, ", "))
	}
	if d.Parts == nil {
		return nil
	}
	if d.Layout != convention.LayoutCustom {
		return errors.New("invalid config: diagram.parts needs diagram.layout custom; set diagram.layout custom first")
	}
	if d.Parts.Process != "" && !slices.Contains(convention.ProcessModes, d.Parts.Process) {
		return fmt.Errorf("invalid config: diagram.parts.process %q must be one of %s", d.Parts.Process, strings.Join(convention.ProcessModes, ", "))
	}
	if d.Parts.Flows != "" && !slices.Contains(convention.FlowModes, d.Parts.Flows) {
		return fmt.Errorf("invalid config: diagram.parts.flows %q must be one of %s", d.Parts.Flows, strings.Join(convention.FlowModes, ", "))
	}
	return checkParts(convention.PartsOf(convention.LayoutCustom, d.Parts.Process, d.Parts.Flows))
}

// checkParts refuses a layout with nothing in it. Use the no-diagram marker for that.
func checkParts(process, flows string) error {
	if process == convention.ProcessOff && flows == convention.FlowsOff {
		return errors.New("invalid config: diagram.parts.process off and diagram.parts.flows off leave nothing to draw; keep one of them on")
	}
	return nil
}

// validWorkflow checks the values a workflow passes in. A workflow names a built-in
// theme only: a path would point into a checkout the workflow does not control.
func validWorkflow(f File) error {
	if f.Style != "" && !slices.Contains(convention.Styles, f.Style) {
		return fmt.Errorf("workflow input style %q must be one of %s", f.Style, strings.Join(convention.Styles, ", "))
	}
	if f.Diagram != nil && f.Diagram.Theme != "" && !theme.IsBuiltin(f.Diagram.Theme) {
		return fmt.Errorf("workflow input theme %q must be a built-in theme (%s); put a custom theme in .pr-brief.json", f.Diagram.Theme, strings.Join(theme.Names(), ", "))
	}
	return nil
}

// ValidThemeValue accepts a built-in theme name or a path that ends in .json.
func ValidThemeValue(v string) error {
	if theme.IsBuiltin(v) || strings.HasSuffix(v, ".json") {
		return nil
	}
	return fmt.Errorf("diagram.theme %q must be a built-in theme (%s) or a path to a .json theme file", v, strings.Join(theme.Names(), ", "))
}

// Load reads and validates one file. A missing file returns (zero, false, nil).
func Load(path string) (File, bool, error) {
	if path == "" {
		return File{}, false, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return File{}, false, nil
	}
	if err != nil {
		return File{}, false, err
	}
	f, err := Parse(data)
	if err != nil {
		return File{}, false, fmt.Errorf("%s: %w", path, err)
	}
	return f, true, nil
}

// Resolve merges flag > repo > user > default, field by field.
func Resolve(o Options) (Resolved, error) {
	r := Resolved{
		Style: convention.DefaultStyle, StyleSource: SourceDefault,
		Previous: convention.DefaultPrevious, PreviousSource: SourceDefault,
		Theme: theme.DefaultName, ThemeSource: SourceDefault,
		Format: convention.DefaultFormat, FormatSource: SourceDefault,
		Layout: convention.DefaultLayout, LayoutSource: SourceDefault,
		TicketsPatternSource: SourceDefault,
	}
	type layer struct {
		src  string
		path string
		file File
	}
	var layers []layer // lowest precedence first
	if !o.CI {
		uf, ok, err := Load(o.UserPath)
		if err != nil {
			return r, err
		}
		if ok {
			layers = append(layers, layer{SourceUser, o.UserPath, uf})
		}
	}
	if o.CI && (o.Workflow.Style != "" || (o.Workflow.Diagram != nil && o.Workflow.Diagram.Theme != "")) {
		if err := validWorkflow(o.Workflow); err != nil {
			return r, err
		}
		layers = append(layers, layer{SourceWorkflow, "", o.Workflow})
	}
	rf, ok, err := Load(o.RepoPath)
	if err != nil {
		return r, err
	}
	if ok {
		layers = append(layers, layer{SourceRepo, o.RepoPath, rf})
	}
	var parts Parts // the parts of the layer that set the layout; a layout resets them
	for _, l := range layers {
		if l.file.Style != "" {
			if r.StyleSource == SourceWorkflow {
				r.Shadowed = append(r.Shadowed, "style")
			}
			r.Style, r.StyleSource = l.file.Style, l.src
		}
		if l.file.Improve != nil && l.file.Improve.Previous != "" {
			r.Previous, r.PreviousSource = l.file.Improve.Previous, l.src
		}
		if l.file.Tickets != nil && l.file.Tickets.Pattern != "" {
			r.TicketsPattern, r.TicketsPatternSource = l.file.Tickets.Pattern, l.src
		}
		if l.file.Diagram != nil && l.file.Diagram.Format != "" {
			r.Format, r.FormatSource = l.file.Diagram.Format, l.src
		}
		if l.file.Diagram != nil && l.file.Diagram.Layout != "" {
			r.Layout, r.LayoutSource = l.file.Diagram.Layout, l.src
			parts = Parts{}
			if l.file.Diagram.Parts != nil {
				parts = *l.file.Diagram.Parts
			}
		}
		if l.file.Diagram != nil && l.file.Diagram.Theme != "" {
			if r.ThemeSource == SourceWorkflow {
				r.Shadowed = append(r.Shadowed, "diagram.theme")
			}
			r.Theme, r.ThemeSource, r.themeBase = l.file.Diagram.Theme, l.src, filepath.Dir(l.path)
		}
	}
	r.Process, r.Flows = convention.PartsOf(r.Layout, parts.Process, parts.Flows)
	if err := checkParts(r.Process, r.Flows); err != nil {
		return r, err
	}
	if !o.CI && o.FlagStyle != "" {
		if !slices.Contains(convention.Styles, o.FlagStyle) {
			return r, fmt.Errorf("--style %q must be one of %s", o.FlagStyle, strings.Join(convention.Styles, ", "))
		}
		r.Style, r.StyleSource = o.FlagStyle, SourceFlag
	}
	return r, nil
}

// Set changes one key in the file for the scope and writes it atomically.
// Allowed keys: see AllowedKeys. An empty value for "tickets.pattern" goes back to the built-in guess.
// Setting diagram.layout to a preset drops diagram.parts. Setting a part needs layout custom already.
func Set(path, key, value string) error {
	f, _, err := Load(path)
	if err != nil {
		return err
	}
	if f.Version == 0 {
		f.Version = convention.ConfigVersion
	}
	if f.Schema == "" {
		f.Schema = SchemaURL
	}
	switch key {
	case "style":
		f.Style = value
	case "improve.previous":
		if f.Improve == nil {
			f.Improve = &Improve{}
		}
		f.Improve.Previous = value
	case "diagram.theme":
		if f.Diagram == nil {
			f.Diagram = &Diagram{}
		}
		f.Diagram.Theme = value
	case "diagram.format":
		if f.Diagram == nil {
			f.Diagram = &Diagram{}
		}
		f.Diagram.Format = value
	case "diagram.layout":
		if f.Diagram == nil {
			f.Diagram = &Diagram{}
		}
		f.Diagram.Layout = value
		if value != convention.LayoutCustom {
			f.Diagram.Parts = nil // a preset means its own parts
		}
	case "diagram.parts.process", "diagram.parts.flows":
		if f.Diagram == nil || f.Diagram.Layout != convention.LayoutCustom {
			return fmt.Errorf("%s needs diagram.layout custom in the same file; set diagram.layout custom first", key)
		}
		if f.Diagram.Parts == nil {
			f.Diagram.Parts = &Parts{}
		}
		if key == "diagram.parts.process" {
			f.Diagram.Parts.Process = value
		} else {
			f.Diagram.Parts.Flows = value
		}
	case "tickets.pattern":
		if f.Tickets == nil {
			f.Tickets = &Tickets{}
		}
		f.Tickets.Pattern = value
	default:
		return fmt.Errorf("unknown key %q (allowed: %s)", key, AllowedKeys)
	}
	if err := f.Validate(); err != nil {
		return err
	}
	if key == "diagram.theme" && !theme.IsBuiltin(value) {
		// Fail now, not at the next PR, if the file is missing or unreadable.
		scope := SourceUser
		if filepath.Base(path) == ".pr-brief.json" {
			scope = SourceRepo
		}
		if _, err := loadThemeFile(value, filepath.Dir(path), scope); err != nil {
			return err
		}
	}
	return write(path, f)
}

// Init writes a starter file with the defaults. It refuses to overwrite.
func Init(path string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists", path)
	}
	return write(path, File{
		Schema: SchemaURL, Version: convention.ConfigVersion,
		Style:   convention.DefaultStyle,
		Improve: &Improve{Previous: convention.DefaultPrevious},
	})
}

// Get returns one resolved value by key.
func (r Resolved) Get(key string) (string, error) {
	switch key {
	case "style":
		return r.Style, nil
	case "improve.previous":
		return r.Previous, nil
	case "diagram.theme":
		return r.Theme, nil
	case "diagram.format":
		return r.Format, nil
	case "diagram.layout":
		return r.Layout, nil
	case "diagram.parts.process":
		return r.Process, nil
	case "diagram.parts.flows":
		return r.Flows, nil
	case "tickets.pattern":
		return r.TicketsPattern, nil
	}
	return "", fmt.Errorf("unknown key %q (allowed: %s)", key, AllowedKeys)
}

// RepoPath returns <git toplevel>/.pr-brief.json, or <dir>/.pr-brief.json
// when dir is not inside a git work tree.
func RepoPath(dir string) string {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = dir
	if out, err := cmd.Output(); err == nil {
		return filepath.Join(strings.TrimSpace(string(out)), ".pr-brief.json")
	}
	return filepath.Join(dir, ".pr-brief.json")
}

// UserPath returns the per-user config location.
func UserPath() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "pr-brief", "config.json")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "pr-brief", "config.json")
}

func write(path string, f File) error {
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".pr-brief-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// LoadTheme returns the resolved theme: a built-in, or the theme file the config names.
// A path is relative to the config file that set it. A repo config's path must stay
// inside the repo, so a pull request cannot point the gate at a file elsewhere.
func (r Resolved) LoadTheme() (theme.Theme, error) {
	if theme.IsBuiltin(r.Theme) {
		return theme.Get(r.Theme)
	}
	return loadThemeFile(r.Theme, r.themeBase, r.ThemeSource)
}

func loadThemeFile(value, base, scope string) (theme.Theme, error) {
	p := value
	if !filepath.IsAbs(p) {
		p = filepath.Join(base, p)
	} else if scope == SourceRepo {
		return theme.Theme{}, fmt.Errorf("diagram.theme %q: a repo config needs a path relative to the repo, not an absolute path", value)
	}
	p = filepath.Clean(p)
	if scope == SourceRepo {
		root, err := filepath.EvalSymlinks(base)
		if err != nil {
			root = base
		}
		real, err := filepath.EvalSymlinks(p)
		if err != nil {
			return theme.Theme{}, fmt.Errorf("diagram.theme %q: %w", value, err)
		}
		if rel, err := filepath.Rel(root, real); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return theme.Theme{}, fmt.Errorf("diagram.theme %q resolves outside the repo; keep the theme file inside it", value)
		}
		p = real
	}
	f, err := os.Open(p)
	if err != nil {
		return theme.Theme{}, fmt.Errorf("diagram.theme %q: %w", value, err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, theme.MaxFileBytes+1))
	if err != nil {
		return theme.Theme{}, err
	}
	name := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	t, err := theme.Parse(data, name)
	if err != nil {
		return theme.Theme{}, fmt.Errorf("diagram.theme %q: %w", value, err)
	}
	return t, nil
}

// ThemeFromValue loads a theme named on the command line: a built-in name, or a file
// path relative to base (the working directory) or absolute.
func ThemeFromValue(value, base string) (theme.Theme, error) {
	if theme.IsBuiltin(value) {
		return theme.Get(value)
	}
	if err := ValidThemeValue(value); err != nil {
		return theme.Theme{}, err
	}
	return loadThemeFile(value, base, SourceFlag)
}
