package estatapi

import (
	"encoding/json"
	"testing"
)

func TestScalarPreservesRepresentations(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input string
		want  string
	}{
		{`"00100"`, "00100"},
		{`123`, "123"},
		{`1.25`, "1.25"},
		{`true`, "true"},
		{`null`, ""},
	}
	for _, test := range tests {
		var got Scalar
		if err := json.Unmarshal([]byte(test.input), &got); err != nil {
			t.Fatalf("Unmarshal(%s): %v", test.input, err)
		}
		if got.String() != test.want {
			t.Errorf("Unmarshal(%s) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestManyAcceptsOneArrayAndEmpty(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		input string
		want  int
	}{
		{`{"@code":"01","@name":"one"}`, 1},
		{`[{"@code":"01"},{"@code":"02"}]`, 2},
		{`null`, 0},
		{`""`, 0},
	} {
		var got Many[wireClass]
		if err := json.Unmarshal([]byte(test.input), &got); err != nil {
			t.Fatalf("Unmarshal(%s): %v", test.input, err)
		}
		if len(got) != test.want {
			t.Errorf("Unmarshal(%s) returned %d items, want %d", test.input, len(got), test.want)
		}
	}
}

func TestWirePageRejectsNonEmptyString(t *testing.T) {
	t.Parallel()
	var page wirePage
	if err := json.Unmarshal([]byte(`"not-a-page"`), &page); err == nil {
		t.Fatal("expected a type error for a non-empty string")
	}
}

func TestWireDataInfoRejectsNonEmptyString(t *testing.T) {
	t.Parallel()
	var data wireDataInfo
	if err := json.Unmarshal([]byte(`"not-data"`), &data); err == nil {
		t.Fatal("expected a type error for a non-empty string")
	}
}
