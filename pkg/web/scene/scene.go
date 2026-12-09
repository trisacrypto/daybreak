package scene

import (
	"maps"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/trisacrypto/daybreak/pkg"
	"github.com/trisacrypto/daybreak/pkg/api/v1"
	"github.com/trisacrypto/daybreak/pkg/config"
	"github.com/trisacrypto/daybreak/pkg/endeavor"
)

var (
	// Compute the version of the package at runtime so it is static for all contexts.
	version         = pkg.Version(false)
	shortVersion    = pkg.Version(true)
	revision        = pkg.GitVersion
	buildDate       = pkg.BuildDate
	logoutURL       = "#"
	endeavorEnabled = false
)

// Keys for default Scene context items
const (
	Version      = "Version"
	ShortVersion = "ShortVersion"
	Revision     = "Revision"
	BuildDate    = "BuildDate"
	Page         = "Page"
	User         = "User"
	APIData      = "APIData"
	AgentData    = "AgentData"
	Path         = "Path"
	LogoutURL    = "LogoutURL"
	Endeavor     = "Endeavor"
)

type Scene map[string]any

func New(c *gin.Context) Scene {
	if c == nil {
		return Scene{
			Version:      version,
			ShortVersion: shortVersion,
			Revision:     revision,
			BuildDate:    buildDate,
			LogoutURL:    logoutURL,
			Endeavor:     endeavorEnabled,
		}
	}

	// Create the basic context
	context := Scene{
		Version:      version,
		ShortVersion: shortVersion,
		Revision:     revision,
		BuildDate:    buildDate,
		LogoutURL:    logoutURL,
		Endeavor:     endeavorEnabled,
	}

	// Set path from the gin context
	context[Path] = c.Request.URL.Path

	// Add the user info to the context
	session := sessions.Default(c)
	context[User] = session.Get("user")

	return context
}

func (s Scene) Update(o Scene) Scene {
	maps.Copy(s, o)
	return s
}

func (s Scene) WithAPIData(data any) Scene {
	s[APIData] = data
	return s
}

func (s Scene) WithAgentData(data any) Scene {
	s[AgentData] = data
	return s
}

func (s Scene) ForPage(page string) Scene {
	s[Page] = page
	return s
}

//============================================================================
// API Data Helpers
//============================================================================

func (s Scene) Companies() []*api.Company {
	if data, ok := s[APIData]; ok {
		if out, ok := data.([]*api.Company); ok {
			return out
		}
	}
	return nil
}

func (s Scene) Company() *api.Company {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.Company); ok {
			return out
		}
	}
	return nil
}

func (s Scene) Contacts() []*api.Contact {
	if data, ok := s[APIData]; ok {
		if out, ok := data.([]*api.Contact); ok {
			return out
		}
	}
	return nil
}

func (s Scene) Contact() *api.Contact {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.Contact); ok {
			return out
		}
	}
	return nil
}

func (s Scene) Licenses() []*api.License {
	if data, ok := s[APIData]; ok {
		if out, ok := data.([]*api.License); ok {
			return out
		}
	}
	return nil
}

func (s Scene) License() *api.License {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.License); ok {
			return out
		}
	}
	return nil
}

func (s Scene) LicenseCredentials() *api.LicenseCredentials {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.LicenseCredentials); ok {
			return out
		}
	}
	return nil
}

//============================================================================
// Agent Result Helpers
//============================================================================

func (s Scene) LEILookupResult() *endeavor.LEILookupResult {
	if data, ok := s[AgentData]; ok {
		if out, ok := data.(*endeavor.LEILookupResult); ok {
			return out
		}
	}
	return nil
}

func (s Scene) ResolvedCounterparty() string {
	if data, ok := s[AgentData]; ok {
		if out, ok := data.(string); ok {
			return out
		}
	}
	return ""
}

//============================================================================
// Configure the Scene
//============================================================================

func Configure() {
	conf, err := config.Get()
	if err != nil {
		return
	}

	// Add the Endeavor flag to the Scene
	endeavorEnabled = conf.Endeavor.Enabled()
}
