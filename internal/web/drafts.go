// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"strings"

	"github.com/drumandbytes/delistd/internal/broker"
	emaTemplate "github.com/drumandbytes/delistd/internal/template"
)

// handleDraftsZip is `delistd draft -o dir` as a download: one .eml per broker
// with an email address that is in scope for the active profile, to send by
// hand and then record with Mark sent.
func (s *Server) handleDraftsZip(w http.ResponseWriter, r *http.Request) {
	cfg := s.getConfig()
	if cfg == nil {
		http.Error(w, "Finish setup first", http.StatusBadRequest)
		return
	}
	active := s.activeProfile(r)
	from := cfg.EmailForProfile(active).From
	if from == "" {
		from = active.Email
	}

	// The Brokers page's current filter (search, category, region, status) plus
	// broker_ids/exclude_ids, like `delistd draft --region id1 id2`. Naming
	// brokers skips the country rule.
	q := brokerQueryFrom(r)
	q.Only, q.Skip = splitBrokerIDs(r.URL.Query().Get("broker_ids")), splitBrokerIDs(r.URL.Query().Get("exclude_ids"))
	if unknown := s.brokers().UnknownIDs(q.Only); len(unknown) > 0 {
		http.Error(w, "Unknown broker IDs: "+strings.Join(unknown, ", "), http.StatusBadRequest)
		return
	}
	q.AllCountries = q.AllCountries || len(q.Only) > 0
	q.MissingEmail, q.ShowExcluded = false, false // drafts need an address and skip exclusions
	rows := s.listBrokers(active.ID, q)
	brokers := make([]broker.Broker, len(rows))
	for i, b := range rows {
		brokers[i] = b.Broker
	}
	// A broker that fails to render fails the download: a silently short zip
	// would read as "all drafted".
	serveZip(w, "delistd-drafts.zip", func(zw *zip.Writer) error {
		for _, b := range brokers {
			if strings.TrimSpace(b.Email) == "" {
				continue
			}
			email, err := s.tmplEngine.Render(s.configuredTemplate(active.Country), active.Profile, b)
			if err != nil {
				return fmt.Errorf("the template failed for %s (%s): %w. Exclude that broker on the Brokers page, or fix the template in Settings, then download again", b.Name, b.ID, err)
			}
			f, err := zw.Create(b.ID + ".eml")
			if err != nil {
				return err
			}
			if _, err := f.Write(emaTemplate.FormatEML(from, b.Email, email)); err != nil {
				return err
			}
		}
		return nil
	})
}

// serveZip builds the archive in memory first, so a failure gives a 500
// instead of a truncated download.
func serveZip(w http.ResponseWriter, filename string, fill func(*zip.Writer) error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	err := fill(zw)
	if err == nil {
		err = zw.Close()
	}
	if err != nil {
		http.Error(w, "Could not build the download: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	_, _ = w.Write(buf.Bytes())
}
