package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"gorm.io/gorm"

	"kancil/server/modules/mcp/model"
)

// Service manages MCP server records in master.db and executes MCP tool discovery checks.
type Service struct {
	db *gorm.DB
}

// New creates an MCP Service.
func New(db *gorm.DB) *Service {
	return &Service{db: db}
}

// List returns all configured MCP servers ordered by name.
func (s *Service) List() ([]model.MCPServerDTO, error) {
	var rows []model.MCPServer
	if err := s.db.Order("name asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]model.MCPServerDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDTO(row))
	}
	return out, nil
}

// Create persists a new MCP server in master.db.
func (s *Service) Create(req model.SaveMCPServerRequest) (model.MCPServerDTO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return model.MCPServerDTO{}, errors.New("server name is required")
	}
	transport := normalizeTransport(req.Transport)
	if err := validateTransportFields(transport, req.Command, req.URL); err != nil {
		return model.MCPServerDTO{}, err
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	status := strings.TrimSpace(req.LastStatus)
	if status == "" {
		status = "untested"
	}

	row := model.MCPServer{
		Name:        name,
		Transport:   transport,
		Command:     strings.TrimSpace(req.Command),
		ArgsJSON:    marshalJSONString(req.Args, "[]"),
		EnvJSON:     marshalJSONString(req.Env, "{}"),
		URL:         strings.TrimSpace(req.URL),
		HeadersJSON: marshalJSONString(req.Headers, "{}"),
		Enabled:     enabled,
		ToolsCount:  len(req.Tools),
		ToolsJSON:   marshalJSONString(req.Tools, "[]"),
		LastStatus:  status,
		LastError:   req.LastError,
	}
	if err := s.db.Create(&row).Error; err != nil {
		return model.MCPServerDTO{}, err
	}
	return toDTO(row), nil
}

// Update modifies an existing MCP server by ID.
func (s *Service) Update(id uint, req model.SaveMCPServerRequest) (model.MCPServerDTO, error) {
	var row model.MCPServer
	if err := s.db.First(&row, id).Error; err != nil {
		return model.MCPServerDTO{}, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return model.MCPServerDTO{}, errors.New("server name is required")
	}
	transport := normalizeTransport(req.Transport)
	if err := validateTransportFields(transport, req.Command, req.URL); err != nil {
		return model.MCPServerDTO{}, err
	}

	row.Name = name
	row.Transport = transport
	row.Command = strings.TrimSpace(req.Command)
	row.ArgsJSON = marshalJSONString(req.Args, "[]")
	row.EnvJSON = marshalJSONString(req.Env, "{}")
	row.URL = strings.TrimSpace(req.URL)
	row.HeadersJSON = marshalJSONString(req.Headers, "{}")
	if req.Enabled != nil {
		row.Enabled = *req.Enabled
	}
	if req.Tools != nil {
		row.ToolsCount = len(req.Tools)
		row.ToolsJSON = marshalJSONString(req.Tools, "[]")
	}
	if strings.TrimSpace(req.LastStatus) != "" {
		row.LastStatus = strings.TrimSpace(req.LastStatus)
		row.LastError = req.LastError
	}

	if err := s.db.Save(&row).Error; err != nil {
		return model.MCPServerDTO{}, err
	}
	return toDTO(row), nil
}

// Delete removes an MCP server by ID.
func (s *Service) Delete(id uint) error {
	return s.db.Delete(&model.MCPServer{}, id).Error
}

