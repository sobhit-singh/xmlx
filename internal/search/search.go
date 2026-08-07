package search

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/sobhit-singh/xmlx/internal/parser"
	"github.com/sobhit-singh/xmlx/pkg/models"
)

// Options controls how patterns are matched against elements.
type Options struct {
	Pattern       string
	Text          bool
	Attrs         bool
	NodeNames     bool
	CaseSensitive bool
	Regex         bool
}

// Match is a single search hit.
type Match struct {
	Element *models.Element
	File    string
}

// matcher precompiles the pattern for efficient matching.
type matcher struct {
	opts  Options
	plain string
	re    *regexp.Regexp
}

func newMatcher(opts Options) (*matcher, error) {
	m := &matcher{opts: opts}
	if opts.Regex {
		expr := opts.Pattern
		if !opts.CaseSensitive {
			expr = "(?i)" + expr
		}
		re, err := regexp.Compile(expr)
		if err != nil {
			return nil, fmt.Errorf("invalid regex: %w", err)
		}
		m.re = re
	} else {
		if !opts.CaseSensitive {
			m.plain = strings.ToLower(opts.Pattern)
		} else {
			m.plain = opts.Pattern
		}
	}
	return m, nil
}

// matches reports whether s contains the pattern.
func (m *matcher) matches(s string) bool {
	if m.re != nil {
		return m.re.MatchString(s)
	}
	if !m.opts.CaseSensitive {
		s = strings.ToLower(s)
	}
	return strings.Contains(s, m.plain)
}

// elementMatches reports whether any selected field of e matches.
func (m *matcher) elementMatches(e *models.Element) bool {
	if e == nil {
		return false
	}
	if m.opts.Text && m.matches(e.Text) {
		return true
	}
	if m.opts.Attrs {
		for _, v := range e.Attributes {
			if m.matches(v) {
				return true
			}
		}
	}
	if m.opts.NodeNames && m.matches(e.Name) {
		return true
	}
	return false
}

// Doc searches a parsed document and returns matching elements.
func Doc(doc *models.XMLDocument, opts Options) ([]*models.Element, error) {
	m, err := newMatcher(opts)
	if err != nil {
		return nil, err
	}
	var out []*models.Element
	if doc == nil || doc.Root == nil {
		return out, nil
	}
	var walk func(e *models.Element)
	walk = func(e *models.Element) {
		if m.elementMatches(e) {
			out = append(out, e)
		}
		for _, ch := range e.Children {
			walk(ch)
		}
	}
	walk(doc.Root)
	return out, nil
}

// Files searches the given paths. When recursive is set, directories are
// walked and files are filtered by the include/exclude globs (matched
// against the base name). Explicit file arguments are always searched,
// regardless of the globs.
func Files(paths []string, opts Options, recursive bool, include, exclude []string) ([]Match, error) {
	files, err := expandFiles(paths, recursive, include, exclude)
	if err != nil {
		return nil, err
	}

	var matches []Match
	p := parser.NewDefaultParser()
	for _, f := range files {
		doc, perr := p.ParseFile(f)
		if perr != nil {
			return nil, fmt.Errorf("%s: %w", f, perr)
		}
		els, serr := Doc(doc, opts)
		if serr != nil {
			return nil, serr
		}
		for _, e := range els {
			matches = append(matches, Match{Element: e, File: f})
		}
	}
	return matches, nil
}

// expandFiles resolves input paths into a de-duplicated file list.
func expandFiles(paths []string, recursive bool, include, exclude []string) ([]string, error) {
	var files []string
	seen := make(map[string]bool)
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			if !seen[p] {
				seen[p] = true
				files = append(files, p)
			}
			continue
		}
		if !recursive {
			return nil, fmt.Errorf("%s is a directory (use --recursive to search directories)", p)
		}
		err = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			name := filepath.Base(path)
			if (len(include) > 0 && !globMatchAny(name, include)) || (len(exclude) > 0 && globMatchAny(name, exclude)) {
				return nil
			}
			if !seen[path] {
				seen[path] = true
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

// globMatchAny reports whether name matches any of the glob patterns.
// An empty pattern list never matches.
func globMatchAny(name string, patterns []string) bool {
	if len(patterns) == 0 {
		return true
	}
	for _, pat := range patterns {
		if ok, _ := filepath.Match(pat, name); ok {
			return true
		}
	}
	return false
}
