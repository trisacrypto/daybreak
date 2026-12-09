package web

import (
	"bytes"
	"html/template"
	"regexp"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// CSS classes that are added to the HTML elements rendered from markdown.
var markdownClasses = map[string]string{
	"h1":    "h2 mb-4",
	"h2":    "h3 mt-4 mb-3",
	"h3":    "h4 mt-4 mb-2",
	"p":     "mb-3",
	"table": "table table-sm",
}

var (
	// Markdown renderer with GitHub flavored markdown that adds CSS classes to the
	// rendered elements. Raw HTML in the markdown is not rendered (goldmark default).
	md = goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(
			parser.WithASTTransformers(util.Prioritized(&classTransformer{classes: markdownClasses}, 100)),
		),
	)

	// Sanitization policy that ensures the rendered markdown is safe HTML, allowing
	// only simple class names on the elements that classes are added to.
	sanitizer = newSanitizer()
)

func newSanitizer() *bluemonday.Policy {
	policy := bluemonday.UGCPolicy()
	policy.AllowAttrs("class").Matching(regexp.MustCompile(`^[a-zA-Z0-9_\- ]+$`)).OnElements("h1", "h2", "h3", "p")
	return policy
}

// Renders the markdown string as sanitized HTML that is safe to include in templates.
func markdown(s string) (_ template.HTML, err error) {
	var buf bytes.Buffer
	if err = md.Convert([]byte(s), &buf); err != nil {
		return "", err
	}

	//nolint:gosec // the HTML is sanitized by the bluemonday policy.
	return template.HTML(sanitizer.SanitizeBytes(buf.Bytes())), nil
}

// classTransformer adds CSS classes to headings and paragraphs in the markdown AST.
type classTransformer struct {
	classes map[string]string
}

var headingTags = [...]string{"", "h1", "h2", "h3", "h4", "h5", "h6"}

func (t *classTransformer) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		var tag string
		switch node := n.(type) {
		case *ast.Heading:
			if node.Level > 0 && node.Level < len(headingTags) {
				tag = headingTags[node.Level]
			}
		case *ast.Paragraph:
			tag = "p"
		}

		if class, ok := t.classes[tag]; ok {
			n.SetAttributeString("class", []byte(class))
		}
		return ast.WalkContinue, nil
	})
}
