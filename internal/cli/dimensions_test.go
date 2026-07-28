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

func TestParseDimensionsAcceptsCategoryBoundaries(t *testing.T) {
	t.Parallel()
	got, err := parseDimensions([]string{"cat01=first", "cat15=last"})
	if err != nil {
		t.Fatal(err)
	}
	if got["cat01"] != "first" || got["cat15"] != "last" {
		t.Fatalf("unexpected category boundaries: %#v", got)
	}
}

func TestParseDimensionsRejectsMalformedBoundaryValues(t *testing.T) {
	t.Parallel()
	for _, value := range []string{
		"cat00=value",
		"cat16=value",
		"CAT01=value",
		"area",
		"area=",
		"=13000",
	} {
		if _, err := parseDimensions([]string{value}); err == nil {
			t.Errorf("%q unexpectedly accepted", value)
		}
	}
}
