package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/hayatok/estat-cli/internal/estatapi"
)

type cliRoundTripFunc func(*http.Request) (*http.Response, error)

func (f cliRoundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestDataGetFollowsPaginationAndHonorsMaximum(t *testing.T) {
	t.Setenv("ESTAT_APP_ID", "secret-id")
	t.Setenv("ESTAT_CONFIG", "")

	originalTransport := http.DefaultTransport
	var mutex sync.Mutex
	var starts []string
	http.DefaultTransport = cliRoundTripFunc(func(request *http.Request) (*http.Response, error) {
		mutex.Lock()
		starts = append(starts, request.URL.Query().Get("startPosition"))
		call := len(starts)
		mutex.Unlock()

		next := 0
		value := "100"
		timeCode := "2024000000"
		if call == 1 {
			next = 2
			value = "200"
			timeCode = "2025000000"
		}
		body := `{
			"GET_STATS_DATA": {
				"RESULT": {"STATUS": 0, "ERROR_MSG": "正常"},
				"STATISTICAL_DATA": {
					"RESULT_INF": {
						"TOTAL_NUMBER": 2,
						"FROM_NUMBER": ` + integerString(call) + `,
						"TO_NUMBER": ` + integerString(call) + `,
						"NEXT_KEY": ` + integerString(next) + `
					},
					"TABLE_INF": {"@id": "0001", "TITLE": {"$": "人口"}},
					"CLASS_INF": {
						"CLASS_OBJ": {
							"@id": "time",
							"@name": "時間軸",
							"CLASS": {"@code": "` + timeCode + `", "@name": "` + timeCode + `"}
						}
					},
					"DATA_INF": {
						"VALUE": {"@time": "` + timeCode + `", "@unit": "人", "$": "` + value + `"}
					}
				}
			}
		}`
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})
	t.Cleanup(func() {
		http.DefaultTransport = originalTransport
	})

	var stdout, stderr bytes.Buffer
	command := newRootCommand(BuildInfo{Version: "test"}, strings.NewReader(""), &stdout, &stderr)
	command.SetArgs([]string{
		"--base-url", "https://example.test",
		"--output", "json",
		"data", "get", "0001",
		"--all-pages",
		"--page-size", "1",
		"--max-records", "2",
	})
	if err := command.Execute(); err != nil {
		t.Fatalf("Execute: %v\nstderr: %s", err, stderr.String())
	}
	if len(starts) != 2 || starts[0] != "1" || starts[1] != "2" {
		t.Fatalf("start positions = %#v", starts)
	}
	if strings.Contains(stdout.String(), "secret-id") || strings.Contains(stderr.String(), "secret-id") {
		t.Fatal("application ID leaked to command output")
	}
	var data estatapi.DataSet
	if err := json.Unmarshal(stdout.Bytes(), &data); err != nil {
		t.Fatalf("decode output: %v\n%s", err, stdout.String())
	}
	if len(data.Records) != 2 || data.Page.Truncated {
		t.Fatalf("unexpected data output: %#v", data)
	}
}

func TestOneBasedStartFlagsRejectValuesBelowOne(t *testing.T) {
	for _, args := range [][]string{
		{"tables", "search", "--start", "0"},
		{"catalog", "search", "--start", "-1"},
		{"data", "get", "0001", "--start", "0"},
	} {
		args := args
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			t.Setenv("ESTAT_APP_ID", "")
			t.Setenv("ESTAT_CONFIG", t.TempDir()+"/missing.json")
			var stdout, stderr bytes.Buffer
			command := newRootCommand(BuildInfo{Version: "test"}, strings.NewReader(""), &stdout, &stderr)
			command.SetArgs(args)
			err := command.Execute()
			if err == nil {
				t.Fatal("expected a usage error")
			}
			if ExitCode(err) != 2 || !strings.Contains(err.Error(), "--start") {
				t.Fatalf("error = %v (exit %d), want --start usage error", err, ExitCode(err))
			}
		})
	}
}

