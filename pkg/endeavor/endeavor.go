package endeavor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"time"

	"github.com/trisacrypto/daybreak/pkg"
	"github.com/trisacrypto/daybreak/pkg/api/v1"
	"github.com/trisacrypto/daybreak/pkg/errors"
)

var (
	endpoint = &url.URL{
		Scheme: "https",
		Host:   "guidelight.dev",
		Path:   "/api/daybreak",
	}
	authEndpoint = &url.URL{
		Scheme: "https",
		Host:   "auth.guidelight.dev",
		Path:   "/v1/authenticate",
	}
)

const (
	leiLookupPath           = "/lei-lookup"
	resolveCounterpartyPath = "/resolve-counterparty"
)

type Client struct {
	*http.Client
	creds    *Creds
	auth     *AuthReply
	lastAuth time.Time
}

func New(clientID, clientSecret string) *Client {
	return &Client{
		Client: &http.Client{
			Timeout: 90 * time.Second,
		},
		creds: &Creds{ClientID: clientID, ClientSecret: clientSecret},
	}
}

type Input struct {
	Context any `json:"context"`
}

type Output struct {
	Usage    map[string]any `json:"usage"`
	Output   any            `json:"output"`
	MimeType string         `json:"mime_type"`
	Started  time.Time      `json:"started"`
	Finished time.Time      `json:"finished"`
}

type LEILookupRequest struct {
	Name    string `json:"name"`
	Website string `json:"website"`
	Country string `json:"country"`
}

func (c *Client) LEILookup(ctx context.Context, in *LEILookupRequest) (out *Output, err error) {
	var req *http.Request
	if req, err = c.NewRequest(ctx, http.MethodPost, leiLookupPath, &Input{Context: in}); err != nil {
		return nil, err
	}

	out = &Output{}
	if _, err = c.Do(req, &out, true); err != nil {
		return nil, err
	}

	// Convert the output to the correct type.
	data := make(map[string]any)
	if err = json.Unmarshal([]byte(out.Output.(string)), &data); err != nil {
		return nil, fmt.Errorf("could not unmarshal output: %s", err)
	}
	out.Output = data

	return out, nil
}

func (c *Client) ResolveCounterparty(ctx context.Context, info map[string]any) (out *Output, err error) {
	var req *http.Request
	if req, err = c.NewRequest(ctx, http.MethodPost, resolveCounterpartyPath, &Input{Context: info}); err != nil {
		return nil, err
	}

	out = &Output{}
	if _, err = c.Do(req, &out, true); err != nil {
		return nil, err
	}

	return out, nil
}

func (c *Client) NewRequest(ctx context.Context, method, path string, data any) (req *http.Request, err error) {
	// Ensure we're authenticated.
	if err = c.authenticate(ctx); err != nil {
		return nil, err
	}

	var body io.ReadWriter
	if data != nil {
		body = &bytes.Buffer{}
		if err = json.NewEncoder(body).Encode(data); err != nil {
			return nil, fmt.Errorf("could not serialize request data: %s", err)
		}
	} else {
		body = nil
	}

	uri := endpoint.JoinPath(path)
	if req, err = http.NewRequestWithContext(ctx, method, uri.String(), body); err != nil {
		return nil, err
	}

	// Set the headers on the request
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", "en-US,en")
	req.Header.Set("Accept-Charset", "utf-8")
	req.Header.Set("Content-Type", "application/json")

	// Set the authentication headers.
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.auth.AccessToken))

	return req, err
}

var (
	userAgent string = fmt.Sprintf("Daybreak/%s", pkg.Version(false))
)

func (c *Client) Do(req *http.Request, out any, checkStatus bool) (rep *http.Response, err error) {
	if rep, err = c.Client.Do(req); err != nil {
		return nil, err
	}
	defer rep.Body.Close()

	if checkStatus {
		if err = c.checkStatus(rep); err != nil {
			return rep, err
		}
	}

	if out != nil && rep.StatusCode >= 200 && rep.StatusCode < 300 {
		if err = json.NewDecoder(rep.Body).Decode(out); err != nil {
			return rep, fmt.Errorf("could not deserialize response: %s", err)
		}
	}

	return rep, nil
}

//============================================================================
// Authentication
//============================================================================

type Creds struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

type AuthReply struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	LastLogin    time.Time `json:"last_login,omitempty"`
}

func (c *Client) authenticate(ctx context.Context) (err error) {
	if c.auth != nil && c.auth.AccessToken != "" && !c.lastAuth.IsZero() && time.Since(c.lastAuth) < 45*time.Minute {
		// Authentication not required.
		return nil
	}

	if c.creds == nil || c.creds.ClientID == "" || c.creds.ClientSecret == "" {
		return errors.ErrMissingCredentials
	}

	var body io.ReadWriter
	body = &bytes.Buffer{}
	if err = json.NewEncoder(body).Encode(c.creds); err != nil {
		return err
	}

	var req *http.Request
	if req, err = http.NewRequestWithContext(ctx, http.MethodPost, authEndpoint.String(), body); err != nil {
		return err
	}

	// Set the headers on the request
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", "en-US,en")
	req.Header.Set("Accept-Charset", "utf-8")
	req.Header.Set("Content-Type", "application/json")

	var rep *http.Response
	if rep, err = c.Client.Do(req); err != nil {
		return err
	}
	defer rep.Body.Close()

	if err = c.checkStatus(rep); err != nil {
		return err
	}

	c.auth = &AuthReply{}
	if err = json.NewDecoder(rep.Body).Decode(c.auth); err != nil {
		return err
	}

	c.lastAuth = time.Now()
	return nil
}

func (c *Client) checkStatus(rep *http.Response) error {
	if rep.StatusCode == http.StatusNotModified {
		return errors.ErrNotModified
	}

	if rep.StatusCode < 200 || rep.StatusCode >= 300 {
		serr := &errors.HTTP{Status: rep.StatusCode}
		reply := &api.Reply{}

		if mediatype, _, err := mime.ParseMediaType(rep.Header.Get("Content-Type")); err == nil {
			switch mediatype {
			case "application/json":
				json.NewDecoder(rep.Body).Decode(serr.Reply)
			case "text/plain":
				data, _ := io.ReadAll(rep.Body)
				reply.Error = string(data)
			}
		}

		if reply.Error == "" {
			reply.Error = http.StatusText(rep.StatusCode)
		}

		serr.Reply = reply
		serr.Err = errors.New(reply.Error)
		return serr
	}
	return nil
}
