package output

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/hayatok/estat-cli/internal/estatapi"
	"github.com/jedib0t/go-pretty/v6/table"
)

type Format string

const (
	FormatTable  Format = "table"
	FormatJSON   Format = "json"
	FormatNDJSON Format = "ndjson"
	FormatCSV    Format = "csv"
	FormatRaw    Format = "raw"
)

func ParseFormat(value string) (Format, error) {
	format := Format(strings.ToLower(value))
	switch format {
	case FormatTable, FormatJSON, FormatNDJSON, FormatCSV, FormatRaw:
		return format, nil
	default:
		return "", fmt.Errorf("unsupported output format %q", value)
	}
}

func Write(writer io.Writer, format Format, value any, raw []byte) error {
	switch format {
	case FormatJSON:
		encoder := json.NewEncoder(writer)
		encoder.SetEscapeHTML(false)
		encoder.SetIndent("", "  ")
		return encoder.Encode(value)
	case FormatRaw:
		if len(raw) == 0 {
			return errors.New("raw API response is unavailable")
		}
		if _, err := writer.Write(raw); err != nil {
			return err
		}
		if raw[len(raw)-1] != '\n' {
			_, err := io.WriteString(writer, "\n")
			return err
		}
		return nil
	case FormatNDJSON:
		return writeNDJSON(writer, value)
	case FormatCSV:
		return writeCSV(writer, value)
	case FormatTable:
		return writeTable(writer, value)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func writeNDJSON(writer io.Writer, value any) error {
	encoder := json.NewEncoder(writer)
	encoder.SetEscapeHTML(false)
	switch data := value.(type) {
	case estatapi.DataSet:
		if err := encoder.Encode(map[string]any{
			"type":           "meta",
			"schema_version": data.SchemaVersion,
			"table":          data.Table,
			"page":           data.Page,
		}); err != nil {
			return err
		}
		for _, record := range data.Records {
			if err := encoder.Encode(map[string]any{
				"type": "record",
				"data": record,
			}); err != nil {
				return err
			}
		}
		return nil
	case estatapi.TablePage:
		for _, item := range data.Tables {
			if err := encoder.Encode(item); err != nil {
				return err
			}
		}
		return nil
	case estatapi.CatalogPage:
		for _, item := range data.Items {
			if err := encoder.Encode(item); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("ndjson output is unsupported for %T", value)
	}
}

func writeCSV(writer io.Writer, value any) error {
	csvWriter := csv.NewWriter(writer)
	defer csvWriter.Flush()
	switch data := value.(type) {
	case estatapi.DataSet:
		dimensions := dimensionIDs(data.Records)
		header := []string{"table_id"}
		for _, dimension := range dimensions {
			header = append(header, dimension+"_code", dimension+"_name")
		}
		header = append(header, "unit", "value_raw", "value_number", "value_kind", "value_note", "annotation")
		if err := csvWriter.Write(header); err != nil {
			return err
		}
		for _, record := range data.Records {
			row := []string{record.TableID}
			for _, dimension := range dimensions {
				item := record.Dimensions[dimension]
				row = append(row, item.Code, item.Name)
			}
			number := ""
			if record.Value.Number != nil {
				number = record.Value.Number.String()
			}
			row = append(row, record.Unit, record.Value.Raw, number, record.Value.Kind, record.Value.Note, record.Annotation)
			if err := csvWriter.Write(row); err != nil {
				return err
			}
		}
	case estatapi.TablePage:
		if err := csvWriter.Write([]string{"id", "statistics_code", "statistics_name", "organization", "title", "cycle", "survey_date", "open_date", "updated_date", "collect_area", "total_records"}); err != nil {
			return err
		}
		for _, item := range data.Tables {
			if err := csvWriter.Write([]string{
				item.ID, item.StatisticsCode, item.StatisticsName, item.Organization, item.Title,
				item.Cycle, item.SurveyDate, item.OpenDate, item.UpdatedDate, item.CollectArea,
				strconv.Itoa(item.TotalRecords),
			}); err != nil {
				return err
			}
		}
	case estatapi.CatalogPage:
		if err := csvWriter.Write([]string{"catalog_id", "statistics_code", "statistics_name", "organization", "name", "resource_id", "resource_name", "format", "url", "modified_date"}); err != nil {
			return err
		}
		for _, item := range data.Items {
			if len(item.Resources) == 0 {
				if err := csvWriter.Write([]string{item.ID, item.StatisticsCode, item.StatisticsName, item.Organization, item.Name, "", "", "", "", item.ModifiedDate}); err != nil {
					return err
				}
			}
			for _, resource := range item.Resources {
				if err := csvWriter.Write([]string{item.ID, item.StatisticsCode, item.StatisticsName, item.Organization, item.Name, resource.ID, resource.Name, resource.Format, resource.URL, resource.ModifiedDate}); err != nil {
					return err
				}
			}
		}
	default:
		return fmt.Errorf("csv output is unsupported for %T", value)
	}
	return csvWriter.Error()
}

func writeTable(writer io.Writer, value any) error {
	switch data := value.(type) {
	case estatapi.TablePage:
		rows := make([]table.Row, 0, len(data.Tables))
		for _, item := range data.Tables {
			rows = append(rows, table.Row{item.ID, item.StatisticsName, item.Title, item.SurveyDate, item.UpdatedDate})
		}
		renderTable(writer, table.Row{"TABLE ID", "STATISTICS", "TITLE", "SURVEY", "UPDATED"}, rows)
	case estatapi.Metadata:
		rows := []table.Row{}
		for _, dimension := range data.Dimensions {
			for _, item := range dimension.Values {
				rows = append(rows, table.Row{dimension.ID, dimension.Name, item.Code, item.Name, item.Level, item.Unit})
			}
		}
		renderTable(writer, table.Row{"DIMENSION", "DIMENSION NAME", "CODE", "NAME", "LEVEL", "UNIT"}, rows)
	case estatapi.DataSet:
		dimensions := dimensionIDs(data.Records)
		header := table.Row{}
		for _, dimension := range dimensions {
			header = append(header, strings.ToUpper(dimension))
		}
		header = append(header, "VALUE", "UNIT", "STATUS")
		rows := make([]table.Row, 0, len(data.Records))
		for _, record := range data.Records {
			row := table.Row{}
			for _, dimension := range dimensions {
				item := record.Dimensions[dimension]
				label := item.Name
				if label == "" {
					label = item.Code
				}
				row = append(row, label)
			}
			row = append(row, record.Value.Raw, record.Unit, record.Value.Kind)
			rows = append(rows, row)
		}
		renderTable(writer, header, rows)
	case estatapi.CatalogPage:
		rows := []table.Row{}
		for _, item := range data.Items {
			if len(item.Resources) == 0 {
				rows = append(rows, table.Row{item.ID, item.StatisticsName, item.Name, "", ""})
			}
			for _, resource := range item.Resources {
				rows = append(rows, table.Row{item.ID, item.StatisticsName, resource.Name, resource.Format, resource.URL})
			}
		}
		renderTable(writer, table.Row{"CATALOG ID", "STATISTICS", "RESOURCE", "FORMAT", "URL"}, rows)
	default:
		encoder := json.NewEncoder(writer)
		encoder.SetEscapeHTML(false)
		encoder.SetIndent("", "  ")
		return encoder.Encode(value)
	}
	return nil
}

func renderTable(writer io.Writer, header table.Row, rows []table.Row) {
	t := table.NewWriter()
	t.SetOutputMirror(writer)
	t.AppendHeader(header)
	t.AppendRows(rows)
	t.SetStyle(table.StyleLight)
	t.Render()
}

func dimensionIDs(records []estatapi.DataRecord) []string {
	set := map[string]struct{}{}
	for _, record := range records {
		for dimension := range record.Dimensions {
			set[dimension] = struct{}{}
		}
	}
	result := make([]string, 0, len(set))
	for dimension := range set {
		result = append(result, dimension)
	}
	sort.Slice(result, func(i, j int) bool {
		return dimensionOrder(result[i]) < dimensionOrder(result[j])
	})
	return result
}

func dimensionOrder(value string) string {
	switch value {
	case "tab":
		return "00"
	case "area":
		return "98"
	case "time":
		return "99"
	default:
		return value
	}
}
