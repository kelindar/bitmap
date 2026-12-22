package main

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/kelindar/bench"
	"github.com/stretchr/testify/assert"
)

func TestBenchmarks(t *testing.T) {
	// Exercise every case without reading or updating the developer's baseline.
	file := filepath.Join(t.TempDir(), "bench.gob")
	assert.NotPanics(t, func() {
		bench.Run(run, bench.WithFile(file), bench.WithDryRun(),
			bench.WithSamples(2), bench.WithDuration(time.Nanosecond))
	})
}
