package endeavor

import (
	"context"
	"encoding/json"
	"net/http"
)

// ResolveCounterpartyRequest contains the Daybreak record for a company that the
// Endeavor agent uses to resolve and verify counterparty information.
type ResolveCounterpartyRequest struct {
	LEI              string                 `json:"lei"`
	Name             string                 `json:"name"`
	Country          string                 `json:"country"`
	Website          string                 `json:"website"`
	Contacts         []*CounterpartyContact `json:"contacts"`
	IVMSRecord       json.RawMessage        `json:"ivms_record"`
	VASPCategories   []string               `json:"vasp_categories"`
	BusinessCategory string                 `json:"business_category"`
}

// CounterpartyContact is a compliance contact associated with the counterparty.
type CounterpartyContact struct {
	Name  string `json:"name"`
	Role  string `json:"role"`
	Email string `json:"email"`
}

// ResolveCounterparty sends the counterparty record to the Endeavor agent for
// resolution. The output of the agent is a Markdown report of the resolution.
func (c *Client) ResolveCounterparty(ctx context.Context, info *ResolveCounterpartyRequest) (out *Output, err error) {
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
