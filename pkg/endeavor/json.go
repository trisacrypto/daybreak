package endeavor

import (
	"bytes"
	"encoding/json"
	"reflect"

	"github.com/trisacrypto/daybreak/pkg/errors"
)

// unmarshalAgentJSON parses the output of an agent into v. Because agents produce
// free-form text, the JSON data may be surrounded by plain text or wrapped in code
// fences. This function scans the output for JSON objects and arrays (anything that
// starts with `{` or `[`) and unmarshals the first candidate that successfully decodes
// into v, ignoring all other data. If the output has already been decoded (e.g. it is
// a map or slice rather than a string) it is re-encoded and unmarshaled directly.
//
// If no candidate can be parsed into v, the error is joined with ErrUnexpectedAgentData.
func unmarshalAgentJSON(output any, v any) (err error) {
	var data []byte
	switch o := output.(type) {
	case string:
		data = []byte(o)
	case []byte:
		data = o
	default:
		if data, err = json.Marshal(o); err != nil {
			return errors.Join(errors.ErrUnexpectedAgentData, err)
		}
	}

	// The first error encountered is the most informative since it is the most likely
	// candidate for the agent's intended JSON output.
	var firstErr error
	for i := 0; i < len(data); i++ {
		if data[i] != '{' && data[i] != '[' {
			continue
		}

		var perr error
		if perr = decodeCandidate(data[i:], v); perr == nil {
			return nil
		}

		if firstErr == nil {
			firstErr = perr
		}
	}

	// No JSON object or array was found in the output, so attempt to parse the full
	// output to return a descriptive syntax error.
	if firstErr == nil {
		if firstErr = json.Unmarshal(data, v); firstErr == nil {
			return nil
		}
	}

	return errors.Join(errors.ErrUnexpectedAgentData, firstErr)
}

// decodeCandidate decodes the first JSON value from data, ignoring any trailing data,
// then unmarshals it into a fresh value of v's type so that a failed candidate cannot
// leave v partially populated. On success the fresh value is copied into v.
func decodeCandidate(data []byte, v any) (err error) {
	var raw json.RawMessage
	if err = json.NewDecoder(bytes.NewReader(data)).Decode(&raw); err != nil {
		return err
	}

	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return json.Unmarshal(raw, v)
	}

	tmp := reflect.New(rv.Elem().Type())
	if err = json.Unmarshal(raw, tmp.Interface()); err != nil {
		return err
	}

	rv.Elem().Set(tmp.Elem())
	return nil
}
