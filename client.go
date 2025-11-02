package vectorlite

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Client represents a VectorLite API client
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// ClientOption is a function that configures a Client
type ClientOption func(*Client)

// WithHTTPClient sets a custom HTTP client
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// WithTimeout sets the HTTP client timeout
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		if c.httpClient == nil {
			c.httpClient = &http.Client{Timeout: timeout}
		} else {
			c.httpClient.Timeout = timeout
		}
	}
}

// NewClient creates a new VectorLite API client
// baseURL should be the base URL of the VectorLite server (e.g., "http://localhost:3001")
func NewClient(baseURL string, opts ...ClientOption) (*Client, error) {
	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}

	client := &Client{
		baseURL:    parsedURL.String(),
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}

	for _, opt := range opts {
		opt(client)
	}

	return client, nil
}

// doRequest performs an HTTP request and handles the response
func (c *Client) doRequest(method, path string, body interface{}, result interface{}) error {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, c.baseURL+path, reqBody)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if err := checkHTTPError(resp); err != nil {
		return err
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// HealthCheck checks the health status of the server
func (c *Client) HealthCheck() (*HealthResponse, error) {
	var result HealthResponse
	if err := c.doRequest("GET", "/health", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListCollections returns a list of all collection names
func (c *Client) ListCollections() (*ListCollectionsResponse, error) {
	var result ListCollectionsResponse
	if err := c.doRequest("GET", "/collections", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateCollection creates a new collection with the specified index type and similarity metric
func (c *Client) CreateCollection(req CreateCollectionRequest) (*CreateCollectionResponse, error) {
	var result CreateCollectionResponse
	if err := c.doRequest("POST", "/collections", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetCollectionInfo returns detailed information about a specific collection
func (c *Client) GetCollectionInfo(name string) (*CollectionInfoResponse, error) {
	var result CollectionInfoResponse
	path := fmt.Sprintf("/collections/%s", url.PathEscape(name))
	if err := c.doRequest("GET", path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteCollection deletes a collection and all its vectors
func (c *Client) DeleteCollection(name string) (*CreateCollectionResponse, error) {
	var result CreateCollectionResponse
	path := fmt.Sprintf("/collections/%s", url.PathEscape(name))
	if err := c.doRequest("DELETE", path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AddText adds text to a collection. The text is automatically converted to an embedding.
func (c *Client) AddText(collectionName string, req AddTextRequest) (*AddTextResponse, error) {
	var result AddTextResponse
	path := fmt.Sprintf("/collections/%s/text", url.PathEscape(collectionName))
	if err := c.doRequest("POST", path, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SearchText searches the collection for vectors similar to the query text.
func (c *Client) SearchText(collectionName string, req SearchTextRequest) (*SearchResponse, error) {
	var result SearchResponse
	path := fmt.Sprintf("/collections/%s/search/text", url.PathEscape(collectionName))
	if err := c.doRequest("POST", path, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetVector retrieves a specific vector from a collection by its ID
func (c *Client) GetVector(collectionName string, id int64) (*GetVectorResponse, error) {
	var result GetVectorResponse
	path := fmt.Sprintf("/collections/%s/vectors/%d", url.PathEscape(collectionName), id)
	if err := c.doRequest("GET", path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteVector deletes a specific vector from a collection by its ID
func (c *Client) DeleteVector(collectionName string, id int64) error {
	path := fmt.Sprintf("/collections/%s/vectors/%d", url.PathEscape(collectionName), id)
	return c.doRequest("DELETE", path, nil, nil)
}

// SaveCollection saves the entire collection to disk in a binary format (.vlc file)
func (c *Client) SaveCollection(collectionName string, req SaveCollectionRequest) (*SaveCollectionResponse, error) {
	var result SaveCollectionResponse
	path := fmt.Sprintf("/collections/%s/save", url.PathEscape(collectionName))
	if err := c.doRequest("POST", path, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// LoadCollection loads a collection from a previously saved file (.vlc format)
func (c *Client) LoadCollection(req LoadCollectionRequest) (*LoadCollectionResponse, error) {
	var result LoadCollectionResponse
	if err := c.doRequest("POST", "/collections/load", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
