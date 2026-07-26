package estatapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// Scalar accepts the string, number, boolean and null representations found in
// e-Stat's XML-derived JSON without losing leading zeroes from JSON strings.
type Scalar string

func (s *Scalar) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		*s = ""
		return nil
	}

	var text string
	if len(data) > 0 && data[0] == '"' {
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
		*s = Scalar(text)
		return nil
	}

	var value any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return fmt.Errorf("decode scalar: %w", err)
	}
	switch v := value.(type) {
	case json.Number:
		*s = Scalar(v.String())
	case bool:
		*s = Scalar(strconv.FormatBool(v))
	default:
		return fmt.Errorf("unsupported scalar value %s", data)
	}
	return nil
}

func (s Scalar) String() string {
	return string(s)
}

type Many[T any] []T

func (m *Many[T]) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) || bytes.Equal(data, []byte(`""`)) {
		*m = nil
		return nil
	}
	if data[0] == '[' {
		return json.Unmarshal(data, (*[]T)(m))
	}
	var item T
	if err := json.Unmarshal(data, &item); err != nil {
		return err
	}
	*m = []T{item}
	return nil
}

type Node struct {
	Code  Scalar `json:"@code,omitempty"`
	Value Scalar `json:"$,omitempty"`
}

func (n *Node) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil
	}
	if data[0] != '{' {
		return json.Unmarshal(data, &n.Value)
	}
	type nodeAlias Node
	return json.Unmarshal(data, (*nodeAlias)(n))
}