// Test tests MCP connectivity and discovers tools; if req.ID > 0, it also updates the stored record.
func (s *Service) Test(ctx context.Context, req model.TestMCPRequest) (model.TestMCPResult, error) {
	if req.ID > 0 && req.Command == "" && req.URL == "" {
		var row model.MCPServer
		if err := s.db.First(&row, req.ID).Error; err != nil {
			return model.TestMCPResult{}, err
		}
		dto := toDTO(row)
		req.Transport = dto.Transport
		req.Command = dto.Command
		req.Args = dto.Args
		req.Env = dto.Env
		req.URL = dto.URL
		req.Headers = dto.Headers
	}

	transport := normalizeTransport(req.Transport)
	if err := validateTransportFields(transport, req.Command, req.URL); err != nil {
		return model.TestMCPResult{
			Connected: false,
			Tools:     []model.MCPToolInfo{},
			Error:     err.Error(),
		}, nil
	}

	start := time.Now()
	testCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	var tools []model.MCPToolInfo
	var err error
	if transport == "http" {
		tools, err = testHTTPMCP(testCtx, strings.TrimSpace(req.URL), req.Headers)
	} else {
		tools, err = testStdioMCP(testCtx, strings.TrimSpace(req.Command), req.Args, req.Env)
	}

	latency := time.Since(start).Milliseconds()
	if tools == nil {
		tools = []model.MCPToolInfo{}
	}

	res := model.TestMCPResult{
		Connected:  err == nil,
		ToolsCount: len(tools),
		Tools:      tools,
		LatencyMs:  latency,
	}
	if err != nil {
		res.Error = err.Error()
	}

	if req.ID > 0 {
		status := "connected"
		errMsg := ""
		if err != nil {
			status = "error"
			errMsg = err.Error()
		}
		s.db.Model(&model.MCPServer{}).Where("id = ?", req.ID).Updates(map[string]any{
			"tools_count": len(tools),
			"tools_json":  marshalJSONString(tools, "[]"),
			"last_status": status,
			"last_error":  errMsg,
		})
	}

	return res, nil
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type toolsListResult struct {
	Tools []model.MCPToolInfo `json:"tools"`
}

func testStdioMCP(ctx context.Context, command string, args []string, envMap map[string]string) ([]model.MCPToolInfo, error) {
	cmd := exec.CommandContext(ctx, command, args...)
	if len(envMap) > 0 {
		env := os.Environ()
		for k, v := range envMap {
			env = append(env, fmt.Sprintf("%s=%s", k, v))
		}
		cmd.Env = env
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start command: %w", err)
	}
	defer func() {
		_ = stdin.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()

	writeMsg := func(msg rpcRequest) error {
		b, mErr := json.Marshal(msg)
		if mErr != nil {
			return mErr
		}
		b = append(b, '\n')
		_, wErr := stdin.Write(b)
		return wErr
	}

	initReq := rpcRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
		Params: map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{},
			"clientInfo": map[string]string{
				"name":    "kancil",
				"version": "1.0.0",
			},
		},
	}
	if err := writeMsg(initReq); err != nil {
		return nil, fmt.Errorf("write initialize: %w", err)
	}

	reader := bufio.NewReader(stdout)
	if _, err := readRPCResponse(reader, 1); err != nil {
		return nil, formatStdioErr(err, stderrBuf.String())
	}

	_ = writeMsg(rpcRequest{
		JSONRPC: "2.0",
		Method:  "notifications/initialized",
	})

	if err := writeMsg(rpcRequest{
		JSONRPC: "2.0",
		ID:      2,
		Method:  "tools/list",
		Params:  map[string]any{},
	}); err != nil {
		return nil, fmt.Errorf("write tools/list: %w", err)
	}

	resp, err := readRPCResponse(reader, 2)
	if err != nil {
		return nil, formatStdioErr(err, stderrBuf.String())
	}

	var listRes toolsListResult
	if err := json.Unmarshal(resp.Result, &listRes); err != nil {
		return nil, fmt.Errorf("parse tools/list: %w", err)
	}
	return listRes.Tools, nil
}

func readRPCResponse(reader *bufio.Reader, expectedID float64) (rpcResponse, error) {
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return rpcResponse{}, err
		}
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 || trimmed[0] != '{' {
			continue
		}
		var resp rpcResponse
		if uErr := json.Unmarshal(trimmed, &resp); uErr != nil {
			continue
		}
		idNum, ok := resp.ID.(float64)
		if !ok || idNum != expectedID {
			continue
		}
		if resp.Error != nil {
			return rpcResponse{}, fmt.Errorf("mcp error (%d): %s", resp.Error.Code, resp.Error.Message)
		}
		return resp, nil
	}
}

func formatStdioErr(err error, stderr string) error {
	trimmed := strings.TrimSpace(stderr)
	if trimmed != "" {
		return fmt.Errorf("%w (%s)", err, trimmed)
	}
	return err
}