func TestSearchEnumFlagsRejectOutOfRangeValues(t *testing.T) {
	for _, args := range [][]string{
		{"tables", "search", "--kind", "0"},
		{"tables", "search", "--kind", "3"},
		{"tables", "search", "--collect-area", "-1"},
		{"tables", "search", "--collect-area", "4"},
	} {
		args := args
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			t.Setenv("ESTAT_APP_ID", "")
			t.Setenv("ESTAT_CONFIG", t.TempDir()+"/missing.json")
			var stdout, stderr bytes.Buffer
			command := newRootCommand(BuildInfo{Version: "test"}, strings.NewReader(""), &stdout, &stderr)
			command.SetArgs(args)
			err := command.Execute()
			if err == nil {
				t.Fatal("expected a usage error")
			}
			if ExitCode(err) != 2 {
				t.Fatalf("error = %v (exit %d), want usage error", err, ExitCode(err))
			}
		})
	}
}

func TestRecordLimitFlagsRejectValuesOutsideDocumentedRange(t *testing.T) {
	for _, args := range [][]string{
		{"tables", "search", "--limit", "0"},
		{"tables", "search", "--limit", "100001"},
		{"catalog", "search", "--limit", "0"},
		{"catalog", "search", "--limit", "100001"},
		{"data", "get", "0001", "--page-size", "0"},
		{"data", "get", "0001", "--page-size", "100001"},
		{"data", "get", "0001", "--max-records", "0"},
	} {
		args := args
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			t.Setenv("ESTAT_APP_ID", "")
			t.Setenv("ESTAT_CONFIG", t.TempDir()+"/missing.json")
			var stdout, stderr bytes.Buffer
			command := newRootCommand(BuildInfo{Version: "test"}, strings.NewReader(""), &stdout, &stderr)
			command.SetArgs(args)
			err := command.Execute()
			if err == nil {
				t.Fatal("expected a usage error")
			}
			if ExitCode(err) != 2 {
				t.Fatalf("error = %v (exit %d), want usage error", err, ExitCode(err))
			}
		})
	}
}

func TestDataGetEnforcesMaxRecordsWhenAPIOverReturns(t *testing.T) {
	t.Setenv("ESTAT_APP_ID", "secret-id")
	t.Setenv("ESTAT_CONFIG", "")

	originalTransport := http.DefaultTransport
	http.DefaultTransport = cliRoundTripFunc(func(request *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body: io.NopCloser(strings.NewReader(`{
				"GET_STATS_DATA": {
					"RESULT": {"STATUS": 0, "ERROR_MSG": "正常"},
					"STATISTICAL_DATA": {
						"RESULT_INF": {
							"TOTAL_NUMBER": 2,
							"FROM_NUMBER": 1,
							"TO_NUMBER": 2,
							"NEXT_KEY": 0
						},
						"TABLE_INF": {"@id": "0001", "TITLE": {"$": "人口"}},
						"DATA_INF": {
							"VALUE": [
								{"@time": "2024000000", "$": "100"},
								{"@time": "2025000000", "$": "200"}
							]
						}
					}
				}
			}`)),
		}, nil
	})
	t.Cleanup(func() {
		http.DefaultTransport = originalTransport
	})

	var stdout, stderr bytes.Buffer
	command := newRootCommand(BuildInfo{Version: "test"}, strings.NewReader(""), &stdout, &stderr)
	command.SetArgs([]string{
		"--base-url", "https://example.test",
		"--output", "json",
		"data", "get", "0001",
		"--all-pages",
		"--page-size", "1",
		"--max-records", "1",
	})
	if err := command.Execute(); err != nil {
		t.Fatalf("Execute: %v\nstderr: %s", err, stderr.String())
	}
	var data estatapi.DataSet
	if err := json.Unmarshal(stdout.Bytes(), &data); err != nil {
		t.Fatalf("decode output: %v\n%s", err, stdout.String())
	}
	if len(data.Records) != 1 {
		t.Fatalf("records = %d, want hard maximum 1", len(data.Records))
	}
}

func integerString(value int) string {
	const digits = "0123456789"
	if value == 0 {
		return "0"
	}
	var result [20]byte
	index := len(result)
	for value > 0 {
		index--
		result[index] = digits[value%10]
		value /= 10
	}
	return string(result[index:])
}
