// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package mcpserver

import (
	"context"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/dataset"
	"github.com/drumandbytes/delistd/internal/dataset/datasettest"
	"github.com/drumandbytes/delistd/internal/testenv"
)

func TestCheckListUpdate(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	srv := datasettest.New(t, datasettest.WithBrokers("    - {id: brand-new, name: Brand New, email: \"privacy@n\\u0435w.example\", region: eu}\n"))

	s := testService(t)
	s.opts.ListsURL = srv.URL
	out, err := s.checkListUpdate(context.Background(), emptyInput{})
	if err != nil || out["available"] != true || out["total_changes"] != 1 {
		t.Fatalf("check = %v, %v", out, err)
	}
	if now := out["changes"].([]map[string]any)[0]["now"].(string); !strings.Contains(now, `n\u0435w.example`) {
		t.Errorf("a look-alike letter is not escaped: %q", now)
	}
	if dataset.Current().Release != nil {
		t.Error("the tool installed the release")
	}
	s.demo, srv.Hits = &demoState{}, 0
	if out, err := s.checkListUpdate(context.Background(), emptyInput{}); err != nil || out["available"] != false || srv.Hits != 0 {
		t.Errorf("demo connected: %v, %v, %d requests", out, err, srv.Hits)
	}
}
