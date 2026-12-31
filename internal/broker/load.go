// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/drumandbytes/delistd/data"
	"github.com/drumandbytes/delistd/internal/datadir"
	"github.com/drumandbytes/delistd/internal/dataset"
)

// Parse unmarshals a broker YAML document and drops the invalid URLs from it.
// It is what a freshly downloaded list goes through before replacing the local copy.
func Parse(raw []byte) (*BrokerDatabase, error) {
	var db BrokerDatabase
	if err := yaml.Unmarshal(raw, &db); err != nil {
		return nil, fmt.Errorf("failed to parse broker data: %w", err)
	}
	for i := range db.Brokers {
		dropInvalidURLs(&db.Brokers[i])
	}
	return &db, nil
}

// LoadFromFile parses the broker YAML at path.
func LoadFromFile(path string) (*BrokerDatabase, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read broker file: %w", err)
	}
	return Parse(raw)
}

// UserBrokersPath is where `delistd update --url` writes a list from a source
// of the user's choice; Load prefers it to the published one. Empty when there
// is no home directory.
func UserBrokersPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(datadir.Of(home), "brokers.yaml")
}

// Load resolves the list from, in order: overridePath (the --brokers flag),
// the copy `delistd update --url` wrote, the signed release `delistd update`
// fetched, the list embedded in the binary. Everything but an explicit --brokers
// file also gets the user's own entries (local.go) merged on top. Nothing is
// looked up in ./data.
func Load(overridePath string) (*BrokerDatabase, error) {
	if overridePath != "" {
		return LoadFromFile(overridePath)
	}
	return withLocal(loadPublished())
}

// loadPublished is the shared list without the user's own entries.
func loadPublished() (*BrokerDatabase, error) {
	if p := UserBrokersPath(); p != "" {
		if _, err := os.Stat(p); err == nil {
			if !downloadedIsStale() {
				return LoadFromFile(p)
			}
			warnStaleDownload(p)
		}
	}
	return Parse(dataset.Current().Brokers)
}

func stampPath() string {
	return filepath.Join(filepath.Dir(UserBrokersPath()), "brokers.stamp")
}

// embeddedStamp identifies the list built into this binary.
func embeddedStamp() string {
	sum := sha256.Sum256(data.BrokersYAML)
	return hex.EncodeToString(sum[:8])
}

// downloadedIsStale is true when brokers.yaml was fetched next to a different
// embedded list, i.e. the binary was upgraded since: the new embedded list
// wins until the next `delistd update`, so an old download cannot pin the list
// forever. A file without a stamp (fetched by an older version) is stale when
// it is older than the newest entry of the embedded list, else kept.
func downloadedIsStale() bool {
	saved, err := os.ReadFile(stampPath())
	if err == nil {
		return strings.TrimSpace(string(saved)) != embeddedStamp()
	}
	st, err := os.Stat(UserBrokersPath())
	if err != nil {
		return false
	}
	return st.ModTime().Format("2006-01-02") < embeddedListDate()
}

// embeddedListDate is the newest `researched` date in the embedded list, the
// closest thing to a build date for it ("" when none).
var embeddedListDate = sync.OnceValue(func() string {
	newest := ""
	if db, err := Parse(data.BrokersYAML); err == nil {
		for _, b := range db.Brokers {
			if b.Researched > newest {
				newest = b.Researched
			}
		}
	}
	return newest
})

// commitDate is when the released commit was made (RFC 3339), set with -ldflags
// by .goreleaser.yaml and the Dockerfile. Empty in other builds.
var commitDate string

// builtInDate dates the lists in this binary. Without commitDate it is the
// newest research date, which can be days too early.
func builtInDate() time.Time {
	if t, err := time.Parse(time.RFC3339, commitDate); err == nil {
		return t
	}
	t, _ := time.Parse(time.DateOnly, embeddedListDate())
	return t
}

var staleHint sync.Once

// warnStaleDownload tells the user, once per run, that the downloaded list lost
// to the embedded one.
func warnStaleDownload(path string) {
	staleHint.Do(func() {
		date := "an older release"
		if st, err := os.Stat(path); err == nil {
			date = st.ModTime().Format("2006-01-02")
		}
		fmt.Fprintf(os.Stderr, "ignoring the downloaded broker list from %s: this version ships a newer one; run `delistd update` to fetch again\n", date)
	})
}

// LoadList is Load for the commands that work on the configured list (send,
// draft, fill, confirm, monitor, export, and the web UI): --brokers, then
// options.broker_file, then the verified list when listName is
// "verified", else Load. Audit, guides and `delistd update` call Load, never this.
func LoadList(overridePath, configPath, listName string) (*BrokerDatabase, error) {
	switch {
	case overridePath != "":
		return LoadFromFile(overridePath)
	case configPath != "":
		return withLocal(LoadFromFile(configPath))
	case strings.EqualFold(listName, "verified"):
		return withLocal(Parse(dataset.Current().BrokersVerified))
	}
	return Load("")
}
