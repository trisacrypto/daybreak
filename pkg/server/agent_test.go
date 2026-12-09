package server

import (
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/trisacrypto/daybreak/pkg/db"
	"github.com/trisacrypto/daybreak/pkg/db/fields"
	"github.com/trisacrypto/daybreak/pkg/endeavor"
	"github.com/trisacrypto/trisa/pkg/ivms101"
)

func TestUpdateIVMS101(t *testing.T) {
	result := &endeavor.LEILookupResult{
		Success: true,
		Name:    "FIGOURS PAY INC.",
		LEI:     "984500B3F2DEFEDDFF68",
		Country: "CA",
	}

	// The record created when no existing record can be used.
	created := `{"name":{"nameIdentifier":[{"legalPersonName":"FIGOURS PAY INC.","legalPersonNameIdentifierType":"LEGL"}]},"nationalIdentification":{"nationalIdentifier":"984500B3F2DEFEDDFF68","nationalIdentifierType":"LEIX"},"countryOfRegistration":"CA"}`

	tests := []struct {
		name   string
		record string
		check  func(t *testing.T, person *ivms101.LegalPerson)
	}{
		{
			name:   "Empty",
			record: "",
		},
		{
			name:   "Whitespace",
			record: "  \n ",
		},
		{
			name:   "Null",
			record: "null",
		},
		{
			name:   "Unparseable",
			record: `{"name": "this is not a legal person name"`,
		},
		{
			name:   "WrongType",
			record: `[1, 2, 3]`,
		},
		{
			name: "Existing",
			record: `{
				"name": {"nameIdentifier": [
					{"legalPersonName": "Figours", "legalPersonNameIdentifierType": "LEGAL_PERSON_NAME_TYPE_CODE_TRAD"},
					{"legalPersonName": "Figours Ltd", "legalPersonNameIdentifierType": "LEGAL_PERSON_NAME_TYPE_CODE_LEGL"}
				]},
				"geographicAddress": [{"addressType": "ADDRESS_TYPE_CODE_BIZZ", "townName": "Lagos", "country": "NG"}],
				"customerNumber": "123",
				"nationalIdentification": {"nationalIdentifier": "RC123", "nationalIdentifierType": "NATIONAL_IDENTIFIER_TYPE_CODE_RAID", "countryOfIssue": "NG", "registrationAuthority": "RA000594"},
				"countryOfRegistration": "NG"
			}`,
			check: func(t *testing.T, person *ivms101.LegalPerson) {
				require.Len(t, person.Name.NameIdentifiers, 2, "expected no name identifiers to be added or removed")
				require.Equal(t, "Figours", person.Name.NameIdentifiers[0].LegalPersonName, "expected the trading name to be unchanged")
				require.Equal(t, "FIGOURS PAY INC.", person.Name.NameIdentifiers[1].LegalPersonName, "expected the legal name to be replaced")
				require.Len(t, person.GeographicAddresses, 1, "expected the geographic address to be preserved")
				require.Equal(t, "Lagos", person.GeographicAddresses[0].TownName, "expected the geographic address to be unchanged")
				require.Equal(t, "123", person.CustomerNumber, "expected the customer number to be preserved")
			},
		},
		{
			name:   "ExistingNoLegalName",
			record: `{"name": {"nameIdentifier": [{"legalPersonName": "Figours", "legalPersonNameIdentifierType": "LEGAL_PERSON_NAME_TYPE_CODE_TRAD"}]}, "countryOfRegistration": "NG"}`,
			check: func(t *testing.T, person *ivms101.LegalPerson) {
				require.Len(t, person.Name.NameIdentifiers, 2, "expected a legal name identifier to be added")
				require.Equal(t, "FIGOURS PAY INC.", person.Name.NameIdentifiers[0].LegalPersonName, "expected the legal name to be prepended")
				require.Equal(t, ivms101.LegalPersonLegal, person.Name.NameIdentifiers[0].LegalPersonNameIdentifierType, "expected the prepended name to be a legal name")
				require.Equal(t, "Figours", person.Name.NameIdentifiers[1].LegalPersonName, "expected the trading name to be unchanged")
			},
		},
		{
			name:   "ExistingNoName",
			record: `{"customerNumber": "123"}`,
			check: func(t *testing.T, person *ivms101.LegalPerson) {
				require.Len(t, person.Name.NameIdentifiers, 1, "expected a legal name identifier to be created")
				require.Equal(t, "FIGOURS PAY INC.", person.Name.NameIdentifiers[0].LegalPersonName, "expected the legal name to be set")
				require.Equal(t, "123", person.CustomerNumber, "expected the customer number to be preserved")
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := updateIVMS101([]byte(tc.record), result)
			require.NoError(t, err, "expected the IVMS101 record to be updated without error")

			if tc.check == nil {
				require.JSONEq(t, created, string(data), "expected a new legal person to be created from the lookup")
				return
			}

			person := &ivms101.LegalPerson{}
			require.NoError(t, json.Unmarshal(data, person), "expected the updated record to be valid IVMS101 JSON")

			require.Equal(t, "CA", person.CountryOfRegistration, "expected the country of registration to be replaced")
			require.NotNil(t, person.NationalIdentification, "expected a national identification to be set")
			require.Equal(t, "984500B3F2DEFEDDFF68", person.NationalIdentification.NationalIdentifier, "expected the LEI to be the national identifier")
			require.Equal(t, ivms101.NationalIdentifierLEIX, person.NationalIdentification.NationalIdentifierType, "expected the national identifier type to be LEIX")
			require.Empty(t, person.NationalIdentification.CountryOfIssue, "expected no country of issue for an LEIX identifier")
			require.Empty(t, person.NationalIdentification.RegistrationAuthority, "expected no registration authority for an LEIX identifier")
			tc.check(t, person)
		})
	}
}

