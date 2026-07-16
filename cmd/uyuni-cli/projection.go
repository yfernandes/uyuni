package main

import (
	"context"
	"fmt"

	"github.com/yfernandes/uyuni/internal/config"
	"github.com/yfernandes/uyuni/internal/domain"
	"github.com/yfernandes/uyuni/internal/engine"
	"github.com/yfernandes/uyuni/internal/plugins"
)

type cliProjection struct {
	Config   *config.Config
	Result   *engine.ProjectionResult
	registry *plugins.Registry
}

func runProjectionFile(ctx context.Context, configPath string) (*cliProjection, error) {
	cfg, err := config.LoadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	return runProjectionConfig(ctx, cfg)
}

func runProjectionConfig(ctx context.Context, cfg *config.Config) (*cliProjection, error) {
	model, err := domain.NewCompiler().Compile(cfg)
	if err != nil {
		return nil, fmt.Errorf("compile model: %w", err)
	}

	registry, deps, err := projectionDependencies(ctx, cfg)
	if err != nil {
		return nil, err
	}

	result, err := engine.NewEngine(deps).Run(ctx, model)
	if err != nil {
		_ = registry.StopAll(ctx)
		return nil, fmt.Errorf("run simulation: %w", err)
	}

	return &cliProjection{
		Config:   cfg,
		Result:   result,
		registry: registry,
	}, nil
}

func (p *cliProjection) Close(ctx context.Context) error {
	if p == nil || p.registry == nil {
		return nil
	}
	return p.registry.StopAll(ctx)
}

func projectionDependencies(ctx context.Context, cfg *config.Config) (*plugins.Registry, engine.Dependencies, error) {
	registry := plugins.NewRegistry()
	for _, pc := range cfg.Plugins {
		client := plugins.NewClient(plugins.PluginConfig{
			ID:           pc.ID,
			Command:      pc.Command,
			Args:         pc.Args,
			Capabilities: pc.Capabilities,
		})
		if err := registry.Register(client); err != nil {
			return nil, engine.Dependencies{}, fmt.Errorf("register plugin %s: %w", pc.ID, err)
		}
	}

	if err := registry.StartAll(ctx); err != nil {
		return nil, engine.Dependencies{}, fmt.Errorf("start plugins: %w", err)
	}

	taxProviders := make(map[string]engine.TaxProvider)
	for _, client := range registry.GetByCapability("tax_calculation") {
		taxProviders[client.ID()] = plugins.NewTaxPluginProvider(client)
	}

	var fxPluginClient *plugins.Client
	if fxClients := registry.GetByCapability("fx_rates"); len(fxClients) > 0 {
		fxPluginClient = fxClients[0]
	}

	return registry, engine.Dependencies{
		FXProvider:   plugins.NewFXProvider(cfg.General.FX, fxPluginClient),
		TaxProviders: taxProviders,
	}, nil
}
