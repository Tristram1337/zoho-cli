package zoho

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"zoho-cli/internal/config"
	"zoho-cli/internal/logging"
)

const (
	maxRetries    = 3
	retryBaseWait = 2 * time.Second
)

// Client is the Zoho Projects API client with rate limiting & token tracking.
type Client struct {
	cfg     *config.Config
	http    *http.Client
	limiter *RateLimiter
}

// NewClient creates a new Zoho API client.
func NewClient(cfg *config.Config) *Client {
	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
		// Zoho limit: 100 requests per 2 minutes
		limiter: NewRateLimiter(95, 2*time.Minute), // 95 to leave margin
	}
}

// EnsureToken refreshes the access token if it is expired or missing.
func (c *Client) EnsureToken() error {
	if c.cfg.TokenValid() {
		return nil
	}
	logging.Info("Access token expired/missing, refreshing...")
	return c.RefreshAccessToken()
}

// RefreshAccessToken gets a new access token using the refresh token.
func (c *Client) RefreshAccessToken() error {
	data := url.Values{
		"client_id":     {c.cfg.ClientID},
		"client_secret": {c.cfg.ClientSecret},
		"grant_type":    {"refresh_token"},
		"refresh_token": {c.cfg.RefreshToken},
	}

	logging.Infof("POST %s/oauth/v2/token", c.cfg.AuthBase)
	resp, err := c.http.PostForm(c.cfg.AuthBase+"/oauth/v2/token", data)
	if err != nil {
		logging.Errorf("Token refresh HTTP error: %v", err)
		return fmt.Errorf("token refresh failed: %w", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("token response parse failed: %w", err)
	}

	if errMsg, ok := result["error"]; ok {
		return fmt.Errorf("token refresh error: %v", errMsg)
	}

	token, ok := result["access_token"].(string)
	if !ok {
		return fmt.Errorf("no access_token in response")
	}

	c.cfg.AccessToken = token

	// Parse expires_in (typically 3600 seconds)
	if expiresIn, ok := result["expires_in"].(float64); ok {
		c.cfg.TokenExpiry = time.Now().Add(time.Duration(expiresIn) * time.Second)
	} else {
		// Default to 55 minutes if not provided
		c.cfg.TokenExpiry = time.Now().Add(55 * time.Minute)
	}

	logging.Infof("Token refreshed, expires at %s", c.cfg.TokenExpiry.Format(time.RFC3339))
	return c.cfg.Save()
}

// doRequest makes an authenticated API request with rate limiting, token
// pre-check, auto-refresh on 401, and retry with back-off.
func (c *Client) doRequest(method, path string, body interface{}) (map[string]interface{}, error) {
	if err := c.EnsureToken(); err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			wait := retryBaseWait * time.Duration(attempt)
			logging.Infof("Retry %d/%d after %s", attempt, maxRetries, wait)
			time.Sleep(wait)
		}

		c.limiter.Wait()
		result, statusCode, err := c.doRequestOnce(method, path, body)
		if err == nil {
			return result, nil
		}
		lastErr = err

		logging.Errorf("Request %s %s attempt %d: %v", method, path, attempt, err)

		switch {
		case statusCode == 401:
			if refreshErr := c.RefreshAccessToken(); refreshErr != nil {
				return nil, fmt.Errorf("token refresh failed after 401: %w", refreshErr)
			}
			continue
		case statusCode == 429:
			// Rate limited - wait longer
			time.Sleep(30 * time.Second)
			continue
		case statusCode >= 500:
			continue // server error, retry
		default:
			return nil, err // client error, don't retry
		}
	}
	return nil, fmt.Errorf("after %d retries: %w", maxRetries, lastErr)
}

// doRequestOnce executes a single HTTP request, returning parsed JSON, status
// code, and error.
func (c *Client) doRequestOnce(method, path string, body interface{}) (map[string]interface{}, int, error) {
	apiURL := c.cfg.APIBase + path

	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reqBody = bytes.NewReader(jsonData)
		logging.Debugf("Request body: %s", string(jsonData))
	}

	req, err := http.NewRequest(method, apiURL, reqBody)
	if err != nil {
		return nil, 0, err
	}

	req.Header.Set("Authorization", "Zoho-oauthtoken "+c.cfg.AccessToken)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	logging.Infof("%s %s", method, apiURL)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	logging.Debugf("Response %d: %s", resp.StatusCode, truncateLog(string(respBody), 500))

	if resp.StatusCode >= 400 {
		return nil, resp.StatusCode, fmt.Errorf("API error %d: %s", resp.StatusCode, truncateLog(string(respBody), 500))
	}

	// Parse response - handle both object and array top-levels
	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		var arr []interface{}
		if err2 := json.Unmarshal(respBody, &arr); err2 == nil {
			return map[string]interface{}{"items": arr}, resp.StatusCode, nil
		}
		return nil, resp.StatusCode, fmt.Errorf("response parse error: %w (body: %s)", err, truncateLog(string(respBody), 200))
	}

	return result, resp.StatusCode, nil
}

