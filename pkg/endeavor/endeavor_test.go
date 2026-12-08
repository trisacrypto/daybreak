package endeavor

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

// These tests are run against the live Endeavor API and are only run if the
// ENDEAVOR_CLIENT_ID and ENDEAVOR_CLIENT_SECRET environment variables are set, which
// will only happen if the tests are run locally (and never in CI).
func TestLiveEndeavor(t *testing.T) {
	// Load environment variables from .env file
	_ = godotenv.Load()

	clientID := os.Getenv("ENDEAVOR_CLIENT_ID")
	clientSecret := os.Getenv("ENDEAVOR_CLIENT_SECRET")

	if clientID == "" || clientSecret == "" {
		t.Skip("ENDEAVOR_CLIENT_ID and ENDEAVOR_CLIENT_SECRET must be set")
	}

	client, err := New(clientID, clientSecret)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	t.Run("LEILookup", func(t *testing.T) {
		in := &LEILookupRequest{
			Name:    "Rotational Labs",
			Website: "https://rotational.io",
			Country: "US",
		}

		out, err := client.LEILookup(ctx, in)
		require.NoError(t, err)
		fmt.Printf("LEI Lookup:\n\n%+v\n\n", out)
	})

	t.Run("ResolveCounterparty", func(t *testing.T) {
		info := map[string]any{
			"name":    "Rotational Labs",
			"website": "https://rotational.io",
			"lei":     "",
			"country": "US",
			"contacts": []map[string]any{
				{
					"name":  "Rotational Support",
					"email": "support@rotational.io",
					"role":  "Support",
				},
			},
			"ivms_record":       nil,
			"vasp_categories":   []string{"Other"},
			"business_category": "BUSINESS_ENTITY",
		}
		out, err := client.ResolveCounterparty(ctx, info)
		require.NoError(t, err)
		fmt.Printf("Resolve Counterparty:\n\n%+v\n\n", out)
	})
}