func TestNewResolveCounterpartyRequest(t *testing.T) {
	ivms := `{"name":{"nameIdentifier":[{"legalPersonName":"Advanced Payment Solutions","legalPersonNameIdentifierType":"LEGL"}]},"countryOfRegistration":"KZ"}`

	tests := []struct {
		name     string
		company  *db.Company
		contacts []*db.Contact
		expected string
	}{
		{
			name: "Full",
			company: &db.Company{
				LEI:              sql.NullString{String: "984500B3F2DEFEDDFF68", Valid: true},
				Name:             "Advanced Payment Solutions",
				Country:          "KZ",
				Website:          "https://aps.money",
				BusinessCategory: sql.NullString{String: "BUSINESS_ENTITY", Valid: true},
				VASPCategories:   []string{"Other"},
				IVMS101:          fields.NullJSONB{Valid: true, JSONB: fields.JSONB(ivms)},
			},
			contacts: []*db.Contact{
				{Name: "Athina Apostolou", Email: "athina.apostolou@aps.money", Role: sql.NullString{String: "Chief Legal Officer", Valid: true}},
				{Name: "Nuradil Aitmukhambet", Email: "nuradil.aitmukhambet@aps.money"},
			},
			expected: `{"lei":"984500B3F2DEFEDDFF68","name":"Advanced Payment Solutions","country":"KZ","website":"https://aps.money","contacts":[{"name":"Athina Apostolou","role":"Chief Legal Officer","email":"athina.apostolou@aps.money"},{"name":"Nuradil Aitmukhambet","role":"","email":"nuradil.aitmukhambet@aps.money"}],"ivms_record":` + ivms + `,"vasp_categories":["Other"],"business_category":"BUSINESS_ENTITY"}`,
		},
		{
			name: "Minimal",
			company: &db.Company{
				Name:    "Rotational Labs",
				Country: "US",
				Website: "https://rotational.io",
			},
			expected: `{"lei":"","name":"Rotational Labs","country":"US","website":"https://rotational.io","contacts":[],"ivms_record":null,"vasp_categories":[],"business_category":""}`,
		},
		{
			name: "EmptyIVMS101",
			company: &db.Company{
				Name:    "Rotational Labs",
				Country: "US",
				Website: "https://rotational.io",
				IVMS101: fields.NullJSONB{Valid: true, JSONB: fields.JSONB("  ")},
			},
			expected: `{"lei":"","name":"Rotational Labs","country":"US","website":"https://rotational.io","contacts":[],"ivms_record":null,"vasp_categories":[],"business_category":""}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := newResolveCounterpartyRequest(tc.company, tc.contacts)
			actual, err := json.Marshal(req)
			require.NoError(t, err, "expected the resolve counterparty request to marshal to JSON")
			require.JSONEq(t, tc.expected, string(actual), "expected the request JSON to match the Endeavor resolve counterparty format")
		})
	}
}
