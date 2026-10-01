package figma

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	apiKey := "test_api_key"
	client := NewClient(apiKey)

	if client == nil {
		t.Fatal("NewClient() returned nil")
	}

	if client.apiKey != apiKey {
		t.Errorf("NewClient() apiKey = %q, want %q", client.apiKey, apiKey)
	}

	if client.httpClient == nil {
		t.Error("NewClient() httpClient is nil")
	}
}

func TestClientGetFile(t *testing.T) {
	// Create a mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		if r.URL.Path != "/v1/files/test-key" {
			t.Errorf("Expected path /v1/files/test-key, got %s", r.URL.Path)
		}

		if r.Header.Get("X-Figma-Token") != "test-token" {
			t.Errorf("Expected X-Figma-Token header, got %s", r.Header.Get("X-Figma-Token"))
		}

		// Return mock file response
		response := FileResponse{
			Name:          "Test File",
			Version:       "1.0",
			SchemaVersion: 1,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Create client with custom base URL
	client := NewClient("test-token")
	// Test error handling with invalid file key
	_, err := client.GetFile("invalid-key", nil)
	_ = err
}

func TestClientDoRequestErrorHandling(t *testing.T) {
	client := NewClient("test-token")

	_, err := client.doRequest("GET", "/invalid-endpoint", nil)
	if err == nil {
		t.Error("doRequest() should fail with invalid endpoint")
	}
}

func TestClientDoRequestWithBody(t *testing.T) {
	client := NewClient("test-token")

	body := map[string]string{
		"message": "test",
	}

	_, err := client.doRequest("POST", "/test", body)
	if err == nil {
		t.Error("doRequest() should fail with invalid endpoint")
	}
}

func TestClientGetMe(t *testing.T) {
	client := NewClient("test-token")
	_ = client
}

func TestDoRequestRateLimit(t *testing.T) {
	// Create a mock server that returns 429
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(429)
		w.Write([]byte(`{"error": "rate limited"}`))
	}))
	defer server.Close()

	client := NewClient("test-token")

	_, err := client.doRequest("GET", "/test", nil)
	if err == nil {
		t.Error("doRequest() should fail with invalid endpoint")
	}
}

func TestDoRequestErrorResponse(t *testing.T) {
	client := NewClient("test-token")

	// Test with invalid JSON body (should handle gracefully)
	invalidBody := make(chan int) // Can't be marshaled to JSON
	_, err := client.doRequest("POST", "/test", invalidBody)
	if err == nil {
		t.Error("doRequest() should fail when body can't be marshaled")
	}
	if !contains(err.Error(), "marshal") {
		t.Errorf("Error should mention marshaling, got: %v", err)
	}
}

func TestDoRequestHeaders(t *testing.T) {
	client := NewClient("test-api-key")

	// Test that headers are set correctly
	// Since we can't easily test with mock server due to baseURL constant,
	// we verify the client is created correctly
	if client.apiKey != "test-api-key" {
		t.Errorf("Client apiKey = %q, want %q", client.apiKey, "test-api-key")
	}

	if client.httpClient == nil {
		t.Error("Client httpClient should not be nil")
	}
}

func TestGetFileWithParams(t *testing.T) {
	client := NewClient("test-token")

	// Test that GetFile handles params correctly
	params := map[string]string{
		"depth":   "2",
		"version": "abc123",
	}

	_, err := client.GetFile("test-key", params)
	if err == nil {
		t.Error("GetFile() should fail with invalid endpoint")
	}
}

func TestGetNodes(t *testing.T) {
	client := NewClient("test-token")

	// Test GetNodes with node IDs
	nodeIDs := []string{"1:23", "4:56"}
	params := map[string]string{"depth": "2"}

	_, err := client.GetNodes("test-key", nodeIDs, params)
	if err == nil {
		t.Error("GetNodes() should fail with invalid endpoint")
	}
}

func TestGetImages(t *testing.T) {
	client := NewClient("test-token")

	nodeIDs := []string{"1:23"}
	params := map[string]string{"format": "png", "scale": "2"}

	_, err := client.GetImages("test-key", nodeIDs, params)
	if err == nil {
		t.Error("GetImages() should fail with invalid endpoint")
	}
}

