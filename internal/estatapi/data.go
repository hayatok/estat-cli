package estatapi

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

var jsonNumberPattern = regexp.MustCompile(`^-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?$`)

type DataOptions struct {
	TableID       string
	StartPosition int
	Limit         int
	CountOnly     bool
	IncludeMeta   bool
	Filters       map[string]string
	From          map[string]string
	To            map[string]string
	Levels        map[string]string
}

type wireDataEnvelope struct {
	Root struct {
		Result wireResult `json:"RESULT"`
		Data   struct {
			Page    wirePage      `json:"RESULT_INF"`
			Table   wireTable     `json:"TABLE_INF"`
			Classes wireClassInfo `json:"CLASS_INF"`
			Values  wireDataInfo  `json:"DATA_INF"`
		} `json:"STATISTICAL_DATA"`
	} `json:"GET_STATS_DATA"`
}

func (c *Client) GetData(ctx context.Context, options DataOptions) (Response[DataSet], error) {
	parameters := url.Values{"statsDataId": []string{options.TableID}}
	setInt(parameters, "startPosition", options.StartPosition)
	setInt(parameters, "limit", options.Limit)
	if options.CountOnly {
		parameters.Set("cntGetFlg", "Y")
	}
	if !options.IncludeMeta {
		parameters.Set("metaGetFlg", "N")
	}
	parameters.Set("explanationGetFlg", "N")
	parameters.Set("annotationGetFlg", "Y")
	parameters.Set("replaceSpChar", "0")
	applyDimensions(parameters, "cd", options.Filters)
	applyDimensions(parameters, "cd", options.From, "From")
	applyDimensions(parameters, "cd", options.To, "To")
	applyDimensions(parameters, "lv", options.Levels)

	raw, status, err := c.get(ctx, "getStatsData", parameters)
	if err != nil {
		return Response[DataSet]{}, err
	}
	var envelope wireDataEnvelope
	if err := decodeJSON(raw, &envelope); err != nil {
		return Response[DataSet]{}, err
	}
	if err := validateResult(envelope.Root.Result, status, c.appID); err != nil {
		return Response[DataSet]{Raw: raw}, err
	}

	table, err := normalizeTable(envelope.Root.Data.Table)
	if err != nil {
		return Response[DataSet]{Raw: raw}, err
	}
	page, err := normalizedPage(envelope.Root.Data.Page.Total, envelope.Root.Data.Page)
	if err != nil {
		return Response[DataSet]{Raw: raw}, err
	}
	dimensions := normalizeClasses(envelope.Root.Data.Classes)
	data := DataSet{
		SchemaVersion: SchemaVersion,
		Kind:          "data",
		Table:         table,
		Dimensions:    dimensions,
		Page:          page,
		Records:       normalizeRecords(options.TableID, envelope.Root.Data.Values, dimensions),
	}
	if data.Table.ID == "" {
		data.Table.ID = options.TableID
	}
	return Response[DataSet]{Data: data, Raw: raw}, nil
}

func applyDimensions(parameters url.Values, prefix string, dimensions map[string]string, suffixes ...string) {
	suffix := ""
	if len(suffixes) > 0 {
		suffix = suffixes[0]
	}
	keys := make([]string, 0, len(dimensions))
	for key := range dimensions {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, dimension := range keys {
		name := prefix + apiDimensionName(dimension) + suffix
		parameters.Set(name, dimensions[dimension])
	}
}

func apiDimensionName(dimension string) string {
	switch dimension {
	case "tab":
		return "Tab"
	case "time":
		return "Time"
	case "area":
		return "Area"
	default:
		if dimension == "" {
			return ""
		}
		return strings.ToUpper(dimension[:1]) + dimension[1:]
	}
}

func normalizeRecords(tableID string, data wireDataInfo, dimensions []ClassGroup) []DataRecord {
	names := make(map[string]map[string]string, len(dimensions))
	for _, group := range dimensions {
		items := make(map[string]string, len(group.Values))
		for _, value := range group.Values {
			items[value.Code] = value.Name
		}
		names[group.ID] = items
	}
	notes := make(map[string]string, len(data.Notes))
	for _, note := range data.Notes {
		notes[note.Char.String()] = note.Value.String()
	}

	records := make([]DataRecord, 0, len(data.Values))
	for _, cell := range data.Values {
		record := DataRecord{
			TableID:    tableID,
			Dimensions: map[string]DimensionValue{},
			Unit:       cell["@unit"].String(),
			Annotation: cell["@annotation"].String(),
		}
		if record.Annotation == "" {
			// Some historical documentation uses this misspelling.
			record.Annotation = cell["@anotation"].String()
		}
		for key, value := range cell {
			if key == "$" || key == "@unit" || key == "@annotation" || key == "@anotation" {
				continue
			}
			if !strings.HasPrefix(key, "@") {
				continue
			}
			dimension := strings.TrimPrefix(key, "@")
			code := value.String()
			record.Dimensions[dimension] = DimensionValue{
				Code: code,
				Name: names[dimension][code],
			}
		}
		raw := cell["$"].String()
		record.Value = normalizeValue(raw, notes[raw])
		records = append(records, record)
	}
	return records
}

func normalizeValue(raw, note string) StatisticalValue {
	value := StatisticalValue{Raw: raw, Kind: "special", Note: note}
	if jsonNumberPattern.MatchString(raw) {
		number := json.Number(raw)
		value.Number = &number
		value.Kind = "number"
		value.Note = ""
	} else if raw == "" {
		value.Kind = "missing"
	}
	return value
}
