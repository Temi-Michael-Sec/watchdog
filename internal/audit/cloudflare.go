package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Cloudflare reads a zone through the Cloudflare API.
//
// The token is read from the environment and never from a flag: a flag lands in
// shell history and is visible in `ps` to every other user on the machine.
type Cloudflare struct {
	Token   string
	BaseURL string
	HTTP    *http.Client
}

// CloudflareFromEnv returns a provider configured from CLOUDFLARE_API_TOKEN.
func CloudflareFromEnv() (*Cloudflare, error) {
	token := strings.TrimSpace(os.Getenv("CLOUDFLARE_API_TOKEN"))
	if token == "" {
		return nil, fmt.Errorf(
			"CLOUDFLARE_API_TOKEN is not set.\n" +
				"Create a token at https://dash.cloudflare.com/profile/api-tokens with\n" +
				"read-only permissions — Zone:Read and DNS:Read are enough. A token that\n" +
				"can only read cannot be used to change anything if it leaks.")
	}
	return &Cloudflare{Token: token}, nil
}

func (Cloudflare) Name() string { return "cloudflare" }

func (c *Cloudflare) Zone(ctx context.Context, domain string) (Zone, error) {
	var zones []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Status string `json:"status"`
	}
	if err := c.get(ctx, "/zones?name="+url.QueryEscape(domain), &zones); err != nil {
		return Zone{}, err
	}
	if len(zones) == 0 {
		return Zone{}, fmt.Errorf("this token can see no zone called %q", domain)
	}
	zone := Zone{ID: zones[0].ID, Name: zones[0].Name, Status: zones[0].Status}

	var records []struct {
		Type    string `json:"type"`
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if err := c.get(ctx, "/zones/"+zone.ID+"/dns_records?per_page=500", &records); err != nil {
		return zone, err
	}
	for _, r := range records {
		zone.Records = append(zone.Records, Record{Type: r.Type, Name: r.Name, Content: r.Content})
	}

	// DNSSEC lives on its own endpoint and is not worth failing the audit for.
	var dnssec struct {
		Status string `json:"status"`
	}
	if err := c.get(ctx, "/zones/"+zone.ID+"/dnssec", &dnssec); err == nil {
		zone.DNSSEC = dnssec.Status
	}

	return zone, nil
}

// get unwraps Cloudflare's envelope, which reports failures inside a 200 as
// often as it does with a status code.
func (c *Cloudflare) get(ctx context.Context, path string, out any) error {
	base := c.BaseURL
	if base == "" {
		base = "https://api.cloudflare.com/client/v4"
	}
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(base, "/")+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var envelope struct {
		Success bool                       `json:"success"`
		Errors  []struct{ Message string } `json:"errors"`
		Result  json.RawMessage            `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return fmt.Errorf("cloudflare responded %s and the body was not JSON: %w", resp.Status, err)
	}
	if !envelope.Success {
		messages := make([]string, 0, len(envelope.Errors))
		for _, e := range envelope.Errors {
			messages = append(messages, e.Message)
		}
		if len(messages) == 0 {
			messages = append(messages, resp.Status)
		}
		return fmt.Errorf("cloudflare refused the request: %s", strings.Join(messages, "; "))
	}
	return json.Unmarshal(envelope.Result, out)
}
