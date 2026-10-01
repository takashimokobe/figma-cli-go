package figma

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/takashimokobe/figma-cli-go/internal/utils"
)

const (
	userAgent      = "fig/1.0"
	defaultTimeout = 30 * time.Second
	maxRetries     = 3
	baseDelay      = 1 * time.Second
)

var apiBaseURL = "https://api.figma.com/v1"

type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("API error (status: %d)", e.Status)
	}
	return fmt.Sprintf("API error: %s (status: %d)", e.Message, e.Status)
}

func apiErrorFromBody(status int, body []byte) error {
	var errResp ErrorResponse
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Err != "" {
		return &APIError{Status: status, Message: errResp.Err}
	}
	msg := strings.TrimSpace(string(body))
	if len(msg) > 200 {
		msg = msg[:200] + "..."
	}
	return &APIError{Status: status, Message: msg}
}

type Client struct {
	apiKey     string
	httpClient *http.Client
	ctx        context.Context
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		ctx:    context.Background(),
		httpClient: &http.Client{
			Timeout: defaultTimeout,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				MaxIdleConnsPerHost: 2,
				IdleConnTimeout:     30 * time.Second,
			},
		},
	}
}

func (c *Client) WithContext(ctx context.Context) *Client {
	if ctx == nil {
		ctx = context.Background()
	}
	clone := *c
	clone.ctx = ctx
	return &clone
}

func (c *Client) context() context.Context {
	if c.ctx == nil {
		return context.Background()
	}
	return c.ctx
}

func queryString(params map[string]string) string {
	if len(params) == 0 {
		return ""
	}
	values := url.Values{}
	for k, v := range params {
		values.Add(k, v)
	}
	return "?" + values.Encode()
}

func (c *Client) doRequest(method, endpoint string, body interface{}) ([]byte, error) {
	return c.doRequestWithRetry(method, endpoint, body, 0)
}

func (c *Client) doRequestWithRetry(method, endpoint string, body interface{}, attempt int) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequestWithContext(c.context(), method, apiBaseURL+endpoint, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("X-Figma-Token", c.apiKey)
	req.Header.Set("User-Agent", userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	utils.Debug("Making %s request to %s%s (attempt %d)", method, apiBaseURL, endpoint, attempt+1)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		utils.Debug("Request failed: %v", err)
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	utils.Debug("Response status: %d", resp.StatusCode)

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Handle rate limiting (429 Too Many Requests) with retry
	if resp.StatusCode == 429 {
		if attempt < maxRetries {
			retryAfter := resp.Header.Get("Retry-After")
			var delay time.Duration
			if retryAfter != "" {
				// Parse Retry-After header (can be seconds as string or HTTP date)
				if seconds, err := time.ParseDuration(retryAfter + "s"); err == nil {
					delay = seconds
				} else {
					// If parsing fails, use exponential backoff
					delay = baseDelay * time.Duration(1<<uint(attempt))
				}
			} else {
				// Exponential backoff: 1s, 2s, 4s
				delay = baseDelay * time.Duration(1<<uint(attempt))
			}
			utils.Debug("Rate limited (429), retrying after %v (attempt %d/%d)", delay, attempt+1, maxRetries)
			if err := sleepContext(c.context(), delay); err != nil {
				return nil, err
			}
			return c.doRequestWithRetry(method, endpoint, body, attempt+1)
		}
		// Max retries reached
		retryAfter := resp.Header.Get("Retry-After")
		if retryAfter != "" {
			return nil, &APIError{Status: 429, Message: fmt.Sprintf("rate limited: retry after %s seconds", retryAfter)}
		}
		return nil, &APIError{Status: 429, Message: "rate limited: too many requests"}
	}

	if resp.StatusCode >= 500 && resp.StatusCode < 600 {
		if attempt < maxRetries {
			delay := baseDelay * time.Duration(1<<uint(attempt))
			utils.Debug("Server error (%d), retrying after %v (attempt %d/%d)", resp.StatusCode, delay, attempt+1, maxRetries)
			if err := sleepContext(c.context(), delay); err != nil {
				return nil, err
			}
			return c.doRequestWithRetry(method, endpoint, body, attempt+1)
		}
		return nil, apiErrorFromBody(resp.StatusCode, respBody)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, apiErrorFromBody(resp.StatusCode, respBody)
	}

	return respBody, nil
}

func sleepContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// GetFile retrieves full file content
func (c *Client) GetFile(fileKey string, params map[string]string) (*FileResponse, error) {
	endpoint := "/files/" + fileKey + queryString(params)

	data, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var file FileResponse
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("failed to unmarshal file response: %w", err)
	}

	return &file, nil
}

// GetFileMeta retrieves file metadata only
func (c *Client) GetFileMeta(fileKey string) (*FileMetaResponse, error) {
	endpoint := "/files/" + fileKey + "/meta"

	data, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var meta FileMetaResponse
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, fmt.Errorf("failed to unmarshal file meta response: %w", err)
	}

	return &meta, nil
}

// GetNodes retrieves specific nodes from a file
func (c *Client) GetNodes(fileKey string, nodeIDs []string, params map[string]string) (*NodesResponse, error) {
	q := map[string]string{"ids": strings.Join(nodeIDs, ",")}
	for k, v := range params {
		q[k] = v
	}
	endpoint := "/files/" + fileKey + "/nodes" + queryString(q)

	data, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var nodes NodesResponse
	if err := json.Unmarshal(data, &nodes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal nodes response: %w", err)
	}

	return &nodes, nil
}

