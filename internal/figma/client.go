package figma

import (
	"bytes"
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
	baseURL        = "https://api.figma.com/v1"
	userAgent      = "fig/1.0"
	defaultTimeout = 30 * time.Second
	maxRetries     = 3
	baseDelay      = 1 * time.Second
)

type Client struct {
	apiKey     string
	httpClient *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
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

	req, err := http.NewRequest(method, baseURL+endpoint, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("X-Figma-Token", c.apiKey)
	req.Header.Set("User-Agent", userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	utils.Debug("Making %s request to %s%s (attempt %d)", method, baseURL, endpoint, attempt+1)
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
			time.Sleep(delay)
			return c.doRequestWithRetry(method, endpoint, body, attempt+1)
		}
		// Max retries reached
		retryAfter := resp.Header.Get("Retry-After")
		if retryAfter != "" {
			return nil, fmt.Errorf("rate limited: retry after %s seconds (max retries exceeded)", retryAfter)
		}
		return nil, fmt.Errorf("rate limited: too many requests (max retries exceeded)")
	}

	// Handle 5xx server errors with retry
	if resp.StatusCode >= 500 && resp.StatusCode < 600 {
		if attempt < maxRetries {
			// Exponential backoff: 1s, 2s, 4s
			delay := baseDelay * time.Duration(1<<uint(attempt))
			utils.Debug("Server error (%d), retrying after %v (attempt %d/%d)", resp.StatusCode, delay, attempt+1, maxRetries)
			time.Sleep(delay)
			return c.doRequestWithRetry(method, endpoint, body, attempt+1)
		}
		// Max retries reached, return error
		var errResp ErrorResponse
		if err := json.Unmarshal(respBody, &errResp); err == nil && errResp.Err != "" {
			return nil, fmt.Errorf("API error: %s (status: %d, max retries exceeded)", errResp.Err, resp.StatusCode)
		}
		errorMsg := strings.TrimSpace(string(respBody))
		if len(errorMsg) > 200 {
			errorMsg = errorMsg[:200] + "..."
		}
		return nil, fmt.Errorf("API error (status: %d, max retries exceeded): %s", resp.StatusCode, errorMsg)
	}

	// Handle other error status codes (4xx, etc.) - don't retry
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errResp ErrorResponse
		if err := json.Unmarshal(respBody, &errResp); err == nil && errResp.Err != "" {
			return nil, fmt.Errorf("API error: %s (status: %d)", errResp.Err, resp.StatusCode)
		}
		// Try to extract error message from response
		errorMsg := strings.TrimSpace(string(respBody))
		if len(errorMsg) > 200 {
			errorMsg = errorMsg[:200] + "..."
		}
		return nil, fmt.Errorf("API error (status: %d): %s", resp.StatusCode, errorMsg)
	}

	return respBody, nil
}

// GetFile retrieves full file content
func (c *Client) GetFile(fileKey string, params map[string]string) (*FileResponse, error) {
	endpoint := "/files/" + fileKey
	if len(params) > 0 {
		values := url.Values{}
		for k, v := range params {
			values.Add(k, v)
		}
		endpoint += "?" + values.Encode()
	}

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
	endpoint := "/files/" + fileKey + "/nodes"

	values := url.Values{}
	values.Add("ids", strings.Join(nodeIDs, ","))
	for k, v := range params {
		values.Add(k, v)
	}
	endpoint += "?" + values.Encode()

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
	endpoint := "/images/" + fileKey

	values := url.Values{}
	values.Add("ids", strings.Join(nodeIDs, ","))
	for k, v := range params {
		values.Add(k, v)
	}
	endpoint += "?" + values.Encode()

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

// UpdateVariables creates, updates, or deletes variables
func (c *Client) UpdateVariables(fileKey string, req *VariablesRequest) (*VariablesResponse, error) {
	endpoint := "/files/" + fileKey + "/variables"

	data, err := c.doRequest("POST", endpoint, req)
	if err != nil {
		return nil, err
	}

	var vars VariablesResponse
	if err := json.Unmarshal(data, &vars); err != nil {
		return nil, fmt.Errorf("failed to unmarshal variables response: %w", err)
	}

	return &vars, nil
}

// GetLibraryAnalyticsComponentActions retrieves component actions analytics
func (c *Client) GetLibraryAnalyticsComponentActions(libraryFileKey string, params map[string]string) (*LibraryAnalyticsActionsResponse, error) {
	endpoint := "/analytics/libraries/" + libraryFileKey + "/component/actions"

	if len(params) > 0 {
		values := url.Values{}
		for k, v := range params {
			values.Add(k, v)
		}
		endpoint += "?" + values.Encode()
	}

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

// GetLibraryAnalyticsComponentUsages retrieves component usages analytics
func (c *Client) GetLibraryAnalyticsComponentUsages(libraryFileKey string, params map[string]string) (*LibraryAnalyticsUsagesResponse, error) {
	endpoint := "/analytics/libraries/" + libraryFileKey + "/component/usages"

	if len(params) > 0 {
		values := url.Values{}
		for k, v := range params {
			values.Add(k, v)
		}
		endpoint += "?" + values.Encode()
	}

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

// GetLibraryAnalyticsStyleActions retrieves style actions analytics
func (c *Client) GetLibraryAnalyticsStyleActions(libraryFileKey string, params map[string]string) (*LibraryAnalyticsActionsResponse, error) {
	endpoint := "/analytics/libraries/" + libraryFileKey + "/style/actions"

	if len(params) > 0 {
		values := url.Values{}
		for k, v := range params {
			values.Add(k, v)
		}
		endpoint += "?" + values.Encode()
	}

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

// GetLibraryAnalyticsStyleUsages retrieves style usages analytics
func (c *Client) GetLibraryAnalyticsStyleUsages(libraryFileKey string, params map[string]string) (*LibraryAnalyticsUsagesResponse, error) {
	endpoint := "/analytics/libraries/" + libraryFileKey + "/style/usages"

	if len(params) > 0 {
		values := url.Values{}
		for k, v := range params {
			values.Add(k, v)
		}
		endpoint += "?" + values.Encode()
	}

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

// GetLibraryAnalyticsVariableActions retrieves variable actions analytics
func (c *Client) GetLibraryAnalyticsVariableActions(libraryFileKey string, params map[string]string) (*LibraryAnalyticsActionsResponse, error) {
	endpoint := "/analytics/libraries/" + libraryFileKey + "/variable/actions"

	if len(params) > 0 {
		values := url.Values{}
		for k, v := range params {
			values.Add(k, v)
		}
		endpoint += "?" + values.Encode()
	}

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

// GetLibraryAnalyticsVariableUsages retrieves variable usages analytics
func (c *Client) GetLibraryAnalyticsVariableUsages(libraryFileKey string, params map[string]string) (*LibraryAnalyticsUsagesResponse, error) {
	endpoint := "/analytics/libraries/" + libraryFileKey + "/variable/usages"

	if len(params) > 0 {
		values := url.Values{}
		for k, v := range params {
			values.Add(k, v)
		}
		endpoint += "?" + values.Encode()
	}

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
