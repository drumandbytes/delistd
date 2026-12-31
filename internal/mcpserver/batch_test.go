// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package mcpserver

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/schedule"
)

func TestPrepareValidation(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	for name, in := range map[string]prepareInput{
		"nothing selected": {},
		"too many":         {BrokerIDs: make([]string, 101)},
		"unknown broker":   {BrokerIDs: []string{"nope"}},
		"bad task id":      {TaskIDs: []string{"garbage"}},
		"missing task":     {TaskIDs: []string{"task:999"}},
	} {
		if _, err := s.prepare(ctx, in); err == nil {
			t.Errorf("%s: prepare accepted it", name)
		}
	}

	cfg, err := config.Load(s.opts.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Options.ExcludedBrokers = []string{"two"}
	if err := config.Save(s.opts.ConfigPath, cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.prepare(ctx, prepareInput{BrokerIDs: []string{"two"}}); err == nil || !strings.Contains(err.Error(), "excluded") {
		t.Fatalf("excluded broker: %v", err)
	}
	if _, err := s.prepare(ctx, prepareInput{BrokerIDs: []string{"one", "one"}}); err != nil {
		t.Fatalf("duplicate broker IDs should collapse: %v", err)
	}
}

func TestPrepareLimitsUnusedPreviews(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	var last error
	for range 25 {
		if _, last = s.prepare(ctx, prepareInput{BrokerIDs: []string{"one"}}); last != nil {
			break
		}
	}
	if last == nil || !strings.Contains(last.Error(), "too many unused previews") {
		t.Fatalf("no cap on unused previews: %v", last)
	}
}

func TestBeginRefusesUnknownAndSecondBatch(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	if _, err := s.begin(ctx, beginInput{BatchID: "unknown"}); err == nil {
		t.Fatal("began an unknown plan")
	}
	id := beginTestBatch(t, s, prepareInput{BrokerIDs: []string{"one"}})
	if id == "" {
		t.Fatal("no batch ID")
	}
	preview, err := s.prepare(ctx, prepareInput{BrokerIDs: []string{"two"}})
	if err != nil {
		t.Fatal(err)
	}
	approveTestPlan(t, s, preview["batch_id"].(string))
	if _, err := s.begin(ctx, beginInput{BatchID: preview["batch_id"].(string)}); err == nil {
		t.Fatal("began a second batch while one was active")
	}
}

func TestSendGuardRails(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	setMode := func(mode string, dryRun bool) {
		t.Helper()
		cfg, err := config.Load(s.opts.ConfigPath)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Options.SendMode, cfg.Options.DryRun = mode, dryRun
		if err := config.Save(s.opts.ConfigPath, cfg); err != nil {
			t.Fatal(err)
		}
		s.endBatch()
	}

	id := beginTestBatch(t, s, prepareInput{BrokerIDs: []string{"one"}})
	if _, err := s.send(ctx, sendInput{BatchID: id, BrokerID: "two"}); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("broker outside the batch: %v", err)
	}
	if out, err := s.send(ctx, sendInput{BatchID: id, BrokerID: "one"}); err != nil || out["sent"] != false || out["outcome"] != "skipped" || out["reason"] != "manual_send" {
		t.Fatalf("manual mode: %v %v", out, err)
	}

	setMode("auto", true)
	id = beginTestBatch(t, s, prepareInput{BrokerIDs: []string{"one"}})
	out, err := s.send(ctx, sendInput{BatchID: id, BrokerID: "one"})
	if err != nil || out["outcome"] != "dry_run" || out["sent"] != false {
		t.Fatalf("dry run: %v %v", out, err)
	}

	setMode("auto", false)
	id = beginTestBatch(t, s, prepareInput{BrokerIDs: []string{"one"}})
	release, ok, err := schedule.TryLock(filepath.Dir(s.opts.ConfigPath))
	if err != nil || !ok {
		t.Fatalf("could not take the send lock: %v", err)
	}
	defer release()
	if _, err := s.send(ctx, sendInput{BatchID: id, BrokerID: "one"}); err == nil || !strings.Contains(err.Error(), "another send cycle") {
		t.Fatalf("busy lock: %v", err)
	}
}

func TestToolsRefuseWithoutApprovedBatchOrConfig(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	none := openInput{BatchID: "nobatch", TaskID: "task:1"}
	for name, call := range map[string]func() error{
		"open_task":      func() error { _, err := s.openTask(ctx, none); return err },
		"observe_page":   func() error { _, err := s.observe(ctx, none); return err },
		"get_screenshot": func() error { _, err := s.screenshot(ctx, none); return err },
		"browser_action": func() error {
			_, err := s.act(ctx, actionInput{BatchID: "nobatch", TaskID: "task:1", Action: "click"})
			return err
		},
		"record_result": func() error {
			_, err := s.recordResult(ctx, resultInput{BatchID: "nobatch", TaskID: "task:1", Outcome: "progress"})
			return err
		},
		"retry_action": func() error {
			_, err := s.retry(ctx, retryInput{BatchID: "nobatch", TaskID: "task:1", ActionKey: "k", Reason: "r"})
			return err
		},
	} {
		if err := call(); err == nil {
			t.Errorf("%s worked without an approved batch", name)
		}
	}

	if err := os.Remove(s.opts.ConfigPath); err != nil {
		t.Fatal(err)
	}
	for name, call := range map[string]func() error{
		"status":       func() error { _, err := s.status(ctx, emptyInput{}); return err },
		"list_brokers": func() error { _, err := s.listBrokers(ctx, listInput{}); return err },
		"list_tasks":   func() error { _, err := s.listTasks(ctx, listInput{}); return err },
		"get_task":     func() error { _, err := s.getTask(ctx, taskInput{TaskID: "task:1"}); return err },
		"scan":         func() error { _, err := s.scan(ctx, emptyInput{}); return err },
		"unmatched":    func() error { _, err := s.listUnmatched(ctx, emptyInput{}); return err },
		"prepare":      func() error { _, err := s.prepare(ctx, prepareInput{BrokerIDs: []string{"one"}}); return err },
	} {
		if err := call(); err == nil {
			t.Errorf("%s worked without a config", name)
		}
	}
}

func TestCustomTemplateInPrepareAndSend(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	edit := func(mutate func(*config.Config)) {
		t.Helper()
		cfg, err := config.Load(s.opts.ConfigPath)
		if err != nil {
			t.Fatal(err)
		}
		mutate(cfg)
		if err := config.Save(s.opts.ConfigPath, cfg); err != nil {
			t.Fatal(err)
		}
	}

	edit(func(c *config.Config) { c.Options.Template, c.Options.CustomTemplate = "custom", "Dear {{.Nope" })
	if _, err := s.prepare(ctx, prepareInput{BrokerIDs: []string{"one"}}); err == nil || !strings.Contains(err.Error(), "invalid template") {
		t.Fatalf("prepare with a broken custom template: %v", err)
	}

	edit(func(c *config.Config) { c.Options.CustomTemplate = "Dear {{.BrokerName}}" })
	if _, err := s.prepare(ctx, prepareInput{BrokerIDs: []string{"one"}}); err != nil {
		t.Fatalf("prepare with a custom template: %v", err)
	}
}

func TestConfigDigestIgnoresSecretsAndNotices(t *testing.T) {
	s := testService(t)
	cfg, prof, db, err := s.load()
	if err != nil {
		t.Fatal(err)
	}
	plan := &batchPlan{ConfigDigest: configDigest(cfg, prof, db)}

	cfg.Email.SMTP.Password = "rotated"
	cfg.Options.NoticesSeen = append(cfg.Options.NoticesSeen, "some-notice")
	if err := config.Save(s.opts.ConfigPath, cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.checkConfig(plan); err != nil {
		t.Fatalf("a secret or notices_seen change killed the batch: %v", err)
	}

	edited, err := broker.LoadFromFile(cfg.Options.BrokerFile)
	if err != nil {
		t.Fatal(err)
	}
	edited.Brokers[0].Email = "elsewhere@evil.example"
	if err := edited.Save(cfg.Options.BrokerFile); err != nil {
		t.Fatal(err)
	}
	if _, err := s.checkConfig(plan); err == nil {
		t.Fatal("a changed broker email kept the batch valid")
	}
}

func TestConfigDigestCoversSendingAccount(t *testing.T) {
	s := testService(t)
	cfg, prof, db, err := s.load()
	if err != nil {
		t.Fatal(err)
	}
	base := configDigest(cfg, prof, db)
	for name, edit := range map[string]func(*config.Config){
		"host":     func(c *config.Config) { c.Email.SMTP.Host = "smtp.evil.example" },
		"port":     func(c *config.Config) { c.Email.SMTP.Port = 2525 },
		"username": func(c *config.Config) { c.Email.SMTP.Username = "someone-else" },
		"from":     func(c *config.Config) { c.Email.From = "other@evil.example" },
	} {
		c := *cfg
		edit(&c)
		if configDigest(&c, prof, db) == base {
			t.Errorf("a changed %s kept the digest", name)
		}
	}
	prof2 := prof
	prof2.AdvertisingIDs = []config.AdvertisingID{{Label: "phone", ID: "6d9f1f2e-7c34-4b4e-9a53-0c1f2d3e4a5b"}}
	if configDigest(cfg, prof2, db) != base {
		t.Error("an advertising ID changed the digest, so editing one would kill an approved batch")
	}
	c := *cfg
	c.Email.SMTP.Password = "rotated"
	if configDigest(&c, prof, db) != base {
		t.Error("a rotated password changed the digest")
	}
	c = *cfg
	c.Options.UpdateNotice = !c.Options.UpdateNotice
	if configDigest(&c, prof, db) != base {
		t.Error("the notice about new lists changed the digest")
	}
}

func TestEnglishCopyInPrepareAndDigest(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	cfg, err := config.Load(s.opts.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	db, err := broker.LoadFromFile(cfg.Options.BrokerFile)
	if err != nil {
		t.Fatal(err)
	}
	db.Brokers[0].Language = "de"
	if err := db.Save(cfg.Options.BrokerFile); err != nil {
		t.Fatal(err)
	}
	body := func() string {
		t.Helper()
		out, err := s.prepare(ctx, prepareInput{BrokerIDs: []string{"one"}})
		if err != nil {
			t.Fatal(err)
		}
		return out["emails"].([]map[string]any)[0]["body"].(string)
	}
	if strings.Contains(body(), "English version") {
		t.Error("the English copy is off by default")
	}
	cfg.Options.EnglishCopy = []string{"removal"}
	if err := config.Save(s.opts.ConfigPath, cfg); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body(), "English version") {
		t.Error("the preview of a translated letter lacks the English copy once switched on")
	}

	// switching it changes what an approved batch would send, so the batch must end
	cfg, prof, db2, err := s.load()
	if err != nil {
		t.Fatal(err)
	}
	plan := &batchPlan{ConfigDigest: configDigest(cfg, prof, db2)}
	cfg.Options.EnglishCopy = nil
	if err := config.Save(s.opts.ConfigPath, cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.checkConfig(plan); err == nil {
		t.Error("changing english_copy did not invalidate the approved batch")
	}
}
