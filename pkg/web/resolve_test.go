package web_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/trisacrypto/daybreak/pkg/api/v1"
	"github.com/trisacrypto/daybreak/pkg/config"
	"github.com/trisacrypto/daybreak/pkg/web"
	"github.com/trisacrypto/daybreak/pkg/web/scene"
)

func TestResolveTemplates(t *testing.T) {
	// The template function map requires the static configuration to be set.
	err := config.Set(config.Config{
		Mode:         "test",
		BindAddr:     "127.0.0.1:0",
		Origin:       "http://localhost",
		AllowOrigins: []string{"http://localhost"},
		DatabaseURL:  "sqlite3:///" + t.TempDir() + "/daybreak_test.db",
		Static:       config.StaticConfig{Serve: true, Root: "static", URL: "/static"},
		Auth:         config.AuthConfig{SessionKey: "ZYAPVCp/BMoFvrJL+fEmDpmWevm318AHuP1bXC3Ml34="},
	})
	require.NoError(t, err, "could not set the test configuration")
	t.Cleanup(config.Reset)

	render, err := web.NewRender(web.Templates())
	require.NoError(t, err, "could not create the HTML renderer")

	company := &api.Company{
		ID:               uuid.MustParse("6a1d7c3e-5c2f-4b7e-9d0a-1f2e3d4c5b6a"),
		Name:             "Figours",
		Website:          "https://figours.com",
		Domain:           "figours.com",
		Country:          "NG",
		BusinessCategory: "PRIVATE_ORGANIZATION",
		VASPCategories:   []string{"Exchange", "OTC"},
		IVMS101:          json.RawMessage(`{"name":"Figours"}`),
	}

	tests := []struct {
		name     string
		template string
		data     scene.Scene
		contains []string
		excludes []string
	}{
		{
			name:     "PageAgentLoader",
			template: "pages/companies/resolve.html",
			data:     scene.New(nil).ForPage("companies:resolve").WithAPIData(company),
			contains: []string{
				`href="/static/css/agent-loader.css"`,
				`hx-get="/v1/companies/6a1d7c3e-5c2f-4b7e-9d0a-1f2e3d4c5b6a/resolve"`,
				`hx-trigger="load, resolve-retry"`,
				`class="agent-loader" role="status"`,
				"Daybreak Agent starting research &hellip;",
				"Daybreak Agent searching the web &hellip;",
				"Daybreak Agent reviewing GLEIF Directory &hellip;",
				"Daybreak Agent compiling report &hellip;",
				"Daybreak Agent editing original data &hellip;",
				"More research is required &hellip;",
				"Daybreak Agent conducting more web searches &hellip;",
				"Daybreak Agent considering approaches &hellip;",
				"More coffee is required &hellip;",
				"Daybreak Agent drafting and editing &hellip;",
				`clipPath id="agentClip2"`,
				`clipPath id="agentClip7"`,
			},
			excludes: []string{"spinner-border text-primary"},
		},
		{
			name:     "EditPageLEILookupLoader",
			template: "pages/companies/edit.html",
			data:     scene.New(nil).ForPage("companies:edit").WithAPIData(company).Update(scene.Scene{scene.Endeavor: true}),
			contains: []string{
				`href="/static/css/agent-loader.css"`,
				`id="leiLookupResults"`,
				`class="agent-loader" role="status"`,
				"Daybreak Agent starting research &hellip;",
			},
			excludes: []string{"spinner-border text-primary"},
		},
		{
			name:     "PartialReport",
			template: "partials/companies/resolve.html",
			data:     scene.New(nil).WithAPIData(company).WithAgentData("# Report\n\nResolved."),
			contains: []string{
				`data-action="popout-report"`,
				`<h1 class="h2 mb-4">Report</h1>`,
				`<p class="mb-3">Resolved.</p>`,
			},
			excludes: []string{`data-action="retry-resolve"`},
		},
		{
			name:     "PartialNoReport",
			template: "partials/companies/resolve.html",
			data:     scene.New(nil).WithAPIData(company).WithAgentData(""),
			contains: []string{
				"The agent did not return a resolution report for this company.",
				`data-action="retry-resolve"`,
			},
			excludes: []string{`data-action="popout-report"`},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			err := render.Instance(tc.template, tc.data).Render(w)
			require.NoError(t, err, "the template should render without error")

			body := w.Body.String()
			for _, s := range tc.contains {
				require.Contains(t, body, s, "expected rendered template to contain %q", s)
			}
			for _, s := range tc.excludes {
				require.NotContains(t, body, s, "expected rendered template not to contain %q", s)
			}
		})
	}
}
