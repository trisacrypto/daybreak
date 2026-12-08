package endeavor

import (
	"context"
	"net/http"
)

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
