package currency

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Client struct {
	baseUrl string
	apiKey  string
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseUrl: baseURL,
		apiKey:  apiKey,
	}
}

type Response struct {
	Result string             `json:"result"`
	Rates  map[string]float64 `json:"conversion_rates"`
}

func (c *Client) GetRate(base string, target string) (float64, error) {
	url := fmt.Sprintf("%s/%s/latest/%s",
		strings.TrimRight(c.baseUrl, "/"),
		c.apiKey,
		base,
	)
	fmt.Printf(url)

	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var data Response
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, err
	}

	rate, ok := data.Rates[target]
	if !ok {
		return 0, fmt.Errorf("currency not found")
	}

	return rate, nil
}
