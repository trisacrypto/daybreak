package config

import (
	"go.rtnl.ai/confire"
)

type EndeavorConfig struct {
	ClientID     string `env:"ENDEAVOR_CLIENT_ID" desc:"the client ID for accessing the Endeavor API"`
	ClientSecret string `env:"ENDEAVOR_CLIENT_SECRET" desc:"the client secret for accessing the Endeavor API"`
}

func (c EndeavorConfig) Enabled() bool {
	return c.ClientID != "" && c.ClientSecret != ""
}

func (c *EndeavorConfig) Validate() (err error) {
	// Endeavor is optional, but if one credential is set then both are required.
	if c.ClientID != "" || c.ClientSecret != "" {
		if c.ClientID == "" {
			err = confire.Join(err, confire.Required("endeavor", "clientID"))
		}
		if c.ClientSecret == "" {
			err = confire.Join(err, confire.Required("endeavor", "clientSecret"))
		}
	}
	return err
}
