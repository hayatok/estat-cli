package estatapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const DefaultBaseURL = "https://api.e-stat.go.jp/rest/3.0/app/json"

type Client struct {
	baseURL    string
	appID      string
	httpClient *http.Client
	userAgent  string
	maxRetries int
}

type ClientOptions struct {
	BaseURL    string
	AppID      string
	HTTPClient *http.Client
	UserAgent  string
	MaxRetries int
}

func NewClient(options ClientOptions) (*Client, error) {
	baseURL := strings.TrimRight(options.BaseURL, "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("invalid API base URL")
	}
	httpClient := options.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	retries := options.MaxRetries
	if retries < 0 {
		retries = 0
	}
	return &Client{
		baseURL:    baseURL,
		appID:      options.AppID,
		httpClient: httpClient,
		userAgent:  options.UserAgent,
		maxRetries: retries,
	}, nil
}

type APIError struct {
	StatusCode int
	APIStatus  int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("e-Stat API error %d: %s", e.APIStatus, e.Message)
}

type HTTPError struct {
	StatusCode int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("e-Stat API returned HTTP %d", e.StatusCode)
}

func (c *Client) get(ctx context.Context, endpoint string, parameters url.Values) ([]byte, int, error) {
	if c.appID == "" {
		return nil, 0, errors.New("e-Stat application ID is not configured")
	}
	query := cloneValues(parameters)
	query.Set("appId", c.appID)
	query.Set("lang", valueOrDefault(query.Get("lang"), "J"))

	requestURL := c.baseURL + "/" + endpoint + "?" + query.Encode()
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
		if err != nil {
			return nil, 0, fmt.Errorf("build API request: %w", err)
		}
		request.Header.Set("Accept", "application/json")
		if c.userAgent != "" {
			request.Header.Set("User-Agent", c.userAgent)
		}

		response, err := c.httpClient.Do(request)
		if err != nil {
			var urlError *url.Error
			if errors.As(err, &urlError) {
				err = urlError.Err
			}
			lastErr = fmt.Errorf("request e-Stat API: %w", err)
			if attempt < c.maxRetries && sleepRetry(ctx, attempt, "") {
				continue
			}
			return nil, 0, lastErr
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, 256<<20))
		response.Body.Close()
		if readErr != nil {
			return nil, response.StatusCode, fmt.Errorf("read e-Stat response: %w", readErr)
		}
		if retryableStatus(response.StatusCode) && attempt < c.maxRetries {
			if sleepRetry(ctx, attempt, response.Header.Get("Retry-After")) {
				continue
			}
		}
		return body, response.StatusCode, nil
	}
	return nil, 0, lastErr
}

func retryableStatus(status int) bool {
	return status == http.StatusTooManyRequests ||
		status == http.StatusBadGateway ||
		status == http.StatusServiceUnavailable ||
		status == http.StatusGatewayTimeout
}

func sleepRetry(ctx context.Context, attempt int, retryAfter string) bool {
	delay := time.Duration(1<<attempt) * 200 * time.Millisecond
	if seconds, err := strconv.Atoi(retryAfter); err == nil && seconds >= 0 {
		delay = time.Duration(seconds) * time.Second
	} else {
		// Add a small jitter so multiple clients do not retry in lockstep.
		jitter := time.Duration(time.Now().UnixNano()%21-10) * delay / 100
		delay += jitter
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func cloneValues(values url.Values) url.Values {
	result := make(url.Values, len(values))
	for key, items := range values {
		result[key] = append([]string(nil), items...)
	}
	return result
}

func valueOrDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func validateResult(result wireResult, httpStatus int, secrets ...string) error {
	status, err := result.statusCode()
	if err != nil {
		return err
	}
	if status >= 100 {
		message := result.ErrorMsg.String()
		for _, secret := range secrets {
			if secret != "" {
				message = strings.ReplaceAll(message, secret, "[REDACTED]")
			}
		}
		return &APIError{
			StatusCode: httpStatus,
			APIStatus:  status,
			Message:    message,
		}
	}
	if httpStatus < 200 || httpStatus >= 300 {
		return &HTTPError{StatusCode: httpStatus}
	}
	return nil
}