// GetImages exports images from nodes
func (c *Client) GetImages(fileKey string, nodeIDs []string, params map[string]string) (*ImageResponse, error) {
	q := map[string]string{"ids": strings.Join(nodeIDs, ",")}
	for k, v := range params {
		q[k] = v
	}
	endpoint := "/images/" + fileKey + queryString(q)

	data, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var images ImageResponse
	if err := json.Unmarshal(data, &images); err != nil {
		return nil, fmt.Errorf("failed to unmarshal images response: %w", err)
	}

	return &images, nil
}

// ListComments retrieves all comments on a file
func (c *Client) ListComments(fileKey string, asMD bool) (*CommentsResponse, error) {
	endpoint := "/files/" + fileKey + "/comments"
	if asMD {
		endpoint += "?as_md=true"
	}

	data, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var comments CommentsResponse
	if err := json.Unmarshal(data, &comments); err != nil {
		return nil, fmt.Errorf("failed to unmarshal comments response: %w", err)
	}

	return &comments, nil
}

// CreateComment adds a new comment to a file
func (c *Client) CreateComment(fileKey string, req *CreateCommentRequest) (*CreateCommentResponse, error) {
	endpoint := "/files/" + fileKey + "/comments"

	data, err := c.doRequest("POST", endpoint, req)
	if err != nil {
		return nil, err
	}

	var comment CreateCommentResponse
	if err := json.Unmarshal(data, &comment); err != nil {
		return nil, fmt.Errorf("failed to unmarshal create comment response: %w", err)
	}

	return &comment, nil
}

// DeleteComment removes a comment
func (c *Client) DeleteComment(fileKey, commentID string) error {
	endpoint := "/files/" + fileKey + "/comments/" + commentID

	_, err := c.doRequest("DELETE", endpoint, nil)
	return err
}

// GetTeamProjects lists all projects in a team
func (c *Client) GetTeamProjects(teamID string) (*ProjectsResponse, error) {
	endpoint := "/teams/" + teamID + "/projects"

	data, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var projects ProjectsResponse
	if err := json.Unmarshal(data, &projects); err != nil {
		return nil, fmt.Errorf("failed to unmarshal projects response: %w", err)
	}

	return &projects, nil
}

// GetProjectFiles lists all files in a project
func (c *Client) GetProjectFiles(projectID string, branchData bool) (*ProjectFilesResponse, error) {
	endpoint := "/projects/" + projectID + "/files"
	if branchData {
		endpoint += "?branch_data=true"
	}

	data, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var files ProjectFilesResponse
	if err := json.Unmarshal(data, &files); err != nil {
		return nil, fmt.Errorf("failed to unmarshal project files response: %w", err)
	}

	return &files, nil
}

// GetMe retrieves current user information
func (c *Client) GetMe() (*User, error) {
	endpoint := "/me"

	data, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user response: %w", err)
	}

	return &user, nil
}

// GetLocalVariables retrieves local variables from a file
func (c *Client) GetLocalVariables(fileKey string) (*VariablesResponse, error) {
	endpoint := "/files/" + fileKey + "/variables/local"

	data, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var vars VariablesResponse
	if err := json.Unmarshal(data, &vars); err != nil {
		return nil, fmt.Errorf("failed to unmarshal variables response: %w", err)
	}

	return &vars, nil
}

// GetPublishedVariables retrieves published variables from a file
func (c *Client) GetPublishedVariables(fileKey string) (*VariablesResponse, error) {
	endpoint := "/files/" + fileKey + "/variables/published"

	data, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var vars VariablesResponse
	if err := json.Unmarshal(data, &vars); err != nil {
		return nil, fmt.Errorf("failed to unmarshal variables response: %w", err)
	}

	return &vars, nil
}

func (c *Client) GetLibraryAnalyticsActions(kind, libraryFileKey string, params map[string]string) (*LibraryAnalyticsActionsResponse, error) {
	endpoint := "/analytics/libraries/" + libraryFileKey + "/" + kind + "/actions" + queryString(params)

	data, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var analytics LibraryAnalyticsActionsResponse
	if err := json.Unmarshal(data, &analytics); err != nil {
		return nil, fmt.Errorf("failed to unmarshal analytics response: %w", err)
	}

	return &analytics, nil
}

func (c *Client) GetLibraryAnalyticsUsages(kind, libraryFileKey string, params map[string]string) (*LibraryAnalyticsUsagesResponse, error) {
	endpoint := "/analytics/libraries/" + libraryFileKey + "/" + kind + "/usages" + queryString(params)

	data, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var analytics LibraryAnalyticsUsagesResponse
	if err := json.Unmarshal(data, &analytics); err != nil {
		return nil, fmt.Errorf("failed to unmarshal analytics response: %w", err)
	}

	return &analytics, nil
}

// GetFileVersions retrieves version history for a file
func (c *Client) GetFileVersions(fileKey string) (*VersionsResponse, error) {
	endpoint := "/files/" + fileKey + "/versions"

	data, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var versions VersionsResponse
	if err := json.Unmarshal(data, &versions); err != nil {
		return nil, fmt.Errorf("failed to unmarshal versions response: %w", err)
	}

	return &versions, nil
}
