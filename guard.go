package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

type guardConfig struct {
	Enabled bool          `yaml:"enabled"`
	Linger  time.Duration `yaml:"linger"`
}

// Matched by the chart's guard PDB
const busyLabel = "k8s-ondemand-proxy/busy"

func (state *globalState) connectionGuard(linger time.Duration) {
	// nil = unknown, first tick resets the label
	var guarded *bool
	var lastActive time.Time
	for range time.NewTicker(time.Second).C {
		active := state.active.Load() > 0
		if active {
			lastActive = time.Now()
		}
		want := active || time.Since(lastActive) < linger
		if guarded != nil && *guarded == want {
			continue
		}
		if err := state.markBusy(want); err != nil {
			slog.Error(err.Error(), "pod", state.podName)
			continue
		}
		guarded = &want
	}
}

func (state *globalState) markBusy(busy bool) error {
	value := "null"
	if busy {
		value = `"true"`
	}
	patch := fmt.Sprintf(`{"metadata":{"labels":{%q:%s}}}`, busyLabel, value)
	_, err := state.client.CoreV1().Pods(state.podNamespace).Patch(context.TODO(), state.podName, types.MergePatchType, []byte(patch), metav1.PatchOptions{})
	if err == nil {
		slog.Info("Guard from disruption", "busy", busy)
	}
	return err
}
