package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type buildArgs struct {
	OutputPath string  `json:"output_path"`
	Title      string  `json:"title"`
	Subtitle   string  `json:"subtitle"`
	Blocks     []Block `json:"blocks"`
}

type lintArgs struct {
	DocxPath string `json:"docx_path"`
}

var tools = []map[string]any{
	{
		"name":        "build_docx",
		"description": "Build a formatted Word (.docx) report from structured blocks (heading, paragraph, table, code, image) and run style/XML linting.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"output_path": map[string]any{"type": "string", "description": "Absolute output .docx path"},
				"title":       map[string]any{"type": "string", "description": "Main document title"},
				"subtitle":    map[string]any{"type": "string", "description": "Optional subtitle"},
				"blocks": map[string]any{
					"type":        "array",
					"description": "Ordered list of content blocks",
					"items":       map[string]any{"type": "object"},
				},
			},
			"required": []string{"output_path", "blocks"},
		},
	},
	{
		"name":        "lint_docx",
		"description": "Validate .docx XML structure, embedded media count, forbidden ';', '•', '—' characters, and common AI-style Vietnamese clichés.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"docx_path": map[string]any{"type": "string", "description": "Absolute path to .docx file"},
			},
			"required": []string{"docx_path"},
		},
	},
}

func sendResponse(resp *rpcResponse) {
	b, _ := json.Marshal(resp)
	_, _ = fmt.Fprintln(os.Stdout, string(b))
}

func handleRequest(req *rpcRequest) *rpcResponse {
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		if p.ProtocolVersion == "" {
			p.ProtocolVersion = "2024-11-05"
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": p.ProtocolVersion,
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "docx-report-mcp", "version": "2.0.0-go"},
			},
		}
	case "notifications/initialized":
		return nil
	case "tools/list":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": tools},
		}
	case "tools/call":
		var call struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &call); err != nil {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"isError": true,
					"content": []map[string]any{{"type": "text", "text": err.Error()}},
				},
			}
		}

		var out any
		var err error
		switch call.Name {
		case "build_docx":
			var a buildArgs
			if err = json.Unmarshal(call.Arguments, &a); err == nil {
				out, err = BuildDocx(a.OutputPath, a.Title, a.Subtitle, a.Blocks)
			}
		case "lint_docx":
			var a lintArgs
			if err = json.Unmarshal(call.Arguments, &a); err == nil {
				out = LintDocx(a.DocxPath)
			}
		default:
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32601, Message: "Unknown tool: " + call.Name},
			}
		}

		if err != nil {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"isError": true,
					"content": []map[string]any{{"type": "text", "text": err.Error()}},
				},
			}
		}

		resJSON, _ := json.Marshal(out)
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": string(resJSON)}},
			},
		}
	default:
		if len(req.ID) == 0 {
			return nil
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "Method not found: " + req.Method},
		}
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal(line, &req); err != nil {
			continue
		}
		if resp := handleRequest(&req); resp != nil {
			sendResponse(resp)
		}
	}
}
