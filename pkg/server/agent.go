package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/trisacrypto/daybreak/pkg/api/v1"
	"github.com/trisacrypto/daybreak/pkg/db"
	"github.com/trisacrypto/daybreak/pkg/endeavor"
	"github.com/trisacrypto/daybreak/pkg/errors"
	"github.com/trisacrypto/daybreak/pkg/web/scene"
	"github.com/trisacrypto/trisa/pkg/ivms101"
)

// Uses the Daybreak Endeavor agent to perform an LEI lookup for the company, rendering
// a partial that shows the information fetched from the agent.
//
// HTMX Only Endpoint
func (s *Server) CompanyLEILookup(ctx context.Context, c *gin.Context) *errors.HTTP {
	var (
		err       error
		companyID uuid.UUID
		company   *db.Company
		result    *endeavor.LEILookupResult
	)

	if s.agent == nil {
		return api.Error(http.StatusServiceUnavailable, errors.ErrEndeavorDisabled, "endeavor agent is not enabled")
	}

	if companyID, err = uuid.Parse(c.Param("id")); err != nil {
		return api.Error(http.StatusNotFound, err, "invalid company ID")
	}

	if company, err = s.db.RetrieveCompany(ctx, companyID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return api.Error(http.StatusNotFound, err, "company not found")
		}
		return api.Error(http.StatusInternalServerError, err, "failed to retrieve company")
	}

	in := &endeavor.LEILookupRequest{
		Name:    company.Name,
		Website: company.Website,
		Country: company.Country,
	}

	if result, err = s.agent.LEILookup(ctx, in); err != nil {
		return api.Error(http.StatusBadGateway, err, "could not perform LEI lookup with agent")
	}

	// If the lookup was successful, update the IVMS101 record with the lookup data so
	// that the user can review it and choose to update the record completely.
	if result.Success {
		if company.IVMS101.JSONB, err = updateIVMS101(company.IVMS101.JSONB, result); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not update IVMS101 record from LEI lookup")
		}
		company.IVMS101.Valid = true
	}

	out := scene.New(c).WithAPIData(api.NewCompany(company)).WithAgentData(result)

	c.HTML(http.StatusOK, "partials/companies/leiLookup.html", out)
	return nil
}

// Uses the Daybreak Endeavor agent to resolve the company and its contacts, rendering
// a partial that shows the Markdown resolution report returned by the agent.
//
// HTMX Only Endpoint
func (s *Server) CompanyResolve(ctx context.Context, c *gin.Context) *errors.HTTP {
	var (
		err       error
		ok        bool
		companyID uuid.UUID
		company   *db.Company
		contacts  []*db.Contact
		result    *endeavor.Output
		report    string
	)

	if s.agent == nil {
		return api.Error(http.StatusServiceUnavailable, errors.ErrEndeavorDisabled, "endeavor agent is not enabled")
	}

	if companyID, err = uuid.Parse(c.Param("id")); err != nil {
		return api.Error(http.StatusNotFound, err, "invalid company ID")
	}

	if company, err = s.db.RetrieveCompany(ctx, companyID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return api.Error(http.StatusNotFound, err, "company not found")
		}
		return api.Error(http.StatusInternalServerError, err, "failed to retrieve company")
	}

	if contacts, err = s.db.ListCompanyContacts(ctx, companyID); err != nil {
		return api.Error(http.StatusInternalServerError, err, "failed to retrieve company contacts")
	}

	if result, err = s.agent.ResolveCounterparty(ctx, newResolveCounterpartyRequest(company, contacts)); err != nil {
		return api.Error(http.StatusBadGateway, err, "could not resolve company with agent")
	}

	if report, ok = result.Output.(string); !ok {
		return api.Error(http.StatusBadGateway, errors.ErrUnexpectedAgentData, "unexpected resolve output from agent")
	}

	out := scene.New(c).WithAPIData(api.NewCompany(company)).WithAgentData(report)

	c.HTML(http.StatusOK, "partials/companies/resolve.html", out)
	return nil
}

// Creates the resolve counterparty agent request from the company and its contacts.
func newResolveCounterpartyRequest(company *db.Company, contacts []*db.Contact) *endeavor.ResolveCounterpartyRequest {
	req := &endeavor.ResolveCounterpartyRequest{
		LEI:              company.LEI.String,
		Name:             company.Name,
		Country:          company.Country,
		Website:          company.Website,
		Contacts:         make([]*endeavor.CounterpartyContact, 0, len(contacts)),
		VASPCategories:   []string(company.VASPCategories),
		BusinessCategory: company.BusinessCategory.String,
	}

	if req.VASPCategories == nil {
		req.VASPCategories = []string{}
	}

	if company.IVMS101.Valid && len(bytes.TrimSpace(company.IVMS101.JSONB)) > 0 {
		req.IVMSRecord = json.RawMessage(company.IVMS101.JSONB)
	}

	for _, contact := range contacts {
		req.Contacts = append(req.Contacts, &endeavor.CounterpartyContact{
			Name:  contact.Name,
			Role:  contact.Role.String,
			Email: contact.Email,
		})
	}

	return req
}

// Updates the IVMS101 legal person record with the data from a successful LEI lookup.
// If the record is empty or cannot be parsed, a new legal person is created from the
// lookup data. Otherwise the legal name, country of registration, and national
// identification of the existing record are replaced with the lookup data. No IVMS101
// validation is performed so that the user can review and correct the record.
func updateIVMS101(record []byte, result *endeavor.LEILookupResult) (_ []byte, err error) {
	person := &ivms101.LegalPerson{}
	if record = bytes.TrimSpace(record); len(record) > 0 {
		if err = json.Unmarshal(record, person); err != nil {
			// Replace the unparsable record with a new legal person.
			person = &ivms101.LegalPerson{}
		}
	}

	setLegalName(person, result.Name)
	person.CountryOfRegistration = result.Country
	person.NationalIdentification = &ivms101.NationalIdentification{
		NationalIdentifier:     result.LEI,
		NationalIdentifierType: ivms101.NationalIdentifierLEIX,
	}

	return json.Marshal(person)
}

// Sets the legal name of the legal person, replacing the first existing legal name
// identifier or prepending a new legal name identifier if none exists.
func setLegalName(person *ivms101.LegalPerson, name string) {
	if person.Name == nil {
		person.Name = &ivms101.LegalPersonName{}
	}

	for _, id := range person.Name.NameIdentifiers {
		if id != nil && id.LegalPersonNameIdentifierType == ivms101.LegalPersonLegal {
			id.LegalPersonName = name
			return
		}
	}

	legal := &ivms101.LegalPersonNameId{
		LegalPersonName:               name,
		LegalPersonNameIdentifierType: ivms101.LegalPersonLegal,
	}
	person.Name.NameIdentifiers = append([]*ivms101.LegalPersonNameId{legal}, person.Name.NameIdentifiers...)
}
