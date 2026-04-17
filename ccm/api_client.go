// **********
// Terraform Provider - CCM: api-client
// **********
//   - Author:    shashidhar naraparaju at fortanix dot com
//   - Version:   0.1.0
//   - Date:      17/04/2026
//
// **********
package ccm

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"time"

	"github.com/hashicorp/go-retryablehttp"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"

	"golang.org/x/time/rate"
)

type apiClient struct {
	endpoint string
	acctID   string
	insecure bool
	timeout  int
	client   *RateLimitedClient
}

// RateLimitedClient wraps retryablehttp.Client with a token-bucket rate limiter.
type RateLimitedClient struct {
	client      *retryablehttp.Client
	rateLimiter *rate.Limiter
}

func startRefreshLoop(ctx context.Context, apiClient *RateLimitedClient, endpoint string) {
	ticker := time.NewTicker(55 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		url := fmt.Sprintf("%s/%s", endpoint, EndpointRefresh)
		tflog.Info(ctx, "CCM session refresh: sending POST", map[string]interface{}{"url": url})
		req, err := retryablehttp.NewRequest("POST", url, nil)
		if err != nil {
			tflog.Error(ctx, "CCM session refresh: new request failed", map[string]interface{}{"err": err.Error()})
			continue
		}
		req.Header.Set("X-CSRF-Header", "1")
		resp, err := apiClient.client.Do(req)
		if err != nil {
			tflog.Error(ctx, "CCM session refresh: request failed", map[string]interface{}{"err": err.Error()})
			continue
		}
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		tflog.Info(ctx, "CCM session refresh: completed", map[string]interface{}{"status": resp.StatusCode})
	}
}

func (c *RateLimitedClient) Do(req *retryablehttp.Request) (*http.Response, error) {
	if err := c.rateLimiter.Wait(context.Background()); err != nil {
		return nil, err
	}
	return c.client.Do(req)
}

func newRateLimitedClient(insecure bool, timeout int) *RateLimitedClient {
	jar, _ := cookiejar.New(nil)
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: insecure},
		Proxy:           http.ProxyFromEnvironment,
	}
	rl := rate.NewLimiter(rate.Every(1*time.Second), 5)
	c := &RateLimitedClient{
		client:      retryablehttp.NewClient(),
		rateLimiter: rl,
	}
	c.client.HTTPClient.Transport = tr
	c.client.HTTPClient.Timeout = time.Duration(timeout) * time.Second
	c.client.HTTPClient.Jar = jar
	c.client.Logger = nil
	return c
}

func NewAPIClient(ctx context.Context, endpoint, username, password, acctID string, insecure bool, timeout int) (*apiClient, error) {
	client := newRateLimitedClient(insecure, timeout)
	req, err := retryablehttp.NewRequest("POST", fmt.Sprintf("%s/%s", endpoint, EndpointAuth), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create auth request: %w", err)
	} else if len(username) > 0 && len(password) > 0 {
		req.SetBasicAuth(username, password)
	} else {
		return nil, fmt.Errorf("username/password must be provided for CCM authentication")
	}
	r, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("CCM authentication request failed: %w", err)
	}
	defer r.Body.Close()
	if r.StatusCode == 401 {
		return nil, fmt.Errorf("unauthorized: invalid CCM credentials")
	}
	if r.StatusCode < 200 || r.StatusCode > 299 {
		body, _ := io.ReadAll(r.Body)
		return nil, fmt.Errorf("CCM authentication failed with status %d: %s", r.StatusCode, string(body))
	}
	_, _ = io.ReadAll(r.Body)
	go startRefreshLoop(context.WithoutCancel(ctx), client, endpoint)
	req, err = retryablehttp.NewRequest(
		"POST",
		fmt.Sprintf("%s/%s/%s", endpoint, EndpointSelectAccount, acctID),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create select_account request: %w", err)
	}
	req.Header.Set("X-CSRF-Header", "1")
	r, err = client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("CCM select_account request failed: %w", err)
	}
	defer r.Body.Close()
	if r.StatusCode < 200 || r.StatusCode > 299 {
		body, _ := io.ReadAll(r.Body)
		return nil, fmt.Errorf("CCM select_account failed with status %d: %s", r.StatusCode, string(body))
	}
	_, _ = io.ReadAll(r.Body)
	return &apiClient{
		endpoint: endpoint,
		acctID:   acctID,
		insecure: insecure,
		timeout:  timeout,
		client:   client,
	}, nil
}

