package endeavor

import (
	"context"
	"net/http"
	"time"
)

type LEILookupRequest struct {
	Name    string `json:"name"`
	Website string `json:"website"`
	Country string `json:"country"`
}

type LEILookupResult struct {
	Success  bool           `json:"success"`
	Name     string         `json:"name"`
	LEI      string         `json:"lei"`
	Country  string         `json:"country"`
	Sources  []string       `json:"sources"`
	Reason   string         `json:"reason"`
	Usage    map[string]any `json:"-"`
	Started  time.Time      `json:"-"`
	Finished time.Time      `json:"-"`
}

func (c *Client) LEILookup(ctx context.Context, in *LEILookupRequest) (_ *LEILookupResult, err error) {
	var req *http.Request
	if req, err = c.NewRequest(ctx, http.MethodPost, leiLookupPath, &Input{Context: in}); err != nil {
		return nil, err
	}

	out := &Output{}
	if _, err = c.Do(req, &out, true); err != nil {
		return nil, err
	}

	// Convert the output to the correct type.
	result := &LEILookupResult{}
	if err = unmarshalAgentJSON(out.Output, result); err != nil {
		return nil, err
	}

	result.Usage = out.Usage
	result.Started = out.Started
	result.Finished = out.Finished

	return result, nil
}
