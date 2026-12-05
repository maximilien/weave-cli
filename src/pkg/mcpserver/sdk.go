// SPDX-License-Identifier: MIT
// Copyright (c) 2025 dr.max
package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/maximilien/weave-cli/src/pkg/version"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"
)

func (s *Server) SDKServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "weave", Version: version.Version}, nil)
	registerTools(server, s, s.logger)
	return server
}
func registerTools(stdioServer *mcp.Server, internalServer *Server, logger *zap.Logger) {
	// Get all tools from our MCP server
	for toolName, tool := range internalServer.Tools {
		// Create a wrapper function that calls our MCP server's tool handler
		handler := func(toolName string, tool Tool) func(ctx context.Context, req *mcp.CallToolRequest, args map[string]interface{}) (*mcp.CallToolResult, any, error) {
			return func(ctx context.Context, req *mcp.CallToolRequest, args map[string]interface{}) (*mcp.CallToolResult, any, error) {
				// Call the tool handler from our MCP server
				result, err := tool.Handler(ctx, args)
				if err != nil {
					logger.Error("Tool execution failed",
						zap.String("tool", toolName),
						zap.Error(err))
					return &mcp.CallToolResult{
						Content: []mcp.Content{
							&mcp.TextContent{Text: fmt.Sprintf("Error: %v", err)},
						},
					}, nil, err
				}

				// Convert result to JSON string for content
				resultJSON, err := json.MarshalIndent(result, "", "  ")
				if err != nil {
					logger.Error("Failed to marshal result",
						zap.String("tool", toolName),
						zap.Error(err))
					resultJSON = []byte(fmt.Sprintf("%+v", result))
				}

				return &mcp.CallToolResult{
					Content: []mcp.Content{
						&mcp.TextContent{Text: string(resultJSON)},
					},
				}, result, nil
			}
		}(toolName, tool)

		// Register the tool with the stdio server
		mcp.AddTool(stdioServer, &mcp.Tool{
			Name:        tool.Name,
			Description: tool.Description,
			InputSchema: tool.InputSchema,
		}, handler)

		logger.Debug("Registered stdio tool", zap.String("name", toolName))
	}
}
