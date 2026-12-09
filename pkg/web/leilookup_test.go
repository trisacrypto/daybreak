package web_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/trisacrypto/daybreak/pkg/api/v1"
	"github.com/trisacrypto/daybreak/pkg/config"
	"github.com/trisacrypto/daybreak/pkg/endeavor"
	"github.com/trisacrypto/daybreak/pkg/web"
	"github.com/trisacrypto/daybreak/pkg/web/scene"
)

func TestLEILookupPartial(t *testing.T) {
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
		result   *endeavor.LEILookupResult
		contains []string
		excludes []string
	}{
		{
			name: "Success",
			result: &endeavor.LEILookupResult{
				Success: true,
				Name:    "FIGOURS PAY INC.",
				LEI:     "984500B3F2DEFEDDFF68",
				Country: "CA",
				Sources: []string{"search.gleif.org", "https://lei.report/LEI/984500B3F2DEFEDDFF68/"},
				Reason:  "Successful lookup in GLEIF database.",
			},
			contains: []string{
				"LEI Found",
				"Successful lookup in GLEIF database.",
				`href="https://search.gleif.org"`,
				`href="https://lei.report/LEI/984500B3F2DEFEDDFF68/"`,
				`id="leiLookupForm"`,
				`hx-put="/v1/companies/6a1d7c3e-5c2f-4b7e-9d0a-1f2e3d4c5b6a"`,
				`value="FIGOURS PAY INC."`,
				`value="984500B3F2DEFEDDFF68"`,
				`<option value="CA" selected>`,
				`name="website" value="https://figours.com"`,
				`name="vasp_categories[]" value="OTC"`,
				`<textarea class="form-control font-monospace" id="leiLookupIVMS101" name="ivms101" rows="12">{
    &#34;name&#34;: &#34;Figours&#34;
}</textarea>`,
			},
		},
		{
			name: "Failure",
			result: &endeavor.LEILookupResult{
				Success: false,
				Reason:  "No entity matching name 'Digital Partners' was found.",
			},
			contains: []string{"No LEI Found", "No entity matching name &#39;Digital Partners&#39; was found."},
			excludes: []string{`id="leiLookupForm"`, "Sources"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data := scene.New(nil).WithAPIData(company)
			data[scene.LEILookup] = tc.result

			w := httptest.NewRecorder()
			err := render.Instance("partials/companies/leiLookup.html", data).Render(w)
			require.NoError(t, err, "the LEI lookup partial should render without error")

			body := w.Body.String()
			for _, s := range tc.contains {
				require.Contains(t, body, s, "expected rendered partial to contain %q", s)
			}
			for _, s := range tc.excludes {
				require.NotContains(t, body, s, "expected rendered partial not to contain %q", s)
			}
		})
	}
}