func (c *apiClient) APICallBody(method, url string, body interface{}) (map[string]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	reqBody, err := json.Marshal(body)
	if err != nil {
		return nil, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] Failed to marshal request body",
			Detail:   fmt.Sprintf("Body: %v, Error: %v", body, err),
		})
	}
	req, err := retryablehttp.NewRequest(method, fmt.Sprintf("%s/%s", c.endpoint, url), bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] Failed to create API request",
			Detail:   fmt.Sprintf("%s %s: %v", method, url, err),
		})
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Header", "1")
	r, err := c.client.Do(req)
	if err != nil {
		return nil, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] API request failed",
			Detail:   fmt.Sprintf("%s %s: %v", method, url, err),
		})
	}
	defer r.Body.Close()
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] Failed to read API response",
			Detail:   fmt.Sprintf("%s %s %d: %v", method, url, r.StatusCode, err),
		})
	}
	if r.StatusCode < 200 || r.StatusCode > 204 {
		return nil, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] API returned error",
			Detail:   fmt.Sprintf("%s %s %d: %s", method, url, r.StatusCode, string(bodyBytes)),
		})
	}
	resp := make(map[string]interface{})
	if len(bodyBytes) > 0 {
		if err := json.Unmarshal(bodyBytes, &resp); err != nil {
			resp["raw"] = string(bodyBytes)
		}
	}
	return resp, nil
}

func (c *apiClient) APICall(method, url string) (map[string]interface{}, int, diag.Diagnostics) {
	var diags diag.Diagnostics
	req, err := retryablehttp.NewRequest(method, fmt.Sprintf("%s/%s", c.endpoint, url), nil)
	if err != nil {
		return nil, 0, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] Failed to create API request",
			Detail:   fmt.Sprintf("%s %s: %v", method, url, err),
		})
	}
	req.Header.Set("X-CSRF-Header", "1")
	r, err := c.client.Do(req)
	if err != nil {
		return nil, 0, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] API request failed",
			Detail:   fmt.Sprintf("%s %s: %v", method, url, err),
		})
	}
	defer r.Body.Close()
	if method == "DELETE" {
		if r.StatusCode >= 200 && r.StatusCode <= 204 {
			return nil, r.StatusCode, nil
		}
		return nil, r.StatusCode, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] Delete request failed",
			Detail:   fmt.Sprintf("DELETE %s: status %d", url, r.StatusCode),
		})
	}
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, r.StatusCode, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] Failed to read API response",
			Detail:   fmt.Sprintf("%s %s %d: %v", method, url, r.StatusCode, err),
		})
	}
	if r.StatusCode < 200 || r.StatusCode > 204 {
		return nil, r.StatusCode, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] API returned error",
			Detail:   fmt.Sprintf("%s %s %d: %s", method, url, r.StatusCode, string(bodyBytes)),
		})
	}
	resp := make(map[string]interface{})
	if len(bodyBytes) > 0 {
		if err := json.Unmarshal(bodyBytes, &resp); err != nil {
			resp["raw"] = string(bodyBytes)
		}
	}
	return resp, r.StatusCode, nil
}

// APICallList performs an HTTP request and returns the response as a list.
func (c *apiClient) APICallList(method, url string) ([]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	req, err := retryablehttp.NewRequest(method, fmt.Sprintf("%s/%s", c.endpoint, url), nil)
	if err != nil {
		return nil, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] Failed to create API request",
			Detail:   fmt.Sprintf("%s %s: %v", method, url, err),
		})
	}
	req.Header.Set("X-CSRF-Header", "1")
	r, err := c.client.Do(req)
	if err != nil {
		return nil, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] API request failed",
			Detail:   fmt.Sprintf("%s %s: %v", method, url, err),
		})
	}
	defer r.Body.Close()
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] Failed to read API response",
			Detail:   fmt.Sprintf("%s %s %d: %v", method, url, r.StatusCode, err),
		})
	}
	if r.StatusCode < 200 || r.StatusCode > 204 {
		return nil, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] API returned error",
			Detail:   fmt.Sprintf("%s %s %d: %s", method, url, r.StatusCode, string(bodyBytes)),
		})
	}
	if len(bodyBytes) > 0 && bodyBytes[0] == '[' {
		var response []interface{}
		if err := json.Unmarshal(bodyBytes, &response); err != nil {
			return nil, append(diags, diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "[CCM SDK] Failed to unmarshal list response",
				Detail:   fmt.Sprintf("%s %s: %v", method, url, err),
			})
		}
		return response, nil
	}
	var wrapper map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &wrapper); err != nil {
		return nil, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] Failed to unmarshal list response",
			Detail:   fmt.Sprintf("%s %s: %v", method, url, err),
		})
	}
	items, ok := wrapper["items"].([]interface{})
	if !ok {
		return nil, append(diags, diag.Diagnostic{
			Severity: diag.Error,
			Summary:  "[CCM SDK] Unexpected list response format",
			Detail:   fmt.Sprintf("%s %s: response does not contain 'items' array", method, url),
		})
	}
	return items, nil
}