// doRequestRaw returns raw bytes (for array responses like portals).
func (c *Client) doRequestRaw(method, path string) ([]byte, int, error) {
	if err := c.EnsureToken(); err != nil {
		return nil, 0, err
	}

	c.limiter.Wait()
	apiURL := c.cfg.APIBase + path

	req, err := http.NewRequest(method, apiURL, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Zoho-oauthtoken "+c.cfg.AccessToken)

	logging.Infof("%s %s (raw)", method, apiURL)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}

	if resp.StatusCode == 401 {
		if refreshErr := c.RefreshAccessToken(); refreshErr != nil {
			return nil, 401, fmt.Errorf("401 + refresh failed: %w", refreshErr)
		}
		// Retry once after refresh
		c.limiter.Wait()
		req2, _ := http.NewRequest(method, apiURL, nil)
		req2.Header.Set("Authorization", "Zoho-oauthtoken "+c.cfg.AccessToken)
		resp2, err := c.http.Do(req2)
		if err != nil {
			return nil, 0, err
		}
		defer resp2.Body.Close()
		body, err = io.ReadAll(resp2.Body)
		return body, resp2.StatusCode, err
	}

	if resp.StatusCode >= 400 {
		return nil, resp.StatusCode, fmt.Errorf("API error %d: %s", resp.StatusCode, truncateLog(string(body), 200))
	}

	return body, resp.StatusCode, nil
}

// TestRequest is a convenience wrapper exposing doRequestOnce for debugging.
func (c *Client) TestRequest(method, path string) (map[string]interface{}, int, error) {
	return c.doRequestOnce(method, path, nil)
}

// ──────────────────────────── Public API ────────────────────────────────────

// GetPortals returns list of portals.
func (c *Client) GetPortals() ([]map[string]interface{}, error) {
	body, _, err := c.doRequestRaw("GET", "/api/v3/portals")
	if err != nil {
		return nil, err
	}

	var portals []map[string]interface{}
	if err := json.Unmarshal(body, &portals); err != nil {
		// Some responses wrap in an object
		var wrapper map[string]interface{}
		if err2 := json.Unmarshal(body, &wrapper); err2 == nil {
			if p, ok := wrapper["portals"].([]interface{}); ok {
				return toMapSlice(p), nil
			}
		}
		return nil, fmt.Errorf("unexpected portals response: %w", err)
	}
	return portals, nil
}

// GetProjects returns list of projects in the portal.
func (c *Client) GetProjects() ([]map[string]interface{}, error) {
	result, err := c.doRequest("GET", fmt.Sprintf("/api/v3/portal/%s/projects", c.cfg.PortalID), nil)
	if err != nil {
		return nil, err
	}
	return extractList(result, "projects")
}

// GetTasklists returns tasklists for a project.
func (c *Client) GetTasklists(projectID string) ([]map[string]interface{}, error) {
	result, err := c.doRequest("GET", fmt.Sprintf("/api/v3/portal/%s/projects/%s/tasklists", c.cfg.PortalID, projectID), nil)
	if err != nil {
		return nil, err
	}
	return extractList(result, "tasklists")
}

// GetUsers returns users in a project.
func (c *Client) GetUsers(projectID string) ([]map[string]interface{}, error) {
	result, err := c.doRequest("GET", fmt.Sprintf("/api/v3/portal/%s/projects/%s/users", c.cfg.PortalID, projectID), nil)
	if err != nil {
		return nil, err
	}
	return extractList(result, "users")
}

// CreateTask creates a task in Zoho Projects.
func (c *Client) CreateTask(projectID string, data map[string]string) (map[string]interface{}, error) {
	payload := buildPayload(data, "project_id", "tasklist_id")
	path := fmt.Sprintf("/api/v3/portal/%s/projects/%s/tasks", c.cfg.PortalID, projectID)
	if tlID := data["tasklist_id"]; tlID != "" {
		path = fmt.Sprintf("/api/v3/portal/%s/projects/%s/tasklists/%s/tasks", c.cfg.PortalID, projectID, tlID)
	}
	return c.doRequest("POST", path, payload)
}

// CreateIssue creates a bug/issue via V2 REST API (V3 /bugs POST is unsupported).
func (c *Client) CreateIssue(projectID string, data map[string]string) (map[string]interface{}, error) {
	return c.doRequestForm("POST",
		fmt.Sprintf("/restapi/portal/%s/projects/%s/bugs/", c.cfg.PortalID, projectID),
		buildFormValues(data, "project_id"))
}

// CreateMilestone creates a milestone in Zoho Projects.
func (c *Client) CreateMilestone(projectID string, data map[string]string) (map[string]interface{}, error) {
	payload := buildPayload(data, "project_id")
	return c.doRequest("POST", fmt.Sprintf("/api/v3/portal/%s/projects/%s/milestones", c.cfg.PortalID, projectID), payload)
}

