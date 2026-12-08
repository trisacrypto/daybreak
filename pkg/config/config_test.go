package config_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/trisacrypto/daybreak/pkg/config"
	"go.rtnl.ai/confire"
	"go.rtnl.ai/confire/contest"
	"go.rtnl.ai/x/rlog"
)

// The values in the test environment variables should result a configuration that is
// equal to the validConfig variable when processed. Anytime a configuration value is
// added to this package, it should be added to this map and have a non-default value
// for testing and validation purposes.
var testEnv = contest.Env{
	"DAYBREAK_MAINTENANCE":          "true",
	"DAYBREAK_MODE":                 "debug",
	"DAYBREAK_LOG_LEVEL":            "debug",
	"DAYBREAK_CONSOLE_LOG":          "true",
	"DAYBREAK_BIND_ADDR":            ":8888",
	"DAYBREAK_ORIGIN":               "http://localhost:8888",
	"DAYBREAK_ALLOW_ORIGINS":        "http://localhost:8888",
	"DAYBREAK_DATABASE_URL":         "sqlite3:///daybreak.db",
	"DAYBREAK_READ_HEADER_TIMEOUT":  "8s",
	"DAYBREAK_WRITE_TIMEOUT":        "16s",
	"DAYBREAK_IDLE_TIMEOUT":         "32s",
	"DAYBREAK_SHUTDOWN_TIMEOUT":     "64s",
	"DAYBREAK_STATIC_SERVE":         "false",
	"DAYBREAK_STATIC_ROOT":          "../web/static",
	"DAYBREAK_STATIC_URL":           "https://example.com/static",
	"GOOGLE_CLIENT_ID":              "google-client-id",
	"GOOGLE_CLIENT_SECRET":          "google-client-secret",
	"DAYBREAK_AUTH_ALLOWED_DOMAINS": "travelrule.io,rotational.io",
	"DAYBREAK_AUTH_SESSION_KEY":     "ZYAPVCp/BMoFvrJL+fEmDpmWevm318AHuP1bXC3Ml34=",
	"ENDEAVOR_CLIENT_ID":            "endeavor-client-id",
	"ENDEAVOR_CLIENT_SECRET":        "endeavor-client-secret",
}

// This config should always pass validation and should match the testEnv.
var validConfig = config.Config{
	Maintenance:       true,
	Mode:              gin.DebugMode,
	LogLevel:          rlog.LevelDecoder(rlog.LevelDebug),
	ConsoleLog:        true,
	BindAddr:          ":8888",
	Origin:            "http://localhost:8888",
	AllowOrigins:      []string{"http://localhost:8888"},
	DatabaseURL:       "sqlite3:///daybreak.db",
	ReadHeaderTimeout: 8 * time.Second,
	WriteTimeout:      16 * time.Second,
	IdleTimeout:       32 * time.Second,
	ShutdownTimeout:   64 * time.Second,
	Auth: config.AuthConfig{
		ClientID:       "google-client-id",
		ClientSecret:   "google-client-secret",
		AllowedDomains: []string{"travelrule.io", "rotational.io"},
		SessionKey:     "ZYAPVCp/BMoFvrJL+fEmDpmWevm318AHuP1bXC3Ml34=",
	},
	Static: config.StaticConfig{
		Serve: false,
		Root:  "../web/static",
		URL:   "https://example.com/static",
	},
	Endeavor: config.EndeavorConfig{
		ClientID:     "endeavor-client-id",
		ClientSecret: "endeavor-client-secret",
	},
}

func TestConfig(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		t.Cleanup(testEnv.Set())

		conf, err := config.New()
		require.NoError(t, err, "could not process config from environment")
		require.Equal(t, validConfig, *conf, "valid config should be equal to the expected valid config")
	})

}

func TestDefaultConfig(t *testing.T) {
	// Remove any environment variables that may be set
	t.Cleanup(testEnv.Clear())

	// Required environment variables should be set
	os.Setenv("DAYBREAK_STATIC_ROOT", filepath.Join(os.Getenv("GOPATH"), "src", "github.com", "trisacrypto", "daybreak", "pkg", "web", "static"))
	os.Setenv("GOOGLE_CLIENT_ID", "google-client-id")
	os.Setenv("GOOGLE_CLIENT_SECRET", "google-client-secret")
	os.Setenv("DAYBREAK_AUTH_ALLOWED_DOMAINS", "travelrule.io,rotational.io")

	// Ensure the default config is valid
	conf, err := config.New()
	require.NoError(t, err, "could not process config from environment")
	require.NotEmpty(t, conf, "processed config should not be empty")
	require.False(t, conf.Endeavor.Enabled(), "endeavor should be disabled by default")
}

func TestEndeavorConfig(t *testing.T) {
	t.Run("Enabled", func(t *testing.T) {
		conf := validConfig.Endeavor
		require.True(t, conf.Enabled(), "endeavor should be enabled when client id and secret are set")
		require.NoError(t, conf.Validate(), "expected an enabled endeavor config to be valid")
	})

	t.Run("Disabled", func(t *testing.T) {
		conf := config.EndeavorConfig{}
		require.False(t, conf.Enabled(), "endeavor should be disabled when client id and secret are empty")
		require.NoError(t, conf.Validate(), "expected a disabled endeavor config to be valid")
	})

	t.Run("Partial", func(t *testing.T) {
		tests := []struct {
			conf config.EndeavorConfig
			env  string
			errs string
		}{
			{
				config.EndeavorConfig{ClientID: "endeavor-client-id"},
				"ENDEAVOR_CLIENT_SECRET",
				"invalid configuration: endeavor.clientSecret is required but not set",
			},
			{
				config.EndeavorConfig{ClientSecret: "endeavor-client-secret"},
				"ENDEAVOR_CLIENT_ID",
				"invalid configuration: endeavor.clientID is required but not set",
			},
		}

		for i, tc := range tests {
			require.False(t, tc.conf.Enabled(), "endeavor should be disabled without both client id and secret in test case %d", i)

			err := tc.conf.Validate()
			require.EqualError(t, err, tc.errs, "expected a partial endeavor config to be invalid in test case %d", i)
			require.True(t, confire.IsInvalidConfig(err), "expected a confire invalid config error in test case %d", i)

			// A partial endeavor config should also fail when processed from the
			// environment. NOTE: confire calls Validate twice on nested configs with
			// a value receiver, so the error is repeated and not compared for equality.
			cleanup := testEnv.Set()
			unset := testEnv.Clear(tc.env)
			_, err = config.New()
			unset()
			cleanup()

			require.ErrorContains(t, err, tc.errs, "expected config processing to fail without %s", tc.env)
		}
	})

	t.Run("Optional", func(t *testing.T) {
		// The endeavor credentials are not required to process a valid config.
		t.Cleanup(testEnv.Set())
		t.Cleanup(testEnv.Clear("ENDEAVOR_CLIENT_ID", "ENDEAVOR_CLIENT_SECRET"))

		expected := validConfig
		expected.Endeavor = config.EndeavorConfig{}

		conf, err := config.New()
		require.NoError(t, err, "could not process config without endeavor credentials")
		require.Equal(t, expected, *conf, "expected the endeavor config to be empty")
		require.False(t, conf.Endeavor.Enabled(), "endeavor should be disabled without credentials")
	})
}
