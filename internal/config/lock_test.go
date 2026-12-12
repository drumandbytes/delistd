// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
)

// Each Update re-reads under config.lock, so concurrent writers (serve, auto,
// the CLI) all land. flock and LockFileEx lock per open file, so goroutines in
// one process exclude each other the way separate processes do.
func TestConcurrentUpdatesAllPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := Save(path, &Config{Profiles: []NamedProfile{{ID: "default"}}}); err != nil {
		t.Fatal(err)
	}
	const n = 8
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- Update(path, func(c *Config) error {
				c.Profiles = append(c.GetProfiles(), NamedProfile{ID: fmt.Sprintf("p%d", i)})
				return nil
			})
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(cfg.GetProfiles()); got != n+1 {
		t.Fatalf("got %d profiles after %d concurrent updates, want %d: a write was lost", got, n, n+1)
	}
}
