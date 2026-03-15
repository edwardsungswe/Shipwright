package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/edwardsung/shipwright/api/types"
	"github.com/edwardsung/shipwright/daemon"
)

// Client communicates with the Shipwright daemon over a Unix socket.
type Client struct {
	httpClient *http.Client
	host       string
	basePath   string
}

// New creates a new Client connected to the given Unix socket path.
func New(socketPath string) *Client {
	if socketPath == "" {
		socketPath = daemon.DefaultSocketPath
	}
	return &Client{
		httpClient: &http.Client{
			Transport: &http.Transport{
				DialContext: func(_ context.Context, _, _ string) (net.Conn, error) {
					return net.DialTimeout("unix", socketPath, 10*time.Second)
				},
			},
			Timeout: 30 * time.Second,
		},
		host:     "http://shipwright",
		basePath: "/v1",
	}
}

func (c *Client) url(path string) string {
	return c.host + c.basePath + path
}

func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.url(path), bodyReader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.httpClient.Do(req)
}

func decodeResponse[T any](resp *http.Response) (*T, error) {
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		var errResp types.ErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
			return nil, fmt.Errorf("server error (status %d)", resp.StatusCode)
		}
		return nil, fmt.Errorf("%s", errResp.Error)
	}
	var result T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &result, nil
}

// ContainerCreate creates a new container.
func (c *Client) ContainerCreate(ctx context.Context, req *types.ContainerCreateRequest) (*types.ContainerCreateResponse, error) {
	resp, err := c.doRequest(ctx, http.MethodPost, "/containers/create", req)
	if err != nil {
		return nil, err
	}
	return decodeResponse[types.ContainerCreateResponse](resp)
}

// ContainerStart starts a container.
func (c *Client) ContainerStart(ctx context.Context, id string) error {
	resp, err := c.doRequest(ctx, http.MethodPost, "/containers/"+id+"/start", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		var errResp types.ErrorResponse
		json.NewDecoder(resp.Body).Decode(&errResp)
		return fmt.Errorf("%s", errResp.Error)
	}
	return nil
}

// ContainerStop stops a container.
func (c *Client) ContainerStop(ctx context.Context, id string, timeout int) error {
	resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/containers/%s/stop?timeout=%d", id, timeout), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		var errResp types.ErrorResponse
		json.NewDecoder(resp.Body).Decode(&errResp)
		return fmt.Errorf("%s", errResp.Error)
	}
	return nil
}

// ContainerRemove removes a container.
func (c *Client) ContainerRemove(ctx context.Context, id string, force bool) error {
	path := fmt.Sprintf("/containers/%s?force=%t", id, force)
	resp, err := c.doRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		var errResp types.ErrorResponse
		json.NewDecoder(resp.Body).Decode(&errResp)
		return fmt.Errorf("%s", errResp.Error)
	}
	return nil
}

// ContainerList lists containers.
func (c *Client) ContainerList(ctx context.Context, all bool) ([]types.ContainerInfo, error) {
	path := "/containers"
	if all {
		path += "?all=true"
	}
	resp, err := c.doRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		var errResp types.ErrorResponse
		json.NewDecoder(resp.Body).Decode(&errResp)
		return nil, fmt.Errorf("%s", errResp.Error)
	}
	var containers []types.ContainerInfo
	if err := json.NewDecoder(resp.Body).Decode(&containers); err != nil {
		return nil, err
	}
	return containers, nil
}

// ContainerInspect returns detailed info about a container.
func (c *Client) ContainerInspect(ctx context.Context, id string) (*types.ContainerInfo, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/containers/"+id, nil)
	if err != nil {
		return nil, err
	}
	return decodeResponse[types.ContainerInfo](resp)
}

// ImagePull pulls an image from a registry. Returns the raw response for streaming.
func (c *Client) ImagePull(ctx context.Context, reference string) (*http.Response, error) {
	req := &types.ImagePullRequest{Reference: reference}
	return c.doRequest(ctx, http.MethodPost, "/images/pull", req)
}

// ImageList lists all local images.
func (c *Client) ImageList(ctx context.Context) ([]types.ImageInfo, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/images", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		var errResp types.ErrorResponse
		json.NewDecoder(resp.Body).Decode(&errResp)
		return nil, fmt.Errorf("%s", errResp.Error)
	}
	var images []types.ImageInfo
	if err := json.NewDecoder(resp.Body).Decode(&images); err != nil {
		return nil, err
	}
	return images, nil
}

// ImageRemove removes an image.
func (c *Client) ImageRemove(ctx context.Context, name string) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, "/images/"+name, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		var errResp types.ErrorResponse
		json.NewDecoder(resp.Body).Decode(&errResp)
		return fmt.Errorf("%s", errResp.Error)
	}
	return nil
}

// Version returns the server version.
func (c *Client) Version(ctx context.Context) (*types.VersionResponse, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/version", nil)
	if err != nil {
		return nil, err
	}
	return decodeResponse[types.VersionResponse](resp)
}

// Info returns system information.
func (c *Client) Info(ctx context.Context) (*types.InfoResponse, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/info", nil)
	if err != nil {
		return nil, err
	}
	return decodeResponse[types.InfoResponse](resp)
}
