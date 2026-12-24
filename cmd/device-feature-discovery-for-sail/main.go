// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/urfave/cli/v2"
	"k8s.io/klog/v2"

	"github.com/flytiger-eco/device-feature-discovery-for-sail/internal/config"
	"github.com/flytiger-eco/device-feature-discovery-for-sail/internal/discovery"
	labelmanager "github.com/flytiger-eco/device-feature-discovery-for-sail/internal/labels"
	"github.com/flytiger-eco/device-feature-discovery-for-sail/internal/output"
)

var version = "dev"

func main() {
	klog.InitFlags(nil)
	_ = flag.Set("logtostderr", "true")
	if err := newApp().Run(os.Args); err != nil {
		klog.Error(err)
		os.Exit(1)
	}
}

func newApp() *cli.App {
	defaults := config.Defaults()
	app := cli.NewApp()
	app.Name = "device-feature-discovery-for-sail"
	app.Usage = "generate configurable Kubernetes labels for PPU devices"
	app.Version = version
	app.Flags = []cli.Flag{
		&cli.StringFlag{Name: "mig-strategy", Value: defaults.MigStrategy, Usage: "MIG exposure strategy: none, single, or mixed", EnvVars: []string{"PFD_MIG_STRATEGY", "MIG_STRATEGY"}},
		&cli.BoolFlag{Name: "fail-on-init-error", Value: defaults.FailOnInitError, Usage: "fail when HGML initialization or discovery fails", EnvVars: []string{"PFD_FAIL_ON_INIT_ERROR", "FAIL_ON_INIT_ERROR"}},
		&cli.BoolFlag{Name: "oneshot", Value: defaults.Oneshot, Usage: "publish once and exit", EnvVars: []string{"PFD_ONESHOT"}},
		&cli.BoolFlag{Name: "no-timestamp", Value: defaults.NoTimestamp, Usage: "do not add the discovery timestamp label", EnvVars: []string{"PFD_NO_TIMESTAMP"}},
		&cli.StringFlag{Name: "sleep-interval", Value: defaults.SleepInterval, Usage: "time between discovery passes, or infinite", EnvVars: []string{"PFD_SLEEP_INTERVAL"}},
		&cli.StringFlag{Name: "output-mode", Value: defaults.OutputMode, Usage: "label destination: node or file", EnvVars: []string{"PFD_OUTPUT_MODE"}},
		&cli.StringFlag{Name: "output-file", Aliases: []string{"output", "o"}, Value: defaults.OutputFile, Usage: "key=value output file in file mode; empty selects stdout", EnvVars: []string{"PFD_OUTPUT_FILE"}},
		&cli.StringFlag{Name: "machine-type-file", Value: defaults.MachineTypeFile, Usage: "DMI product-name file", EnvVars: []string{"PFD_MACHINE_TYPE_FILE"}},
		&cli.StringFlag{Name: "label-prefix", Value: defaults.LabelPrefix, Usage: "base key used to construct standard labels", EnvVars: []string{"PFD_LABEL_PREFIX"}},
		&cli.StringFlag{Name: "mig-label-prefix", Usage: "base key for mixed MIG profiles; defaults to <label-prefix>.mig", EnvVars: []string{"PFD_MIG_LABEL_PREFIX"}},
		&cli.StringSliceFlag{Name: "label-override", Usage: "complete key override in logical-name=full-key form; repeatable", EnvVars: []string{"PFD_LABEL_OVERRIDES"}},
		&cli.StringSliceFlag{Name: "hgml-lib-path", Usage: "HGML library file or search directory; repeatable", EnvVars: []string{"PFD_HGML_LIB_PATH", "HGML_LIB_PATH"}},
		&cli.StringFlag{Name: "kubeconfig", Usage: "out-of-cluster kubeconfig; defaults to in-cluster configuration", EnvVars: []string{"PFD_KUBECONFIG"}},
		&cli.StringFlag{Name: "node-name", Usage: "node whose labels are updated in node output mode", EnvVars: []string{"NODE_NAME"}},
	}
	app.Action = func(ctx *cli.Context) error {
		cfg := configFromCLI(ctx)
		return start(ctx.Context, cfg)
	}
	return app
}

func configFromCLI(ctx *cli.Context) config.Config {
	return config.Config{
		MigStrategy: ctx.String("mig-strategy"), FailOnInitError: ctx.Bool("fail-on-init-error"),
		Oneshot: ctx.Bool("oneshot"), NoTimestamp: ctx.Bool("no-timestamp"),
		SleepInterval: ctx.String("sleep-interval"), OutputFile: ctx.String("output-file"),
		MachineTypeFile: ctx.String("machine-type-file"), OutputMode: ctx.String("output-mode"),
		LabelPrefix: ctx.String("label-prefix"), MigLabelPrefix: ctx.String("mig-label-prefix"),
		LabelOverrides: ctx.StringSlice("label-override"), HGMLLibPaths: ctx.StringSlice("hgml-lib-path"),
		Kubeconfig: ctx.String("kubeconfig"), NodeName: ctx.String("node-name"),
	}
}

func start(ctx context.Context, cfg config.Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	overrides, err := cfg.Overrides()
	if err != nil {
		return err
	}
	resolver, err := labelmanager.NewResolver(cfg.LabelPrefix, cfg.MigLabelPrefix, overrides)
	if err != nil {
		return err
	}
	var publisher output.Output
	if cfg.OutputMode == "node" {
		publisher, err = output.ToNode(cfg.Kubeconfig, cfg.NodeName)
	} else {
		publisher = output.ToFile(cfg.OutputFile)
	}
	if err != nil {
		return err
	}
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer signal.Stop(signals)
	r := &runner{config: cfg, source: discovery.NewHGML(cfg.HGMLLibPaths), output: publisher, resolver: resolver, signals: signals}
	return r.run(ctx)
}
