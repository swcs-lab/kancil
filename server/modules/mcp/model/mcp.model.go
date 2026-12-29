package model

import "time"

// MCPServer persists configured Model Context Protocol (MCP) servers in master.db.
type MCPServer struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:128;uniqueIndex;not null" json:"name"`
	Transport   string    `gorm:"size:32;not null;default:'stdio'" json:"transport"` // stdio | http
	Command     string    `gorm:"size:512" json:"command"`
	ArgsJSON    string    `gorm:"type:text" json:"args_json"`
	EnvJSON     string    `gorm:"type:text" json:"env_json"`
	URL         string    `gorm:"size:512" json:"url"`
	HeadersJSON string    `gorm:"type:text" json:"headers_json"`
	Enabled     bool      `gorm:"not null;default:true" json:"enabled"`
	ToolsCount  int       `gorm:"not null;default:0" json:"tools_count"`
	ToolsJSON   string    `gorm:"type:text" json:"tools_json"`
	LastStatus  string    `gorm:"size:32;default:'untested'" json:"last_status"` // connected | error | untested
	LastError   string    `gorm:"type:text" json:"last_error"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName sets the SQLite table name.
func (MCPServer) TableName() string {
	return "mcp_servers"
}

// MCPToolInfo describes a single tool exposed by an MCP server.
type MCPToolInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// MCPServerDTO is the API representation returned to the frontend.
type MCPServerDTO struct {
	ID         uint              `json:"id"`
	Name       string            `json:"name"`
	Transport  string            `json:"transport"`
	Command    string            `json:"command"`
	Args       []string          `json:"args"`
	Env        map[string]string `json:"env"`
	URL        string            `json:"url"`
	Headers    map[string]string `json:"headers"`
	Enabled    bool              `json:"enabled"`
	ToolsCount int               `json:"tools_count"`
	Tools      []MCPToolInfo     `json:"tools"`
	LastStatus string            `json:"last_status"`
	LastError  string            `json:"last_error"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

// SaveMCPServerRequest creates or updates an MCP server record.
type SaveMCPServerRequest struct {
	Name       string            `json:"name" validate:"required"`
	Transport  string            `json:"transport" validate:"required"`
	Command    string            `json:"command"`
	Args       []string          `json:"args"`
	Env        map[string]string `json:"env"`
	URL        string            `json:"url"`
	Headers    map[string]string `json:"headers"`
	Enabled    *bool             `json:"enabled"`
	Tools      []MCPToolInfo     `json:"tools"`
	LastStatus string            `json:"last_status"`
	LastError  string            `json:"last_error"`
}

// TestMCPRequest carries either an existing server ID or inline config to test MCP connectivity & tool discovery.
type TestMCPRequest struct {
	ID        uint              `json:"id"`
	Transport string            `json:"transport"`
	Command   string            `json:"command"`
	Args      []string          `json:"args"`
	Env       map[string]string `json:"env"`
	URL       string            `json:"url"`
	Headers   map[string]string `json:"headers"`
}

// TestMCPResult reports MCP connection health, latency, and discovered tools.
type TestMCPResult struct {
	Connected  bool          `json:"connected"`
	ToolsCount int           `json:"tools_count"`
	Tools      []MCPToolInfo `json:"tools"`
	LatencyMs  int64         `json:"latency_ms"`
	Error      string        `json:"error,omitempty"`
}
