package client

import (
	"context"
	"net/http"
)

// toolServersRawForm is the /configs/tool_servers payload. Connections are kept
// as untyped maps so fields the provider does not model survive a round trip.
type toolServersRawForm struct {
	Connections []map[string]any `json:"TOOL_SERVER_CONNECTIONS"`
}

// ListToolServerConnections returns every tool server connection as raw JSON objects.
func (c *Client) ListToolServerConnections(ctx context.Context) ([]map[string]any, error) {
	var resp toolServersRawForm
	if err := c.do(ctx, http.MethodGet, "configs/tool_servers", nil, nil, &resp); err != nil {
		return nil, err
	}

	return resp.Connections, nil
}

// UpdateToolServerConnections performs a serialised read-modify-write of the
// tool server connection list. The mutate callback receives the current list
// and returns the list to store. The stored list returned by the API is returned.
func (c *Client) UpdateToolServerConnections(ctx context.Context, mutate func([]map[string]any) ([]map[string]any, error)) ([]map[string]any, error) {
	c.toolServersMu.Lock()
	defer c.toolServersMu.Unlock()

	current, err := c.ListToolServerConnections(ctx)
	if err != nil {
		return nil, err
	}

	updated, err := mutate(current)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		updated = []map[string]any{}
	}

	var resp toolServersRawForm
	if err := c.do(ctx, http.MethodPost, "configs/tool_servers", nil, toolServersRawForm{Connections: updated}, &resp); err != nil {
		return nil, err
	}

	return resp.Connections, nil
}

// ToolServerConnectionID extracts info.id from a raw connection.
func ToolServerConnectionID(connection map[string]any) string {
	info, _ := connection["info"].(map[string]any)
	id, _ := info["id"].(string)
	return id
}
