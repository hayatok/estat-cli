package estatapi

import (
	"context"
	"net/url"
)

type wireMetadataEnvelope struct {
	Root struct {
		Result   wireResult `json:"RESULT"`
		Metadata struct {
			Table   wireTable     `json:"TABLE_INF"`
			Classes wireClassInfo `json:"CLASS_INF"`
		} `json:"METADATA_INF"`
	} `json:"GET_META_INFO"`
}

func (c *Client) GetMetadata(ctx context.Context, tableID string, explanations bool) (Response[Metadata], error) {
	parameters := url.Values{"statsDataId": []string{tableID}}
	if !explanations {
		parameters.Set("explanationGetFlg", "N")
	}
	raw, status, err := c.get(ctx, "getMetaInfo", parameters)
	if err != nil {
		return Response[Metadata]{}, err
	}
	var envelope wireMetadataEnvelope
	if err := decodeJSON(raw, &envelope); err != nil {
		return Response[Metadata]{}, err
	}
	if err := validateResult(envelope.Root.Result, status, c.appID); err != nil {
		return Response[Metadata]{Raw: raw}, err
	}
	table, err := normalizeTable(envelope.Root.Metadata.Table)
	if err != nil {
		return Response[Metadata]{Raw: raw}, err
	}
	metadata := Metadata{
		SchemaVersion: SchemaVersion,
		Kind:          "metadata",
		Table:         table,
		Dimensions:    normalizeClasses(envelope.Root.Metadata.Classes),
	}
	return Response[Metadata]{Data: metadata, Raw: raw}, nil
}
