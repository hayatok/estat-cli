package estatapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

type wireResult struct {
	Status   Scalar `json:"STATUS"`
	ErrorMsg Scalar `json:"ERROR_MSG"`
	Date     Scalar `json:"DATE"`
}

func (r wireResult) statusCode() (int, error) {
	return nonNegativeIntValue("RESULT.STATUS", r.Status)
}

type wirePage struct {
	Total Scalar `json:"TOTAL_NUMBER"`
	From  Scalar `json:"FROM_NUMBER"`
	To    Scalar `json:"TO_NUMBER"`
	Next  Scalar `json:"NEXT_KEY"`
}

func (p *wirePage) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		*p = wirePage{}
		return nil
	}
	if data[0] == '"' {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		if value != "" {
			return fmt.Errorf("decode RESULT_INF: expected object or empty string")
		}
		*p = wirePage{}
		return nil
	}
	type pageAlias wirePage
	return json.Unmarshal(data, (*pageAlias)(p))
}

func nonNegativeIntValue(field string, value Scalar) (int, error) {
	text := value.String()
	if text == "" {
		return 0, nil
	}
	number, err := strconv.Atoi(text)
	if err != nil || number < 0 {
		return 0, fmt.Errorf("decode e-Stat response: invalid %s %q", field, text)
	}
	return number, nil
}

func normalizedPage(number Scalar, page wirePage) (PageInfo, error) {
	total, err := nonNegativeIntValue("RESULT_INF.TOTAL_NUMBER", page.Total)
	if err != nil {
		return PageInfo{}, err
	}
	if total == 0 {
		total, err = nonNegativeIntValue("NUMBER", number)
		if err != nil {
			return PageInfo{}, err
		}
	}
	from, err := nonNegativeIntValue("RESULT_INF.FROM_NUMBER", page.From)
	if err != nil {
		return PageInfo{}, err
	}
	to, err := nonNegativeIntValue("RESULT_INF.TO_NUMBER", page.To)
	if err != nil {
		return PageInfo{}, err
	}
	next, err := nonNegativeIntValue("RESULT_INF.NEXT_KEY", page.Next)
	if err != nil {
		return PageInfo{}, err
	}
	return PageInfo{
		Total: total,
		From:  from,
		To:    to,
		Next:  next,
	}, nil
}

type wireTable struct {
	ID             Scalar `json:"@id"`
	StatName       Node   `json:"STAT_NAME"`
	GovOrg         Node   `json:"GOV_ORG"`
	StatisticsName Node   `json:"STATISTICS_NAME"`
	Title          Node   `json:"TITLE"`
	Cycle          Scalar `json:"CYCLE"`
	SurveyDate     Scalar `json:"SURVEY_DATE"`
	OpenDate       Scalar `json:"OPEN_DATE"`
	UpdatedDate    Scalar `json:"UPDATED_DATE"`
	CollectArea    Scalar `json:"COLLECT_AREA"`
	OverallTotal   Scalar `json:"OVERALL_TOTAL_NUMBER"`
}

func normalizeTable(table wireTable) (Table, error) {
	totalRecords, err := nonNegativeIntValue("TABLE_INF.OVERALL_TOTAL_NUMBER", table.OverallTotal)
	if err != nil {
		return Table{}, err
	}
	return Table{
		ID:             table.ID.String(),
		StatisticsCode: table.StatName.Code.String(),
		StatisticsName: table.StatName.Value.String(),
		Organization:   table.GovOrg.Value.String(),
		Title:          table.Title.Value.String(),
		Cycle:          table.Cycle.String(),
		SurveyDate:     table.SurveyDate.String(),
		OpenDate:       table.OpenDate.String(),
		UpdatedDate:    table.UpdatedDate.String(),
		CollectArea:    table.CollectArea.String(),
		TotalRecords:   totalRecords,
	}, nil
}

type wireClass struct {
	Code       Scalar `json:"@code"`
	Name       Scalar `json:"@name"`
	Level      Scalar `json:"@level"`
	Unit       Scalar `json:"@unit"`
	ParentCode Scalar `json:"@parentCode"`
	AddInfo    Scalar `json:"@addInf"`
}

type wireClassObject struct {
	ID      Scalar          `json:"@id"`
	Name    Scalar          `json:"@name"`
	Classes Many[wireClass] `json:"CLASS"`
}

type wireClassInfo struct {
	Objects Many[wireClassObject] `json:"CLASS_OBJ"`
}

func normalizeClasses(info wireClassInfo) []ClassGroup {
	groups := make([]ClassGroup, 0, len(info.Objects))
	for _, object := range info.Objects {
		group := ClassGroup{
			ID:     object.ID.String(),
			Name:   object.Name.String(),
			Values: make([]ClassValue, 0, len(object.Classes)),
		}
		for _, class := range object.Classes {
			group.Values = append(group.Values, ClassValue{
				Code:       class.Code.String(),
				Name:       class.Name.String(),
				Level:      class.Level.String(),
				Unit:       class.Unit.String(),
				ParentCode: class.ParentCode.String(),
				AddInfo:    class.AddInfo.String(),
			})
		}
		groups = append(groups, group)
	}
	return groups
}

type wireCell map[string]Scalar

func (c *wireCell) UnmarshalJSON(data []byte) error {
	var values map[string]json.RawMessage
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	result := make(wireCell, len(values))
	for key, raw := range values {
		var scalar Scalar
		if err := json.Unmarshal(raw, &scalar); err != nil {
			return fmt.Errorf("decode cell field %s: %w", key, err)
		}
		result[key] = scalar
	}
	*c = result
	return nil
}

type wireNote struct {
	Char       Scalar `json:"@char"`
	Annotation Scalar `json:"@annotation"`
	Value      Scalar `json:"$"`
}

type wireDataInfo struct {
	Notes       Many[wireNote] `json:"NOTE"`
	Annotations Many[wireNote] `json:"ANNOTATION"`
	Values      Many[wireCell] `json:"VALUE"`
}

func (d *wireDataInfo) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		*d = wireDataInfo{}
		return nil
	}
	if data[0] == '"' {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		if value != "" {
			return fmt.Errorf("decode DATA_INF: expected object or empty string")
		}
		*d = wireDataInfo{}
		return nil
	}
	type dataInfoAlias wireDataInfo
	return json.Unmarshal(data, (*dataInfoAlias)(d))
}

func decodeJSON(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("decode e-Stat response: %w", err)
	}
	return nil
}
