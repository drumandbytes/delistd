// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/drumandbytes/delistd/internal/config"
)

// fileStamp identifies a config file version cheaply; "" when it can't be read.
func fileStamp(path string) string {
	st, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d/%d", st.ModTime().UnixNano(), st.Size())
}

// refreshConfig reloads config.yaml when it changed on disk, so edits made
// with the CLI (`delistd init`, `profile edit`, ...) show up in a running
// `delistd serve` without a restart. A file that fails to load keeps the
// current config; the next change is tried again.
func (s *Server) refreshConfig() {
	if s.configPath == "" {
		return
	}
	stamp := fileStamp(s.configPath)
	if stamp == "" {
		return
	}
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	if s.cfgStamp == "" { // configPath was set after NewServer (tests): adopt the file as current
		s.cfgStamp = stamp
		return
	}
	if stamp == s.cfgStamp {
		return
	}
	s.cfgStamp = stamp
	cfg, err := config.Load(s.configPath)
	if err != nil {
		log.Printf("config reload: %v", err)
		return
	}
	s.useConfig(cfg)
	s.cfgStamp = fileStamp(s.configPath) // Load may have encrypted a password and rewritten the file
}

// useConfig makes cfg current for the letters too: the template engine keeps its
// own copy of the options that shape them (minimal_details, english_copy, the
// custom template).
func (s *Server) useConfig(cfg *config.Config) {
	old := s.config.Swap(cfg)
	if old != nil && (old.Options.BrokerFile != cfg.Options.BrokerFile || old.Options.BrokerList != cfg.Options.BrokerList) {
		if err := s.reloadBrokers(); err != nil {
			log.Printf("config reload: broker list: %v", err)
		}
	}
	if err := s.tmplEngine.UseConfig(cfg); err != nil {
		log.Printf("config reload: custom template: %v", err)
	}
}

// saveConfig writes cfg and remembers the resulting file version, so the web
// UI's own saves aren't mistaken for outside edits.
func (s *Server) saveConfig(cfg *config.Config) error {
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	if err := config.Save(s.configPath, cfg); err != nil {
		return err
	}
	s.cfgStamp = fileStamp(s.configPath)
	return nil
}

// lockConfig starts a config read-modify-write: it holds cfgMu and the
// cross-process config.lock until the returned func runs, and first picks up
// outside edits so a save can't write a stale copy over them. Use as
// `defer s.lockConfig()()` before getConfig.
func (s *Server) lockConfig() func() {
	s.cfgMu.Lock()
	release := func() {}
	if s.configPath != "" {
		r, err := config.Lock(s.configPath)
		if err != nil {
			// shortcut: a holder stuck past the timeout degrades to the in-process
			// lock only; return the error to handlers if this ever shows in logs
			log.Printf("config lock: %v", err)
		} else {
			release = r
		}
	}
	s.refreshConfig()
	return func() {
		release()
		s.cfgMu.Unlock()
	}
}

// WithConfigLock runs fn under the same lock, for other writers of the config
// file in this process (the OAuth token-rotation hook).
func (s *Server) WithConfigLock(fn func() error) error {
	defer s.lockConfig()()
	return fn()
}

func (s *Server) reloadConfigOnChange(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.refreshConfig()
		next.ServeHTTP(w, r)
	})
}
