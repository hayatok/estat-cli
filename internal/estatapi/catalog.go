package estatapi

import (
	"context"
	"net/url"
)

type CatalogSearchOptions struct {
	Word          string
	SurveyYears   string
	OpenYears     string
	StatsField    string
	StatsCode     string
	DataType      string
	UpdatedDate   string
	StartPosition int
	Limit         int
}

type wireCatalogTitle struct {
	Name        Scalar `json:"NAME"`
	TableName   Scalar `json:"TABLE_NAME"`
	SurveyDate  Scalar `json:"SURVEY_DATE"`
	CollectArea Scalar `json:"COLLECT_AREA"`
}

type wireCatalogDataset struct {
	StatName     Node             `json:"STAT_NAME"`
	Organization Node             `json:"ORGANIZATION"`
	Title        wireCatalogTitle `json:"TITLE"`
	ReleaseDate  Scalar           `json:"RELEASE_DATE"`
	Modified     Scalar           `json:"LAST_MODIFIED_DATE"`
	LandingPage  Scalar           `json:"LANDING_PAGE"`
}

type wireCatalogResource struct {
	ID          Scalar           `json:"@id"`
	Title       wireCatalogTitle `json:"TITLE"`
	URL         Scalar           `json:"URL"`
	Format      Scalar           `json:"FORMAT"`
	ReleaseDate Scalar           `json:"RELEASE_DATE"`
	Modified    Scalar           `json:"LAST_MODIFIED_DATE"`
	Language    Scalar           `json:"LANGUAGE"`
}

type wireCatalogItem struct {
	ID        Scalar             `json:"@id"`
	Dataset   wireCatalogDataset `json:"DATASET"`
	Resources struct {
		Items Many[wireCatalogResource] `json:"RESOURCE"`
	} `json:"RESOURCES"`
}

type wireCatalogEnvelope struct {
	Root struct {
		Result wireResult `json:"RESULT"`
		Data   struct {
			Number Scalar                `json:"NUMBER"`
			Page   wirePage              `json:"RESULT_INF"`
			Items  Many[wireCatalogItem] `json:"DATA_CATALOG_INF"`
		} `json:"DATA_CATALOG_LIST_INF"`
	} `json:"GET_DATA_CATALOG"`
}

func (c *Client) SearchCatalog(ctx context.Context, options CatalogSearchOptions) (Response[CatalogPage], error) {
	parameters := url.Values{}
	set(parameters, "searchWord", options.Word)
	set(parameters, "surveyYears", options.SurveyYears)
	set(parameters, "openYears", options.OpenYears)
	set(parameters, "statsField", options.StatsField)
	set(parameters, "statsCode", options.StatsCode)
	set(parameters, "dataType", options.DataType)
	set(parameters, "updatedDate", options.UpdatedDate)
	setInt(parameters, "startPosition", options.StartPosition)
	setInt(parameters, "limit", options.Limit)
	parameters.Set("explanationGetFlg", "N")

	raw, status, err := c.get(ctx, "getDataCatalog", parameters)
	if err != nil {
		return Response[CatalogPage]{}, err
	}
	var envelope wireCatalogEnvelope
	if err := decodeJSON(raw, &envelope); err != nil {
		return Response[CatalogPage]{}, err
	}
	if err := validateResult(envelope.Root.Result, status, c.appID); err != nil {
		return Response[CatalogPage]{Raw: raw}, err
	}
	items := make([]CatalogItem, 0, len(envelope.Root.Data.Items))
	for _, item := range envelope.Root.Data.Items {
		normalized := CatalogItem{
			ID:             item.ID.String(),
			StatisticsCode: item.Dataset.StatName.Code.String(),
			StatisticsName: item.Dataset.StatName.Value.String(),
			Organization:   item.Dataset.Organization.Value.String(),
			Name:           item.Dataset.Title.Name.String(),
			SurveyDate:     item.Dataset.Title.SurveyDate.String(),
			ReleaseDate:    item.Dataset.ReleaseDate.String(),
			ModifiedDate:   item.Dataset.Modified.String(),
			LandingPage:    item.Dataset.LandingPage.String(),
			Resources:      make([]CatalogResource, 0, len(item.Resources.Items)),
		}
		for _, resource := range item.Resources.Items {
			normalized.Resources = append(normalized.Resources, CatalogResource{
				ID:           resource.ID.String(),
				Name:         resource.Title.Name.String(),
				TableName:    resource.Title.TableName.String(),
				URL:          resource.URL.String(),
				Format:       resource.Format.String(),
				ReleaseDate:  resource.ReleaseDate.String(),
				ModifiedDate: resource.Modified.String(),
				Language:     resource.Language.String(),
			})
		}
		items = append(items, normalized)
	}
	pageInfo, err := normalizedPage(envelope.Root.Data.Number, envelope.Root.Data.Page)
	if err != nil {
		return Response[CatalogPage]{Raw: raw}, err
	}
	page := CatalogPage{
		SchemaVersion: SchemaVersion,
		Kind:          "catalog_list",
		Page:          pageInfo,
		Items:         items,
	}
	return Response[CatalogPage]{Data: page, Raw: raw}, nil
}
