package endeavor

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/trisacrypto/daybreak/pkg/errors"
)

func TestUnmarshalAgentJSON(t *testing.T) {
	expected := &LEILookupResult{
		Success: true,
		Name:    "FIGOURS PAY INC.",
		LEI:     "984500B3F2DEFEDDFF68",
		Country: "CA",
		Sources: []string{"search.gleif.org"},
		Reason:  "Found {exactly} one [match].",
	}

	obj := `{"success": true, "name": "FIGOURS PAY INC.", "lei": "984500B3F2DEFEDDFF68", "country": "CA", "sources": ["search.gleif.org"], "reason": "Found {exactly} one [match]."}`

	tests := []struct {
		name   string
		output any
	}{
		{"JSONOnly", obj},
		{"Bytes", []byte(obj)},
		{"LeadingWhitespace", "\n\n  " + obj + "\n"},
		{"TextBefore", "Here is the result of the lookup:\n" + obj},
		{"TextAfter", obj + "\nLet me know if you need anything else!"},
		{"TextBeforeAndAfter", "Result:\n" + obj + "\nDone."},
		{"CodeFence", "```json\n" + obj + "\n```"},
		{"CodeFenceWithText", "I found the following:\n\n```json\n" + obj + "\n```\n\nThe LEI is valid."},
		{"BracketsInTextBefore", "Looked up [GLEIF] and {other sources}:\n" + obj},
		{"ArrayBefore", "Candidates: [1, 2, 3]\n" + obj},
		{"Decoded", map[string]any{
			"success": true, "name": "FIGOURS PAY INC.", "lei": "984500B3F2DEFEDDFF68", "country": "CA",
			"sources": []any{"search.gleif.org"}, "reason": "Found {exactly} one [match].",
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := &LEILookupResult{}
			err := unmarshalAgentJSON(tc.output, actual)
			require.NoError(t, err, "expected agent output to be parsed")
			require.Equal(t, expected, actual, "expected parsed result to match the JSON object")
		})
	}

	t.Run("Array", func(t *testing.T) {
		var actual []string
		err := unmarshalAgentJSON("The sources are:\n```json\n[\"a\", \"b\"]\n```", &actual)
		require.NoError(t, err, "expected a JSON array to be parsed from the output")
		require.Equal(t, []string{"a", "b"}, actual, "expected parsed array to match")
	})

	t.Run("NoPartialPopulation", func(t *testing.T) {
		// The first candidate has a type error on success, the second is valid; the
		// fields from the failed candidate must not leak into the result.
		output := `{"name": "Wrong", "lei": "WRONG", "success": "yes"} then {"success": false, "reason": "none"}`
		actual := &LEILookupResult{}
		err := unmarshalAgentJSON(output, actual)
		require.NoError(t, err, "expected the second candidate to be parsed")
		require.Equal(t, &LEILookupResult{Success: false, Reason: "none"}, actual, "expected no fields from the failed candidate")
	})

	errTests := []struct {
		name   string
		output any
	}{
		{"Empty", ""},
		{"PlainText", "I could not find an LEI for this company."},
		{"Truncated", `Result: {"success": true, "name": "FIGOURS`},
		{"WrongType", `{"success": "maybe"}`},
	}

	for _, tc := range errTests {
		t.Run(tc.name, func(t *testing.T) {
			err := unmarshalAgentJSON(tc.output, &LEILookupResult{})
			require.Error(t, err, "expected unparseable output to return an error")
			require.ErrorIs(t, err, errors.ErrUnexpectedAgentData, "expected error to be joined with ErrUnexpectedAgentData")
		})
	}
}
