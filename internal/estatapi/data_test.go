package estatapi

import (
	"encoding/json"
	"testing"
)

func TestNormalizeRecordsPreservesSpecialValuesAndLeadingZeroes(t *testing.T) {
	t.Parallel()
	var data wireDataInfo
	fixture := `{
		"NOTE": {"@char": "-", "$": "該当数値なし"},
		"VALUE": [
			{"@tab":"01","@area":"13000","@time":"2025000000","@unit":"人","$":"123"},
			{"@tab":"01","@area":"13000","@time":"2024000000","@unit":"人","$":"-"}
		]
	}`
	if err := json.Unmarshal([]byte(fixture), &data); err != nil {
		t.Fatal(err)
	}
	dimensions := []ClassGroup{
		{ID: "tab", Values: []ClassValue{{Code: "01", Name: "人口"}}},
		{ID: "area", Values: []ClassValue{{Code: "13000", Name: "東京都"}}},
		{ID: "time", Values: []ClassValue{{Code: "2025000000", Name: "2025年"}}},
	}
	records := normalizeRecords("0000000000", data, dimensions)
	if len(records) != 2 {
		t.Fatalf("got %d records, want 2", len(records))
	}
	if records[0].Dimensions["area"].Code != "13000" {
		t.Errorf("area code was not preserved: %#v", records[0].Dimensions["area"])
	}
	if records[0].Value.Raw != "123" || records[0].Value.Number == nil || records[0].Value.Number.String() != "123" {
		t.Errorf("numeric value was not preserved: %#v", records[0].Value)
	}
	if records[1].Value.Number != nil || records[1].Value.Kind != "special" || records[1].Value.Note != "該当数値なし" {
		t.Errorf("special value was not preserved: %#v", records[1].Value)
	}
}

func TestNormalizeValueRejectsNonJSONNumbers(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"NaN", "+1", "01", "...", "X"} {
		got := normalizeValue(raw, "")
		if got.Number != nil {
			t.Errorf("%q unexpectedly classified as a number", raw)
		}
	}
}

func TestNormalizeValueAcceptsJSONNumberBoundaries(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{
		"-0",
		"0",
		"1e-999999",
		"1E+999999",
		"1234567890123456789012345678901234567890",
	} {
		got := normalizeValue(raw, "must be discarded for numbers")
		if got.Number == nil || got.Number.String() != raw || got.Kind != "number" || got.Note != "" {
			t.Errorf("%q was not preserved as a JSON number: %#v", raw, got)
		}
	}
}

func TestWireDataInfoAcceptsEmptyStringForCountResponse(t *testing.T) {
	t.Parallel()
	var data wireDataInfo
	if err := json.Unmarshal([]byte(`""`), &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Values) != 0 {
		t.Fatalf("empty DATA_INF returned values: %#v", data.Values)
	}
}
