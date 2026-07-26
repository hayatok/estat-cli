package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/hayatok/estat-cli/internal/estatapi"
)

func TestCSVPreservesRawSpecialValue(t *testing.T) {
	t.Parallel()
	data := estatapi.DataSet{
		Records: []estatapi.DataRecord{{
			TableID: "0001",
			Dimensions: map[string]estatapi.DimensionValue{
				"area": {Code: "13000", Name: "東京都"},
			},
			Value: estatapi.StatisticalValue{Raw: "-", Kind: "special", Note: "該当なし"},
		}},
	}
	var buffer bytes.Buffer
	if err := Write(&buffer, FormatCSV, data, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buffer.String(), "value_raw,value_number,value_kind") {
		t.Fatalf("missing value columns:\n%s", buffer.String())
	}
	if !strings.Contains(buffer.String(), ",-,,special,該当なし,") {
		t.Fatalf("special value was not preserved:\n%s", buffer.String())
	}
}
