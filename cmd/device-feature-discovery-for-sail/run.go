// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"

	"k8s.io/klog/v2"

	"github.com/flytiger-eco/device-feature-discovery-for-sail/internal/config"
	"github.com/flytiger-eco/device-feature-discovery-for-sail/internal/discovery"
	labelmanager "github.com/flytiger-eco/device-feature-discovery-for-sail/internal/labels"
	"github.com/flytiger-eco/device-feature-discovery-for-sail/internal/output"
)

type runner struct {
	config   config.Config
	source   discovery.Source
	output   output.Output
	resolver labelmanager.Resolver
	signals  <-chan os.Signal
}

func (r *runner) run(ctx context.Context) error {
	interval, infinite, err := r.config.Interval()
	if err != nil {
		return err
	}
	if r.config.OutputMode == "file" && !r.config.Oneshot && !infinite && r.config.OutputFile != "" {
		defer func() {
			if err := r.output.Cleanup(); err != nil {
				klog.Warningf("Unable to remove output file: %v", err)
			}
		}()
	}
	timestamp := ""
	if !r.config.NoTimestamp {
		timestamp = fmt.Sprintf("%d", time.Now().Unix())
	}

	for {
		snapshot, err := r.source.Snapshot()
		if err != nil {
			if r.config.FailOnInitError {
				return fmt.Errorf("PPU discovery failed: %w", err)
			}
			klog.Errorf("PPU discovery failed; publishing only common labels: %v", err)
			snapshot = nil
		}
		machine := ""
		if snapshot != nil && len(snapshot.Cards) > 0 && r.config.MachineTypeFile != "" {
			contents, err := os.ReadFile(r.config.MachineTypeFile)
			if err != nil {
				return fmt.Errorf("read machine type: %w", err)
			}
			machine = strings.TrimSpace(string(contents))
		}
		labels, err := labelmanager.Build(snapshot, labelmanager.Options{
			Resolver: r.resolver, MigStrategy: r.config.MigStrategy,
			Timestamp: timestamp, Machine: machine,
		})
		if err != nil {
			return fmt.Errorf("generate labels: %w", err)
		}
		if len(labels) <= 1 {
			klog.Warning("No device labels were generated")
		}
		if err := r.output.Output(ctx, labels); err != nil {
			return err
		}
		if r.config.Oneshot {
			return nil
		}

		var timeout <-chan time.Time
		var timer *time.Timer
		if !infinite {
			timer = time.NewTimer(interval)
			timeout = timer.C
		}
		select {
		case <-ctx.Done():
			stopTimer(timer)
			return nil
		case <-timeout:
		case signal := <-r.signals:
			stopTimer(timer)
			switch signal {
			case syscall.SIGHUP:
				klog.Info("Received SIGHUP; refreshing labels")
			default:
				klog.Infof("Received signal %v; shutting down", signal)
				return nil
			}
		}
	}
}

func stopTimer(timer *time.Timer) {
	if timer != nil && !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
}
