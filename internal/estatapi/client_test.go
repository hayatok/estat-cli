package estatapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestSearchTablesSendsCredentialsAndNormalizesResponse(t *testing.T) {
	t.Parallel()
	transport := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Path != "/getStatsList" {
			t.Errorf("path = %q", request.URL.Path)
		}
		if got := request.URL.Query().Get("appId"); got != "secret-id" {
			t.Errorf("appId = %q", got)
		}
		if got := request.URL.Query().Get("searchWord"); got != "人口" {
			t.Errorf("searchWord = %q", got)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body: io.NopCloser(strings.NewReader(`{
			"GET_STATS_LIST": {
				"RESULT": {"STATUS": 0, "ERROR_MSG": "正常"},
				"DATALIST_INF": {
					"NUMBER": 1,
					"RESULT_INF": {"FROM_NUMBER": 1, "TO_NUMBER": 1},
					"TABLE_INF": {
						"@id": "0000123456",
						"STAT_NAME": {"@code": "00200521", "$": "国勢調査"},
						"GOV_ORG": {"@code": "00200", "$": "総務省"},
						"TITLE": {"$": "人口"}
					}
				}
			}
		}`)),
		}, nil
	})

	client, err := NewClient(ClientOptions{
		BaseURL:    "https://example.test",
		AppID:      "secret-id",
		HTTPClient: &http.Client{Timeout: time.Second, Transport: transport},
	})
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.SearchTables(context.Background(), TableSearchOptions{Word: "人口", Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(response.Data.Tables) != 1 || response.Data.Tables[0].ID != "0000123456" {
		t.Fatalf("unexpected response: %#v", response.Data)
	}
}

func TestSearchTablesAcceptsEmptyResultInfo(t *testing.T) {
	t.Parallel()
	transport := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body: io.NopCloser(strings.NewReader(`{
				"GET_STATS_LIST": {
					"RESULT": {"STATUS": 0, "ERROR_MSG": "正常"},
					"DATALIST_INF": {
						"NUMBER": 0,
						"RESULT_INF": "",
						"TABLE_INF": ""
					}
				}
			}`)),
		}, nil
	})

	client, err := NewClient(ClientOptions{
		BaseURL:    "https://example.test",
		AppID:      "secret-id",
		HTTPClient: &http.Client{Timeout: time.Second, Transport: transport},
	})
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.SearchTables(context.Background(), TableSearchOptions{
		Word:  "消費者物価指数 総合 年平均 2020年基準",
		Limit: 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.Data.Page.Total != 0 || len(response.Data.Tables) != 0 {
		t.Fatalf("unexpected response: %#v", response.Data)
	}
}

func TestSearchTablesRejectsInvalidPaginationNumbers(t *testing.T) {
	t.Parallel()
	for _, total := range []string{
		`"not-a-number"`,
		`"999999999999999999999999999999999999999999999999"`,
	} {
		total := total
		t.Run(total, func(t *testing.T) {
			t.Parallel()
			transport := roundTripFunc(func(request *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body: io.NopCloser(strings.NewReader(`{
						"GET_STATS_LIST": {
							"RESULT": {"STATUS": 0, "ERROR_MSG": "正常"},
							"DATALIST_INF": {
								"NUMBER": ` + total + `,
								"RESULT_INF": "",
								"TABLE_INF": ""
							}
						}
					}`)),
				}, nil
			})
			client, err := NewClient(ClientOptions{
				BaseURL:    "https://example.test",
				AppID:      "secret-id",
				HTTPClient: &http.Client{Timeout: time.Second, Transport: transport},
			})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := client.SearchTables(context.Background(), TableSearchOptions{Limit: 1}); err == nil {
				t.Fatalf("expected invalid pagination total %s to be rejected", total)
			}
		})
	}
}

func TestAPIErrorDoesNotExposeApplicationID(t *testing.T) {
	t.Parallel()
	transport := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusForbidden,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body: io.NopCloser(strings.NewReader(`{
			"GET_STATS_LIST": {
				"RESULT": {"STATUS": 100, "ERROR_MSG": "認証に失敗しました"}
			}
		}`)),
		}, nil
	})
	client, err := NewClient(ClientOptions{
		BaseURL:    "https://example.test",
		AppID:      "do-not-leak",
		HTTPClient: &http.Client{Transport: transport},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.SearchTables(context.Background(), TableSearchOptions{Limit: 1})
	if err == nil {
		t.Fatal("expected an API error")
	}
	if contains := stringContains(err.Error(), "do-not-leak"); contains {
		t.Fatalf("error leaked application ID: %v", err)
	}
}

func TestTransportErrorDoesNotExposeApplicationID(t *testing.T) {
	t.Parallel()
	transport := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		return nil, errors.New("network unavailable")
	})
	client, err := NewClient(ClientOptions{
		BaseURL:    "https://example.test",
		AppID:      "do-not-leak",
		HTTPClient: &http.Client{Transport: transport},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.SearchTables(context.Background(), TableSearchOptions{Limit: 1})
	if err == nil {
		t.Fatal("expected a transport error")
	}
	if stringContains(err.Error(), "do-not-leak") {
		t.Fatalf("error leaked application ID: %v", err)
	}
}

func stringContains(value, target string) bool {
	for index := 0; index+len(target) <= len(value); index++ {
		if value[index:index+len(target)] == target {
			return true
		}
	}
	return false
}
