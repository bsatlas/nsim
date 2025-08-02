package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/spf13/cobra"

	"norris-simulator/internal/core"
)

type cliConfig struct {
	strategy string
	rps      int
	endpoint string
}

func newCommand() *cobra.Command {
	cfg := &cliConfig{}
	cmd := &cobra.Command{
		Use:   "nsim",
		Short: "Norris Server Telemetry Simulator",
		RunE:  runFunc(cfg),
	}
	setFlags(cmd, cfg)
	return cmd
}

func setFlags(cmd *cobra.Command, cfg *cliConfig) {
	flags := cmd.Flags()
	flags.StringVar(&cfg.strategy, "strategy", "", "Simulation strategy to run")
	cmd.MarkFlagRequired("strategy")
	flags.IntVar(&cfg.rps, "rps", 1, "Requests per second")
	flags.StringVar(&cfg.endpoint, "otel-endpoint", "", "OTEL Collector Endpoint")
	cmd.MarkFlagRequired("otel-endpoint")
}

func runFunc(cfg *cliConfig) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()

		telemetryCfg := core.TelemetryConfig{
			Endpoint: cfg.endpoint,
		}
		t, err := core.NewTelemetry(ctx, telemetryCfg)
		if err != nil {
			return err
		}

		s := core.NewSimulation(t)
		simCfg := &core.SimulationConfig{
			RPS: cfg.rps,
		}

		switch cfg.strategy {
		case "name-service-slow":
			simCfg.SimulationFunc = s.NameServiceSlow
		case "joke-service-outage":
			simCfg.SimulationFunc = s.JokeServiceOutage
		case "cache-unbound":
			simCfg.SimulationFunc = s.CacheUnbound
		case "stale-response":
			simCfg.SimulationFunc = s.StaleResponse
		default:
			return fmt.Errorf("unknown strategy: %s", cfg.strategy)
		}

		s.Run(ctx, simCfg)
		return nil
	}
}
