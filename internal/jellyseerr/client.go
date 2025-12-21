package jellyseerr

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"sonarr-sabnzbd-cli/internal/models"
)

// Client represents a Jellyseerr API client
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// NewClient creates a new Jellyseerr client
func NewClient(config models.JellyseerrConfig) *Client {
	return &Client{
		BaseURL: fmt.Sprintf("http://%s:%d", config.Host, config.Port),
		APIKey:  config.APIKey,
		HTTPClient: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// makeRequest performs an HTTP request to the Jellyseerr API
func (c *Client) makeRequest(method, endpoint string, body interface{}) ([]byte, error) {
	url := fmt.Sprintf("%s%s", c.BaseURL, endpoint)

	var req *http.Request
	var err error

	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		req, err = http.NewRequest(method, url, bytes.NewBuffer(jsonData))
	} else {
		req, err = http.NewRequest(method, url, nil)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("X-Api-Key", c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(responseBody))
	}

	return responseBody, nil
}

// GetRequests retrieves all media requests
func (c *Client) GetRequests(take int, skip int, status string) (*models.JellyseerrRequestsResponse, error) {
	endpoint := fmt.Sprintf("/api/v1/request?take=%d&skip=%d", take, skip)
	if status != "" {
		// Status filter values from API: all, approved, available, pending, processing, unavailable, failed, deleted, completed
		endpoint += "&filter=" + status
	}

	data, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var response models.JellyseerrRequestsResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}

// GetRequestByID retrieves a specific request by ID
func (c *Client) GetRequestByID(requestID int) (*models.JellyseerrRequest, error) {
	endpoint := fmt.Sprintf("/api/v1/request/%d", requestID)

	data, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var request models.JellyseerrRequest
	if err := json.Unmarshal(data, &request); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &request, nil
}

// ApproveRequest approves a media request
func (c *Client) ApproveRequest(requestID int) (*models.JellyseerrRequest, error) {
	endpoint := fmt.Sprintf("/api/v1/request/%d/approve", requestID)

	data, err := c.makeRequest("POST", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var request models.JellyseerrRequest
	if err := json.Unmarshal(data, &request); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &request, nil
}

// DeclineRequest declines a media request
func (c *Client) DeclineRequest(requestID int) (*models.JellyseerrRequest, error) {
	endpoint := fmt.Sprintf("/api/v1/request/%d/decline", requestID)

	data, err := c.makeRequest("POST", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var request models.JellyseerrRequest
	if err := json.Unmarshal(data, &request); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &request, nil
}

// CreateRequest creates a new media request
func (c *Client) CreateRequest(createReq models.JellyseerrCreateRequest) (*models.JellyseerrRequest, error) {
	endpoint := "/api/v1/request"

	data, err := c.makeRequest("POST", endpoint, createReq)
	if err != nil {
		return nil, err
	}

	var request models.JellyseerrRequest
	if err := json.Unmarshal(data, &request); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &request, nil
}

// SearchMedia searches for movies and TV shows
func (c *Client) SearchMedia(query string, page int) ([]models.JellyseerrSearchResult, error) {
	// Use PathEscape instead of QueryEscape because the API requires
	// percent-encoding (%20) instead of plus signs (+) for spaces
	endpoint := fmt.Sprintf("/api/v1/search?query=%s&page=%d",
		url.PathEscape(query), page)

	data, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var response struct {
		Page         int                              `json:"page"`
		TotalPages   int                              `json:"totalPages"`
		TotalResults int                              `json:"totalResults"`
		Results      []models.JellyseerrSearchResult `json:"results"`
	}

	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return response.Results, nil
}

// GetStatus gets the system status
func (c *Client) GetStatus() (map[string]interface{}, error) {
	endpoint := "/api/v1/status"

	data, err := c.makeRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var status map[string]interface{}
	if err := json.Unmarshal(data, &status); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return status, nil
}
