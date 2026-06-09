// Package currency
package currency

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"
)

type Client interface {
	GetRate(base string, target string) (float64, error)
}

type httpClient struct {
	baseURL string
	apiKey  string
	logger  *zap.SugaredLogger
	http    *http.Client
}

func NewClient(baseURL, apiKey string, logger *zap.SugaredLogger) Client {
	return &httpClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		logger:  logger,
		http: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

type Response struct {
	Result string             `json:"result"`
	Rates  map[string]float64 `json:"conversion_rates"`
}

func (c *httpClient) GetRate(base string, target string) (float64, error) {
	url := fmt.Sprintf("%s/%s/latest/%s",
		strings.TrimRight(c.baseURL, "/"),
		c.apiKey,
		base,
	)

	c.logger.Infow("currency request started",
		"url", url,
		"base", base,
		"target", target,
	)

	resp, err := c.http.Get(url)
	if err != nil {
		c.logger.Errorw("currency request failed",
			"url", url,
			"error", err,
		)
		return 0, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		c.logger.Errorw("currency API returned non-200",
			"url", url,
			"status", resp.StatusCode,
		)
		return 0, fmt.Errorf("currency API error: %d", resp.StatusCode)
	}

	var data Response
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		c.logger.Errorw("failed to decode currency response",
			"url", url,
			"error", err,
		)
		return 0, err
	}

	rate, ok := data.Rates[target]
	if !ok {
		c.logger.Warnw("currency not found",
			"target", target,
			"available_rates", len(data.Rates),
		)
		return 0, fmt.Errorf("currency not found")
	}

	c.logger.Infow("currency rate received",
		"base", base,
		"target", target,
		"rate", rate,
	)

	return rate, nil
}
