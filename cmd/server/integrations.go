package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"time"

	"go-travel/internal/adapter/external"
	"go-travel/internal/config"
	"go-travel/internal/service"
)

// setupIntegrations starts the optional bundled demo MSP servers (REST and
// gRPC) and builds a connector for every enabled entry in
// integrations.connectors. It returns the connectors as regular sync sources,
// their public metadata for /api/v1/integrations and a cleanup function.
func setupIntegrations(cfg *config.Config) ([]service.Source, []service.IntegrationMeta, func()) {
	var cleanups []func()
	cleanup := func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
	}

	if cfg.Integrations.DemoREST.IsEnabled() {
		addr := cfg.Integrations.DemoREST.Addr
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			slog.Warn("rest demo MSP server not started", "addr", addr, "err", err)
		} else {
			srv := &http.Server{Handler: external.NewRESTDemoHandler("rest_demo_msp"), ReadHeaderTimeout: 5 * time.Second}
			go func() {
				if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
					slog.Warn("rest demo MSP server stopped", "err", err)
				}
			}()
			cleanups = append(cleanups, func() {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				_ = srv.Shutdown(ctx)
			})
			slog.Info("rest demo MSP server started", "addr", addr)
		}
	}

	if cfg.Integrations.DemoGRPC.IsEnabled() {
		addr := cfg.Integrations.DemoGRPC.Addr
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			slog.Warn("grpc demo MSP server not started", "addr", addr, "err", err)
		} else {
			srv := external.NewGRPCDemoServer("grpc_demo_msp")
			go func() {
				if err := srv.Serve(ln); err != nil {
					slog.Warn("grpc demo MSP server stopped", "err", err)
				}
			}()
			cleanups = append(cleanups, srv.Stop)
			slog.Info("grpc demo MSP server started", "addr", addr)
		}
	}

	var sources []service.Source
	var metas []service.IntegrationMeta
	for _, conn := range cfg.Integrations.Connectors {
		info := conn.Info()
		metas = append(metas, service.IntegrationMeta{
			Name:             info.Name,
			Protocol:         info.Protocol,
			URL:              info.URL,
			Enabled:          info.Enabled,
			APIKeyConfigured: info.APIKeyConfigured,
			Capabilities:     info.Capabilities,
		})
		if !conn.IsEnabled() {
			continue
		}
		src, err := external.NewSource(conn)
		if err != nil {
			slog.Warn("external integration skipped", "name", conn.Name, "err", err)
			continue
		}
		sources = append(sources, src)
		s := src
		cleanups = append(cleanups, func() { _ = s.Close() })
		slog.Info("external integration registered", "name", conn.Name, "protocol", info.Protocol, "url", conn.URL)
	}
	return sources, metas, cleanup
}
