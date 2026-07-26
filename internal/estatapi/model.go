package estatapi

import "encoding/json"

const SchemaVersion = "1"

type ResultInfo struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Date    string `json:"date,omitempty"`
}

type PageInfo struct {
	Total     int  `json:"total"`
	From      int  `json:"from,omitempty"`
	To        int  `json:"to,omitempty"`
	Next      int  `json:"next,omitempty"`
	Truncated bool `json:"truncated"`
}

type Table struct {
	ID             string `json:"id"`
	StatisticsCode string `json:"statistics_code,omitempty"`
	StatisticsName string `json:"statistics_name,omitempty"`
	Organization   string `json:"organization,omitempty"`
	Title          string `json:"title,omitempty"`
	Cycle          string `json:"cycle,omitempty"`
	SurveyDate     string `json:"survey_date,omitempty"`
	OpenDate       string `json:"open_date,omitempty"`
	UpdatedDate    string `json:"updated_date,omitempty"`
	CollectArea    string `json:"collect_area,omitempty"`
	TotalRecords   int    `json:"total_records,omitempty"`
}

type TablePage struct {
	SchemaVersion string   `json:"schema_version"`
	Kind          string   `json:"kind"`
	Page          PageInfo `json:"page"`
	Tables        []Table  `json:"tables"`
}

type ClassValue struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	Level      string `json:"level,omitempty"`
	Unit       string `json:"unit,omitempty"`
	ParentCode string `json:"parent_code,omitempty"`
	AddInfo    string `json:"additional_info,omitempty"`
}

type ClassGroup struct {
	ID     string       `json:"id"`
	Name   string       `json:"name"`
	Values []ClassValue `json:"values"`
}

type Metadata struct {
	SchemaVersion string       `json:"schema_version"`
	Kind          string       `json:"kind"`
	Table         Table        `json:"table"`
	Dimensions    []ClassGroup `json:"dimensions"`
}

type DimensionValue struct {
	Code string `json:"code"`
	Name string `json:"name,omitempty"`
}

type StatisticalValue struct {
	Raw    string       `json:"raw"`
	Number *json.Number `json:"number"`
	Kind   string       `json:"kind"`
	Note   string       `json:"note,omitempty"`
}

type DataRecord struct {
	TableID    string                    `json:"table_id"`
	Dimensions map[string]DimensionValue `json:"dimensions"`
	Unit       string                    `json:"unit,omitempty"`
	Value      StatisticalValue          `json:"value"`
	Annotation string                    `json:"annotation,omitempty"`
}

type DataSet struct {
	SchemaVersion string       `json:"schema_version"`
	Kind          string       `json:"kind"`
	Table         Table        `json:"table"`
	Dimensions    []ClassGroup `json:"dimensions,omitempty"`
	Page          PageInfo     `json:"page"`
	Records       []DataRecord `json:"records"`
}

type CatalogResource struct {
	ID           string `json:"id"`
	Name         string `json:"name,omitempty"`
	TableName    string `json:"table_name,omitempty"`
	URL          string `json:"url,omitempty"`
	Format       string `json:"format,omitempty"`
	ReleaseDate  string `json:"release_date,omitempty"`
	ModifiedDate string `json:"modified_date,omitempty"`
	Language     string `json:"language,omitempty"`
}

type CatalogItem struct {
	ID             string            `json:"id"`
	StatisticsCode string            `json:"statistics_code,omitempty"`
	StatisticsName string            `json:"statistics_name,omitempty"`
	Organization   string            `json:"organization,omitempty"`
	Name           string            `json:"name,omitempty"`
	SurveyDate     string            `json:"survey_date,omitempty"`
	ReleaseDate    string            `json:"release_date,omitempty"`
	ModifiedDate   string            `json:"modified_date,omitempty"`
	LandingPage    string            `json:"landing_page,omitempty"`
	Resources      []CatalogResource `json:"resources"`
}

type CatalogPage struct {
	SchemaVersion string        `json:"schema_version"`
	Kind          string        `json:"kind"`
	Page          PageInfo      `json:"page"`
	Items         []CatalogItem `json:"items"`
}

type Response[T any] struct {
	Data T
	Raw  []byte
}
