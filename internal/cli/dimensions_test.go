package cli

import "testing"

func TestParseDimensions(t *testing.T) {
	t.Parallel()
	got, err := parseDimensions([]string{"area=13000", "cat01=001", "cat01=002"})
	if err != nil {
		t.Fatal(err)
	}
	if got["area"] != "13000" || got["cat01"] != "001,002" {
		t.Fatalf("unexpected dimensions: %#v", got)
	}
}

func TestParseDimensionsRejectsUnknownDimension(t *testing.T) {
	t.Parallel()
	if _, err := parseDimensions([]string{"prefecture=13"}); err == nil {
		t.Fatal("expected an error")
	}
}
