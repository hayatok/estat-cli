package estatapi

import (
	"context"
	"net/url"
	"strconv"
)

type TableSearchOptions struct {
	Word          string
	SurveyYears   string
	OpenYears     string
	StatsField    string
	StatsCode     string
	SearchKind    int
	CollectArea   int
	UpdatedDate   string
	StartPosition int
	Limit         int
	Explanations  bool
}

type wireTablesEnvelope struct {
	Root struct {
		Result wireResult `json:"RESULT"`
		Data   struct {
			Number Scalar          `json:"NUMBER"`
			Page   wirePage        `json:"RESULT_INF"`
			Tables Many[wireTable] `json:"TABLE_INF"`
		} `json:"DATALIST_INF"`
	} `json:"GET_STATS_LIST"`
}

func (c *Client) SearchTables(ctx context.Context, options TableSearchOptions) (Response[TablePage], error) {
	parameters := url.Values{}
	set(parameters, "searchWord", options.Word)
	set(parameters, "surveyYears", options.SurveyYears)
	set(parameters, "openYears", options.OpenYears)
	set(parameters, "statsField", options.StatsField)
	set(parameters, "statsCode", options.StatsCode)
	set(parameters, "updatedDate", options.UpdatedDate)
	setInt(parameters, "searchKind", options.SearchKind)
	setInt(parameters, "collectArea", options.CollectArea)
	setInt(parameters, "startPosition", options.StartPosition)
	setInt(parameters, "limit", options.Limit)
	if !options.Explanations {
		parameters.Set("explanationGetFlg", "N")
	}

	raw, status, err := c.get(ctx, "getStatsList", parameters)
	if err != nil {
		return Response[TablePage]{}, err
	}
	var envelope wireTablesEnvelope
	if err := decodeJSON(raw, &envelope); err != nil {
		return Response[TablePage]{}, err
	}
	if err := validateResult(envelope.Root.Result, status, c.appID); err != nil {
		return Response[TablePage]{Raw: raw}, err
	}
	tables := make([]Table, 0, len(envelope.Root.Data.Tables))
	for _, wireTable := range envelope.Root.Data.Tables {
		table, err := normalizeTable(wireTable)
		if err != nil {
			return Response[TablePage]{Raw: raw}, err
		}
		tables = append(tables, table)
	}
	pageInfo, err := normalizedPage(envelope.Root.Data.Number, envelope.Root.Data.Page)
	if err != nil {
		return Response[TablePage]{Raw: raw}, err
	}
	page := TablePage{
		SchemaVersion: SchemaVersion,
		Kind:          "table_list",
		Page:          pageInfo,
		Tables:        tables,
	}
	return Response[TablePage]{Data: page, Raw: raw}, nil
}

func set(values url.Values, key, value string) {
	if value != "" {
		values.Set(key, value)
	}
}

func setInt(values url.Values, key string, value int) {
	if value > 0 {
		values.Set(key, strconv.Itoa(value))
	}
}