func testHTTPMCP(ctx context.Context, targetURL string, headers map[string]string) ([]model.MCPToolInfo, error) {
	client := &http.Client{Timeout: 12 * time.Second}

	callRPC := func(reqBody rpcRequest, sessionID string) (rpcResponse, string, error) {
		payload, err := json.Marshal(reqBody)
		if err != nil {
			return rpcResponse{}, sessionID, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(payload))
		if err != nil {
			return rpcResponse{}, sessionID, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if sessionID != "" {
			req.Header.Set("Mcp-Session-Id", sessionID)
		}
		for k, v := range headers {
			if strings.TrimSpace(k) != "" {
				req.Header.Set(k, v)
			}
		}
		resp, err := client.Do(req)
		if err != nil {
			return rpcResponse{}, sessionID, err
		}
		defer func() {
			_ = resp.Body.Close()
		}()

		if sid := resp.Header.Get("Mcp-Session-Id"); sid != "" {
			sessionID = sid
		}
		bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
		if err != nil {
			return rpcResponse{}, sessionID, err
		}
		if resp.StatusCode >= 400 {
			return rpcResponse{}, sessionID, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(bodyBytes)))
		}

		// Handle SSE or plain JSON
		jsonBytes := extractJSONFromHTTPBody(bodyBytes)
		if len(jsonBytes) == 0 {
			return rpcResponse{}, sessionID, nil
		}
		var rpcResp rpcResponse
		if err := json.Unmarshal(jsonBytes, &rpcResp); err != nil {
			return rpcResponse{}, sessionID, err
		}
		if rpcResp.Error != nil {
			return rpcResponse{}, sessionID, fmt.Errorf("mcp error (%d): %s", rpcResp.Error.Code, rpcResp.Error.Message)
		}
		return rpcResp, sessionID, nil
	}

	_, sid, err := callRPC(rpcRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
		Params: map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{},
			"clientInfo": map[string]string{
				"name":    "kancil",
				"version": "1.0.0",
			},
		},
	}, "")
	if err != nil {
		return nil, err
	}

	_, sid, _ = callRPC(rpcRequest{
		JSONRPC: "2.0",
		Method:  "notifications/initialized",
	}, sid)

	listResp, _, err := callRPC(rpcRequest{
		JSONRPC: "2.0",
		ID:      2,
		Method:  "tools/list",
		Params:  map[string]any{},
	}, sid)
	if err != nil {
		return nil, err
	}

	var listRes toolsListResult
	if len(listResp.Result) > 0 {
		if err := json.Unmarshal(listResp.Result, &listRes); err != nil {
			return nil, err
		}
	}
	return listRes.Tools, nil
}

func extractJSONFromHTTPBody(raw []byte) []byte {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil
	}
	if trimmed[0] == '{' {
		return trimmed
	}
	for _, line := range bytes.Split(trimmed, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if bytes.HasPrefix(line, []byte("data:")) {
			candidate := bytes.TrimSpace(bytes.TrimPrefix(line, []byte("data:")))
			if len(candidate) > 0 && candidate[0] == '{' {
				return candidate
			}
		}
	}
	return nil
}

func normalizeTransport(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "http", "sse", "streamable-http":
		return "http"
	default:
		return "stdio"
	}
}

func validateTransportFields(transport, command, targetURL string) error {
	if transport == "http" {
		if strings.TrimSpace(targetURL) == "" {
			return errors.New("MCP server URL is required for HTTP transport")
		}
		return nil
	}
	if strings.TrimSpace(command) == "" {
		return errors.New("command is required for stdio transport")
	}
	return nil
}

func marshalJSONString(v any, fallback string) string {
	if v == nil {
		return fallback
	}
	b, err := json.Marshal(v)
	if err != nil || string(b) == "null" {
		return fallback
	}
	return string(b)
}

func toDTO(row model.MCPServer) model.MCPServerDTO {
	args := []string{}
	_ = json.Unmarshal([]byte(row.ArgsJSON), &args)
	env := map[string]string{}
	_ = json.Unmarshal([]byte(row.EnvJSON), &env)
	headers := map[string]string{}
	_ = json.Unmarshal([]byte(row.HeadersJSON), &headers)
	tools := []model.MCPToolInfo{}
	_ = json.Unmarshal([]byte(row.ToolsJSON), &tools)

	return model.MCPServerDTO{
		ID:         row.ID,
		Name:       row.Name,
		Transport:  row.Transport,
		Command:    row.Command,
		Args:       args,
		Env:        env,
		URL:        row.URL,
		Headers:    headers,
		Enabled:    row.Enabled,
		ToolsCount: row.ToolsCount,
		Tools:      tools,
		LastStatus: row.LastStatus,
		LastError:  row.LastError,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}
}
