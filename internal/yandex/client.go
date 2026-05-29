package yandex

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const baseURL = "https://api.rasp.yandex.net/v3.0"

type Client struct {
	apiKey string
	hc     *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		hc:     &http.Client{Timeout: 15 * time.Second},
	}
}

// in future add retry logic for fix network problems
// now fix a possible network issues is not main idea
func (c *Client) Search(ctx context.Context, from, to, date string) (*SearchResponse, error) {
	q := url.Values{}
	q.Set("apikey", c.apiKey)
	q.Set("from", from)
	q.Set("to", to)
	q.Set("date", date)
	q.Set("lang", "ru_RU")
	q.Set("format", "json")
	q.Set("transfers", "true")

	u := baseURL + "/search/?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("yandex search: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("yandex search: status %d: %s", resp.StatusCode, string(body))
	}

	var out SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("yandex search decode: %w", err)
	}
	return &out, nil
}

func (c *Client) StationsList(ctx context.Context) (*StationsListRoot, error) {
	q := url.Values{}
	q.Set("apikey", c.apiKey)
	q.Set("lang", "ru_RU")
	q.Set("format", "json")

	u := baseURL + "/stations_list/?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	hc := &http.Client{Timeout: 2 * time.Minute}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("yandex stations_list: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("yandex stations_list: status %d: %s", resp.StatusCode, string(body))
	}

	var root StationsListRoot
	if err := json.NewDecoder(resp.Body).Decode(&root); err != nil {
		return nil, fmt.Errorf("decode stations_list: %w", err)
	}

	return &root, nil
}

// health not implement, cause it is a  polling-bot
