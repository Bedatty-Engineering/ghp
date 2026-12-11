package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

const mcpProtocolVersion = "2025-03-26"

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type mcpResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *mcpError       `json:"error,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpToolResult struct {
	Content []map[string]string `json:"content"`
	IsError bool                `json:"isError,omitempty"`
}

func (a *app) serveMCP(args []string) error {
	allowSwitch := false
	for _, arg := range args {
		switch arg {
		case "--allow-switch":
			allowSwitch = true
		default:
			return fmt.Errorf("unknown MCP option %q (supported: --allow-switch)", arg)
		}
	}

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 4096), 4*1024*1024)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()
	for scanner.Scan() {
		var request mcpRequest
		if err := json.Unmarshal(scanner.Bytes(), &request); err != nil {
			if err := writeMCP(writer, mcpResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &mcpError{Code: -32700, Message: "parse error"}}); err != nil {
				return err
			}
			continue
		}
		if request.Method == "notifications/initialized" || request.Method == "notifications/cancelled" {
			continue
		}
		response := a.handleMCP(request, allowSwitch)
		if len(request.ID) == 0 || string(request.ID) == "null" {
			continue
		}
		if err := writeMCP(writer, response); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func writeMCP(writer *bufio.Writer, response mcpResponse) error {
	if err := json.NewEncoder(writer).Encode(response); err != nil {
		return err
	}
	return writer.Flush()
}

func (a *app) handleMCP(request mcpRequest, allowSwitch bool) mcpResponse {
	response := mcpResponse{JSONRPC: "2.0", ID: request.ID}
	switch request.Method {
	case "initialize":
		response.Result = map[string]any{
			"protocolVersion": mcpProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]string{"name": "ghp", "version": version},
			"instructions":    "Use ghp.accounts.list and ghp.account.status to inspect GitHub CLI authentication without receiving tokens. ghp.account.use changes the active account for its host and is available only when the server starts with --allow-switch.",
		}
	case "ping":
		response.Result = map[string]any{}
	case "tools/list":
		response.Result = map[string]any{"tools": ghpMCPTools(allowSwitch)}
	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(request.Params, &params); err != nil {
			response.Error = &mcpError{Code: -32602, Message: "invalid tool call parameters"}
			return response
		}
		result, err := a.callMCPTool(params.Name, params.Arguments, allowSwitch)
		if err != nil {
			response.Result = mcpToolResult{IsError: true, Content: []map[string]string{{"type": "text", "text": err.Error()}}}
		} else {
			encoded, marshalErr := json.Marshal(result)
			if marshalErr != nil {
				response.Result = mcpToolResult{IsError: true, Content: []map[string]string{{"type": "text", "text": marshalErr.Error()}}}
			} else {
				response.Result = mcpToolResult{Content: []map[string]string{{"type": "text", "text": string(encoded)}}}
			}
		}
	default:
		response.Error = &mcpError{Code: -32601, Message: "method not found: " + request.Method}
	}
	return response
}

func ghpMCPTools(allowSwitch bool) []map[string]any {
	tools := []map[string]any{
		{"name": "ghp.accounts.list", "description": "List authenticated GitHub CLI usernames for a host and indicate which account is active. Never returns tokens.", "inputSchema": ghpObjectSchema(map[string]any{"host": ghpStringSchema("GitHub hostname; defaults to GH_HOST or github.com.")}), "annotations": ghpReadOnlyAnnotations(true)},
		{"name": "ghp.account.status", "description": "Report the active GitHub CLI account and whether any account is authenticated for a host. Never returns tokens.", "inputSchema": ghpObjectSchema(map[string]any{"host": ghpStringSchema("GitHub hostname; defaults to GH_HOST or github.com.")}), "annotations": ghpReadOnlyAnnotations(true)},
	}
	if allowSwitch {
		tools = append(tools, map[string]any{
			"name":        "ghp.account.use",
			"description": "Switch the active GitHub CLI account for a host. This changes the local gh configuration and is available only when the server starts with --allow-switch.",
			"inputSchema": ghpObjectSchema(map[string]any{
				"account": ghpStringSchema("Authenticated GitHub username to activate."),
				"host":    ghpStringSchema("GitHub hostname; defaults to GH_HOST or github.com."),
			}, "account"),
			"annotations": map[string]bool{"readOnlyHint": false, "destructiveHint": false, "idempotentHint": true, "openWorldHint": true},
		})
	}
	return tools
}

func ghpReadOnlyAnnotations(openWorld bool) map[string]bool {
	return map[string]bool{"readOnlyHint": true, "destructiveHint": false, "idempotentHint": true, "openWorldHint": openWorld}
}

func ghpObjectSchema(properties map[string]any, required ...string) map[string]any {
	if properties == nil {
		properties = map[string]any{}
	}
	schema := map[string]any{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func ghpStringSchema(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func (a *app) callMCPTool(name string, args map[string]any, allowSwitch bool) (any, error) {
	host := a.host
	if value, ok := args["host"].(string); ok && strings.TrimSpace(value) != "" {
		host = strings.TrimSpace(value)
	}
	client := *a
	client.host = host
	switch name {
	case "ghp.accounts.list":
		accounts, err := client.accounts()
		if err != nil {
			return nil, err
		}
		users := make([]map[string]any, 0, len(accounts))
		for _, account := range accounts {
			users = append(users, map[string]any{"username": account.name, "active": account.active})
		}
		return map[string]any{"host": host, "accounts": users}, nil
	case "ghp.account.status":
		accounts, err := client.accounts()
		if err != nil {
			return map[string]any{"host": host, "authenticated": false, "activeAccount": ""}, nil
		}
		active := ""
		for _, account := range accounts {
			if account.active {
				active = account.name
				break
			}
		}
		return map[string]any{"host": host, "authenticated": true, "activeAccount": active}, nil
	case "ghp.account.use":
		if !allowSwitch {
			return nil, errors.New("account switching is disabled; start the server with --allow-switch to enable it")
		}
		account, err := ghpRequiredString(args, "account")
		if err != nil {
			return nil, err
		}
		accounts, err := client.accounts()
		if err != nil {
			return nil, err
		}
		found := false
		for _, candidate := range accounts {
			if candidate.name == account {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("account not found on %s: %s", host, account)
		}
		if output, err := client.gh("auth", "switch", "--hostname", host, "--user", account); err != nil {
			return nil, fmt.Errorf("switch to %s: %s", account, strings.TrimSpace(string(output)))
		}
		return map[string]any{"host": host, "activeAccount": account, "switched": true}, nil
	default:
		return nil, fmt.Errorf("unknown tool %q", name)
	}
}

func ghpRequiredString(args map[string]any, key string) (string, error) {
	value, ok := args[key].(string)
	value = strings.TrimSpace(value)
	if !ok || value == "" {
		return "", fmt.Errorf("%s is required", key)
	}
	return value, nil
}
