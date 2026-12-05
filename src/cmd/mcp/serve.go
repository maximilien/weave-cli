// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package mcp

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/maximilien/weave-cli/src/pkg/config"
	"github.com/maximilien/weave-cli/src/pkg/mcpserver"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

func newServeCommand() *cobra.Command {
	var protocol, address string
	cmd := &cobra.Command{Use: "serve", Short: "Serve Weave tools over MCP", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if protocol != "stdio" && protocol != "http" {
			return fmt.Errorf("unsupported server transport %q (use stdio or http)", protocol)
		}
		selectedType := ""
		if flag := cmd.Flag("vector-db-type"); flag != nil {
			selectedType = flag.Value.String()
		}
		cfg, err := config.LoadConfigWithOptions(config.LoadConfigOptions{VectorDBType: selectedType, ConfigFile: cmd.Flag("config").Value.String(), EnvFile: cmd.Flag("env").Value.String()})
		if err != nil {
			return err
		}
		logger, err := zap.NewProduction()
		if err != nil {
			return err
		}
		defer logger.Sync()
		server, err := mcpserver.NewServer(cfg, logger)
		if err != nil {
			return err
		}
		defer server.Cleanup()
		ctx, cancel := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer cancel()
		if protocol == "stdio" {
			return server.SDKServer().Run(ctx, &sdk.StdioTransport{})
		}
		mux := http.NewServeMux()
		mux.Handle("/mcp", sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return server.SDKServer() }, nil))
		httpServer := &http.Server{Addr: address, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
		go func() {
			<-ctx.Done()
			shutdownCtx, stop := context.WithTimeout(context.Background(), 10*time.Second)
			defer stop()
			_ = httpServer.Shutdown(shutdownCtx)
		}()
		err = httpServer.ListenAndServe()
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}}
	cmd.Flags().StringVar(&protocol, "transport", "stdio", "Server transport: stdio or http")
	cmd.Flags().StringVar(&address, "listen", "127.0.0.1:8030", "HTTP listen address")
	return cmd
}
func init() { MCPCmd.AddCommand(newServeCommand()) }