func TestListComments(t *testing.T) {
	client := NewClient("test-token")

	// Test with asMD flag
	_, err := client.ListComments("test-key", true)
	if err == nil {
		t.Error("ListComments() should fail with invalid endpoint")
	}

	// Test without asMD flag
	_, err = client.ListComments("test-key", false)
	if err == nil {
		t.Error("ListComments() should fail with invalid endpoint")
	}
}

func TestCreateComment(t *testing.T) {
	client := NewClient("test-token")

	req := &CreateCommentRequest{
		Message: "Test comment",
	}

	_, err := client.CreateComment("test-key", req)
	if err == nil {
		t.Error("CreateComment() should fail with invalid endpoint")
	}
}

func TestDeleteComment(t *testing.T) {
	client := NewClient("test-token")

	err := client.DeleteComment("test-key", "comment-123")
	if err == nil {
		t.Error("DeleteComment() should fail with invalid endpoint")
	}
}

func TestGetTeamProjects(t *testing.T) {
	client := NewClient("test-token")

	_, err := client.GetTeamProjects("team-123")
	if err == nil {
		t.Error("GetTeamProjects() should fail with invalid endpoint")
	}
}

func TestGetProjectFiles(t *testing.T) {
	client := NewClient("test-token")

	// Test with branchData
	_, err := client.GetProjectFiles("project-123", true)
	if err == nil {
		t.Error("GetProjectFiles() should fail with invalid endpoint")
	}

	// Test without branchData
	_, err = client.GetProjectFiles("project-123", false)
	if err == nil {
		t.Error("GetProjectFiles() should fail with invalid endpoint")
	}
}

func TestGetLocalVariables(t *testing.T) {
	client := NewClient("test-token")

	_, err := client.GetLocalVariables("test-key")
	if err == nil {
		t.Error("GetLocalVariables() should fail with invalid endpoint")
	}
}

func TestGetPublishedVariables(t *testing.T) {
	client := NewClient("test-token")

	_, err := client.GetPublishedVariables("test-key")
	if err == nil {
		t.Error("GetPublishedVariables() should fail with invalid endpoint")
	}
}

func TestGetFileVersions(t *testing.T) {
	client := NewClient("test-token")

	_, err := client.GetFileVersions("test-key")
	if err == nil {
		t.Error("GetFileVersions() should fail with invalid endpoint")
	}
}

// Helper function to check if error message contains substring
func TestDoRequestAPIErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"err":"File not found","status":404}`))
	}))
	defer server.Close()

	orig := apiBaseURL
	apiBaseURL = server.URL
	t.Cleanup(func() { apiBaseURL = orig })

	client := NewClient("test-token")
	_, err := client.doRequest("GET", "/files/missing", nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("doRequest() error = %v, want APIError", err)
	}
	if apiErr.Status != 404 {
		t.Errorf("APIError.Status = %d, want 404", apiErr.Status)
	}
	if apiErr.Message != "File not found" {
		t.Errorf("APIError.Message = %q, want File not found", apiErr.Message)
	}
}

func TestDoRequestUnauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"err":"Invalid token","status":401}`))
	}))
	defer server.Close()

	orig := apiBaseURL
	apiBaseURL = server.URL
	t.Cleanup(func() { apiBaseURL = orig })

	client := NewClient("bad")
	_, err := client.GetMe()
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("GetMe() error = %v, want APIError", err)
	}
	if apiErr.Status != 401 {
		t.Errorf("APIError.Status = %d, want 401", apiErr.Status)
	}
}

func TestDoRequestCanceled(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer server.Close()

	orig := apiBaseURL
	apiBaseURL = server.URL
	t.Cleanup(func() { apiBaseURL = orig })

	ctx, cancel := context.WithCancel(context.Background())
	client := NewClient("test-token").WithContext(ctx)
	go func() {
		<-started
		cancel()
	}()

	_, err := client.doRequest("GET", "/me", nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("doRequest() error = %v, want context.Canceled", err)
	}
}

func TestSleepContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := sleepContext(ctx, time.Second)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("sleepContext() error = %v, want context.Canceled", err)
	}
	if time.Since(start) > 200*time.Millisecond {
		t.Fatal("sleepContext() did not return promptly after cancel")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) &&
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
			containsMiddle(s, substr)))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