// Push sends a staged item to Zoho based on its entity type.
func (c *Client) Push(entity string, fields map[string]string) (zohoID string, zohoKey string, err error) {
	projectID := fields["project_id"]
	if projectID == "" {
		return "", "", fmt.Errorf("missing project_id")
	}

	var result map[string]interface{}
	switch entity {
	case "task":
		result, err = c.CreateTask(projectID, fields)
	case "issue":
		result, err = c.CreateIssue(projectID, fields)
	case "milestone":
		result, err = c.CreateMilestone(projectID, fields)
	default:
		return "", "", fmt.Errorf("unknown entity type: %s", entity)
	}
	if err != nil {
		return "", "", err
	}

	zohoID = extractString(result, "id")
	zohoKey = extractString(result, "key")

	// Some responses nest under "tasks", "bugs", etc.
	for _, key := range []string{"tasks", "bugs", "milestones"} {
		if items, ok := result[key].([]interface{}); ok && len(items) > 0 {
			if item, ok := items[0].(map[string]interface{}); ok {
				if zohoID == "" {
					zohoID = extractString(item, "id")
				}
				if zohoKey == "" {
					zohoKey = extractString(item, "key")
				}
			}
		}
	}

	logging.Infof("Pushed %s: id=%s key=%s", entity, zohoID, zohoKey)
	return zohoID, zohoKey, nil
}

// FetchAPIOptions fetches options for a select field from the API.
func (c *Client) FetchAPIOptions(source, dependsOnValue string) ([]map[string]interface{}, error) {
	switch source {
	case "projects":
		return c.GetProjects()
	case "tasklists":
		if dependsOnValue == "" {
			return nil, fmt.Errorf("tasklists requires project_id")
		}
		return c.GetTasklists(dependsOnValue)
	case "users":
		if dependsOnValue == "" {
			return nil, fmt.Errorf("users requires project_id")
		}
		return c.GetUsers(dependsOnValue)
	default:
		return nil, fmt.Errorf("unknown API source: %s", source)
	}
}

// ──────────────────────────── Helpers ───────────────────────────────────────

// doRequestForm makes a form-encoded POST (used by V2 REST API endpoints).
func (c *Client) doRequestForm(method, path string, values url.Values) (map[string]interface{}, error) {
	if err := c.EnsureToken(); err != nil {
		return nil, err
	}

	c.limiter.Wait()
	apiURL := c.cfg.APIBase + path

	req, err := http.NewRequest(method, apiURL, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Zoho-oauthtoken "+c.cfg.AccessToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	logging.Infof("%s %s (form)", method, apiURL)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == 401 {
		if refreshErr := c.RefreshAccessToken(); refreshErr != nil {
			return nil, fmt.Errorf("401 + refresh failed: %w", refreshErr)
		}
		// Retry once
		c.limiter.Wait()
		req2, _ := http.NewRequest(method, apiURL, strings.NewReader(values.Encode()))
		req2.Header.Set("Authorization", "Zoho-oauthtoken "+c.cfg.AccessToken)
		req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp2, err := c.http.Do(req2)
		if err != nil {
			return nil, err
		}
		defer resp2.Body.Close()
		respBody, _ = io.ReadAll(resp2.Body)
		resp = resp2
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, truncateLog(string(respBody), 500))
	}

	var result map[string]interface{}
	dec := json.NewDecoder(bytes.NewReader(respBody))
	dec.UseNumber()
	if err := dec.Decode(&result); err != nil {
		return nil, fmt.Errorf("response parse error: %w", err)
	}
	return result, nil
}

func extractList(result map[string]interface{}, key string) ([]map[string]interface{}, error) {
	// Try the expected key
	if items, ok := result[key].([]interface{}); ok {
		return toMapSlice(items), nil
	}
	// Try "items" (our wrapper for array responses)
	if items, ok := result["items"].([]interface{}); ok {
		return toMapSlice(items), nil
	}
	return nil, fmt.Errorf("unexpected %s response format", key)
}

func toMapSlice(items []interface{}) []map[string]interface{} {
	var out []map[string]interface{}
	for _, item := range items {
		if m, ok := item.(map[string]interface{}); ok {
			out = append(out, m)
		}
	}
	return out
}

func buildPayload(data map[string]string, skipKeys ...string) map[string]interface{} {
	skipSet := make(map[string]bool, len(skipKeys))
	for _, k := range skipKeys {
		skipSet[k] = true
	}
	payload := map[string]interface{}{}
	for k, v := range data {
		if skipSet[k] || v == "" {
			continue
		}
		payload[k] = v
	}
	return payload
}

func buildFormValues(data map[string]string, skipKeys ...string) url.Values {
	skipSet := make(map[string]bool, len(skipKeys))
	for _, k := range skipKeys {
		skipSet[k] = true
	}
	values := url.Values{}
	for k, v := range data {
		if skipSet[k] || v == "" {
			continue
		}
		values.Set(k, v)
	}
	return values
}

func extractString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		return fmt.Sprintf("%v", v)
	}
	return ""
}

func truncateLog(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
