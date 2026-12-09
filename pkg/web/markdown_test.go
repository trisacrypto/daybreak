package web

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMarkdown(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains []string
		excludes []string
	}{
		{
			name:  "Headings",
			input: "# Title\n\n## Section\n\n### Subsection\n\n#### Minor",
			contains: []string{
				`<h1 class="h2 mb-4">Title</h1>`,
				`<h2 class="h3 mt-4 mb-3">Section</h2>`,
				`<h3 class="h4 mt-4 mb-2">Subsection</h3>`,
				`<h4>Minor</h4>`,
			},
		},
		{
			name:     "Paragraph",
			input:    "Some **bold** text.",
			contains: []string{`<p class="mb-3">Some <strong>bold</strong> text.</p>`},
		},
		{
			name:     "Table",
			input:    "| A | B |\n|---|---|\n| 1 | 2 |",
			contains: []string{"<table>", "<td>1</td>"},
		},
		{
			name:     "RawHTML",
			input:    "<script>alert('xss')</script>\n\n<div class=\"evil\" onclick=\"alert(1)\">hi</div>",
			excludes: []string{"<script", "onclick", `class="evil"`},
		},
		{
			name:     "JavascriptLink",
			input:    "[click](javascript:alert(1))",
			excludes: []string{"javascript:"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := markdown(tc.input)
			require.NoError(t, err, "expected markdown to render without error")

			for _, s := range tc.contains {
				require.Contains(t, string(out), s, "expected rendered HTML to contain %q", s)
			}

			for _, s := range tc.excludes {
				require.NotContains(t, string(out), s, "expected unsafe content %q to be removed from rendered HTML", s)
			}
		})
	}
}
