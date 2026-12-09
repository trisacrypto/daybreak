package web

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin/render"
	"github.com/trisacrypto/daybreak/pkg/config"
	countries "go.rtnl.ai/x/country"
	"go.rtnl.ai/x/humanize"
	"go.rtnl.ai/x/rlog"
	"go.rtnl.ai/x/typecase"
)

//go:embed all:templates
var content embed.FS

var (
	includes = []string{"*.html", "components/*.html", "components/*/*.html"}
)

// Template returns a FileSystem that contains the HTML templates.
func Templates() fs.FS {
	var (
		templateFiles fs.FS
		err           error
	)
	if templateFiles, err = fs.Sub(content, "templates"); err != nil {
		panic(fmt.Errorf("failed to create template file system: %w", err))
	}
	return templateFiles
}

// Creates a new template renderer from the default templates.
// The required templates will be specified by its path relative to the templates directory.
func NewRender(fsys fs.FS) (render *Render, err error) {
	// cSpell:ignore fsys
	render = &Render{
		templates: make(map[string]*template.Template),
	}

	var entries []fs.DirEntry
	if entries, err = fs.ReadDir(fsys, "."); err != nil {
		return nil, err
	}

	for _, entry := range entries {
		name := entry.Name()

		// Create includes pattern for the layout.
		patterns := []string{
			fmt.Sprintf("%s/*.html", name),
			fmt.Sprintf("%s/*/*.html", name),
			fmt.Sprintf("%s/*/*/*.html", name),
			fmt.Sprintf("%s/*/*/*/*.html", name),
		}

		// Specify patterns to be included for component, partial, and form templates.
		resourcePatterns := []string{
			// Components
			"%s/components/*.html",
			"%s/components/*/*.html",
			"%s/*/components/*.html",
			"%s/*/components/*/*.html",

			// Forms
			"%s/forms/*.html",
			"%s/*/forms/*.html",
			"%s/*/forms/*/*.html",

			// Partials
			"%s/*/partials/*.html",
			"%s/*/partials/*/*.html",
		}

		patternInclude := make([]string, 0, len(includes)+len(resourcePatterns)+1)
		patternInclude = append(patternInclude, includes...)

		// Helper to conditionally append a pattern if it exists.
		appendGlob := func(pattern string) {
			if globExists(fsys, pattern) {
				patternInclude = append(patternInclude, pattern)
			}
		}

		for _, patternFormat := range resourcePatterns {
			appendGlob(fmt.Sprintf(patternFormat, name))
		}

		// Ensure current layout is last in the template list.
		appendGlob(fmt.Sprintf("%s/*.html", name))

		// Add templates to the renderer.
		for _, pattern := range patterns {
			if err = render.AddPattern(fsys, pattern, patternInclude...); err != nil {
				return nil, err
			}
		}
	}

	return render, nil
}

func globExists(fsys fs.FS, pattern string) (exists bool) {
	names, _ := fs.Glob(fsys, pattern)
	return len(names) > 0
}

// Implements the render.HTMLRender interface for gin.
type Render struct {
	templates map[string]*template.Template
	funcs     template.FuncMap
}

var _ render.HTMLRender = &Render{}

func (r *Render) Instance(name string, data any) render.Render {
	return &render.HTML{
		Template: r.templates[name],
		Name:     filepath.Base(name),
		Data:     data,
	}
}

func (r *Render) AddPattern(fsys fs.FS, pattern string, includes ...string) (err error) {
	var names []string
	if names, err = fs.Glob(fsys, pattern); err != nil {
		return err
	}

	for _, name := range names {
		patterns := make([]string, 0, len(includes)+1)
		patterns = append(patterns, includes...)
		patterns = append(patterns, name)

		t := template.New(name).Funcs(r.FuncMap())
		if r.templates[name], err = t.ParseFS(fsys, patterns...); err != nil {
			return err
		}

		rlog.TraceAttrs(context.Background(), "parsed template",
			slog.String("template", name),
			slog.Any("patterns", patterns),
		)
	}
	return nil
}

// Create functions available to templates.
func (r *Render) FuncMap() template.FuncMap {
	//cSpell:ignore commaf
	if r.funcs == nil {
		r.funcs = template.FuncMap{
			"camel":        camel,
			"comma":        humanize.Comma[int64],
			"commaf":       humanize.Commaf[float64],
			"countries":    countries.Countries,
			"country":      country,
			"datetime":     datetime,
			"dict":         dict,
			"endswith":     endswith,
			"flag":         flag,
			"in":           slices.Contains[[]string, string],
			"isNil":        isNil,
			"join":         join,
			"lowercase":    lowercase,
			"markdown":     markdown,
			"nextyear":     nextyear,
			"moment":       humanize.Time,
			"prettifyJSON": prettifyJSON,
			"rfc3339":      rfc3339,
			"startswith":   startswith,
			"static":       static(),
			"titlecase":    titlecase,
			"truncate":     truncate,
			"uppercase":    uppercase,
		}
	}
	return r.funcs
}

// ===========================================================================
// String Helpers
// ===========================================================================

func country(s string) string {
	if c, _ := countries.Alpha2(s); c != nil {
		return c.ShortName
	}
	return s
}

func flag(s string) string {
	if c, _ := countries.Alpha2(s); c != nil {
		return c.Flag()
	}
	return ""
}

func titlecase(s string) string {
	return typecase.Title(s)
}

func lowercase(s string) string {
	return strings.ToLower(s)
}

func uppercase(s string) string {
	return strings.ToUpper(s)
}

func camel(s string) string {
	return typecase.Camel(s)
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func datetime(t time.Time) string {
	return t.Format("January 2, 2006 3:04 PM")
}

func rfc3339(t time.Time) string {
	return t.Format(time.RFC3339)
}

func isNil(v any) bool {
	return v == nil
}

// Join a slice of strings with a separator.
func join(s []string, separator string) string {
	switch len(s) {
	case 0:
		return ""
	case 1:
		return s[0]
	default:
		return strings.Join(s, separator)
	}
}

// Return the static path for a given asset.
func static() func(path string) string {
	// Load the configuration to determine if static files are served from the
	// filesystem or via a CDN. This will allow us to collect static files.
	conf := config.MustGet()
	if !conf.Static.Serve {
		baseURL, _ := url.Parse(conf.Static.URL)
		return func(path string) string {
			// Trim leading slash from the path to ensure it is relative to base URL.
			path = strings.TrimPrefix(path, "/")
			return baseURL.JoinPath(path).String()
		}
	}

	prefix := conf.Static.URL
	return func(path string) string {
		path = strings.TrimPrefix(path, "/")
		return prefix + "/" + path
	}
}

func startswith(s, prefix string) bool {
	return strings.HasPrefix(s, prefix)
}

func endswith(s, suffix string) bool {
	return strings.HasSuffix(s, suffix)
}

func dict(values ...interface{}) (map[string]interface{}, error) {
	if len(values)%2 != 0 {
		return nil, errors.New("invalid dict call")
	}
	dict := make(map[string]interface{}, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			return nil, errors.New("dict keys must be strings")
		}
		dict[key] = values[i+1]
	}
	return dict, nil
}

func prettifyJSON(v json.RawMessage) string {
	if len(v) == 0 {
		return ""
	}

	var buf bytes.Buffer
	if err := json.Indent(&buf, v, "", "    "); err == nil {
		return buf.String()
	}
	return ""
}

func nextyear() string {
	return time.Now().AddDate(1, 0, 0).Format("2006-01-02")
}
