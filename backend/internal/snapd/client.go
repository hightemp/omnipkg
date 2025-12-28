package snapd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

type Client struct {
	socketPath string
	hc         *http.Client
}

func NewClient(socketPath string) *Client {
	tr := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", socketPath)
		},
	}
	return &Client{
		socketPath: socketPath,
		hc: &http.Client{
			Transport: tr,
			Timeout:   2 * time.Second,
		},
	}
}

type systemInfoResponse struct {
	Type   string          `json:"type"`
	Status int             `json:"status-code"`
	Result json.RawMessage `json:"result"`
	Error  *snapError      `json:"error"`
}

type snapError struct {
	Message string `json:"message"`
	Kind    string `json:"kind"`
	Value   any    `json:"value"`
}

type SystemInfo struct {
	Version string
}

func (c *Client) SystemInfo(ctx context.Context) (SystemInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://unix/v2/system-info", nil)
	if err != nil {
		return SystemInfo{}, err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return SystemInfo{}, err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return SystemInfo{}, err
	}

	var env systemInfoResponse
	if err := json.Unmarshal(b, &env); err != nil {
		return SystemInfo{}, err
	}
	if env.Status < 200 || env.Status >= 300 {
		if env.Error != nil {
			return SystemInfo{}, fmt.Errorf("snapd error: %s (%s)", env.Error.Message, env.Error.Kind)
		}
		return SystemInfo{}, fmt.Errorf("snapd status %d", env.Status)
	}

	var result struct {
		Version string `json:"version"`
	}
	_ = json.Unmarshal(env.Result, &result)
	return SystemInfo{Version: result.Version}, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, body any, out any) error {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://unix"+path, rdr)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var env apiEnvelope
	if err := json.Unmarshal(b, &env); err != nil {
		return err
	}
	if err := env.err(); err != nil {
		return err
	}

	// Re-marshal result into the desired type.
	rb, err := json.Marshal(env.Result)
	if err != nil {
		return err
	}
	return json.Unmarshal(rb, out)
}
