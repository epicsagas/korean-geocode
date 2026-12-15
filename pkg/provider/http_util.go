package provider

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultHTTPTimeout  = 10 * time.Second
	maxResponseBodySize = 1 << 20 // 1 MiB
	maxErrorBodySize    = 4 << 10 // 4 KiB
)

func newHTTPClient() *http.Client {
	return &http.Client{
		Timeout: defaultHTTPTimeout,
	}
}

// sanitizeHTTPError redacts sensitive query parameters from *url.Error URLs so API keys are never leaked in error messages.
func sanitizeHTTPError(err error) error {
	if err == nil {
		return nil
	}
	var urlErr *url.Error
	if !errors.As(err, &urlErr) || urlErr.URL == "" {
		return err
	}

	parsed, parseErr := url.Parse(urlErr.URL)
	if parseErr != nil {
		return &url.Error{
			Op:  urlErr.Op,
			URL: "<redacted>",
			Err: urlErr.Err,
		}
	}

	q := parsed.Query()
	for param := range q {
		switch strings.ToLower(param) {
		case "key", "api_key", "apikey", "client_secret":
			q.Set(param, "REDACTED")
		}
	}
	parsed.RawQuery = q.Encode()

	return &url.Error{
		Op:  urlErr.Op,
		URL: parsed.String(),
		Err: urlErr.Err,
	}
}

func readErrorBody(r io.Reader) string {
	body, err := io.ReadAll(io.LimitReader(r, maxErrorBodySize))
	if err != nil {
		return ""
	}
	return string(body)
}
