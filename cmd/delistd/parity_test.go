// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// The rule (docs/ui-cli-parity.md): choosing the CLI or the web UI must never
// limit what a person can do. Interaction may differ, capability may not.
//
// This test walks every command and flag of the CLI. Each command must say where
// the web UI does the same (web) or why only the CLI does (oneSided), and every
// flag the web UI does not offer must be listed in oneSidedFlags with a reason.
// A new command or flag fails here until someone decides which it is.
type parity struct {
	// web lists where the web UI does it. "METHOD /path" entries are checked
	// against internal/web/routes.go; anything else (a page, a Settings card)
	// is a human-readable pointer.
	web []string
	// oneSided is the reason only the CLI does it; set it instead of web.
	oneSided string
}

var commandParity = map[string]parity{
	"delistd brokers add":           {web: []string{"POST /brokers/new"}},
	"delistd audit-brokers":         {oneSided: "list maintenance for the repository, not an end-user task"},
	"delistd auto":                  {web: []string{"POST /settings/automation", "Settings > Automation: Run now"}},
	"delistd bounces clear":         {web: []string{"POST /api/inbox/bounces", "POST /api/inbox/bounces/clear"}},
	"delistd complaint":             {web: []string{"GET /export/complaints.zip", "History page: complaint form"}},
	"delistd config":                {web: []string{"Settings (every config key has a field: internal/web/config_parity_test.go)"}},
	"delistd config add":            {web: []string{"Settings"}},
	"delistd config get":            {web: []string{"Settings"}},
	"delistd config list":           {web: []string{"Settings"}},
	"delistd config rm":             {web: []string{"Settings"}},
	"delistd config secret":         {web: []string{"POST /settings/inbox", "Settings > Email"}},
	"delistd config set":            {web: []string{"Settings"}},
	"delistd confirm":               {web: []string{"POST /api/pipeline/responses/{responseID}/confirm", "POST /api/confirm-pending"}},
	"delistd draft":                 {web: []string{"GET /export/drafts.zip", "GET /brokers/{brokerID}/email"}},
	"delistd export":                {web: []string{"GET /export", "History page: export form"}},
	"delistd fill":                  {oneSided: "drives Chrome on this machine (CLI or MCP); the Tasks and Forms pages guide a person through the same forms by hand"},
	"delistd guides":                {oneSided: "generates the website's guide data from a source checkout; repository tooling"},
	"delistd healthcheck":           {oneSided: "a container probe that starts nothing a person uses"},
	"delistd history":               {web: []string{"Settings > Danger Zone"}},
	"delistd history clear":         {web: []string{"DELETE /api/history"}},
	"delistd history delete-failed": {web: []string{"DELETE /api/history/failed"}},
	"delistd init":                  {web: []string{"the /setup wizard"}},
	"delistd listed":                {web: []string{"GET /brokers", "Brokers page: Check if listed"}},
	"delistd listed mark":           {web: []string{"POST /api/brokers/{brokerID}/listing-check"}},
	"delistd brokers":               {web: []string{"GET /brokers"}},
	"delistd bounces":               {web: []string{"GET /pipeline"}},
	"delistd brokers list":          {web: []string{"GET /brokers", "GET /api/brokers"}},
	"delistd bounces mark":          {web: []string{"POST /api/brokers/{brokerID}/mark-bounced"}},
	"delistd mark-sent":             {web: []string{"POST /api/brokers/{brokerID}/mark-sent", "POST /api/mark-sent"}},
	"delistd mcp":                   {oneSided: "starts the agent server, the other surface"},
	"delistd mcp approve":           {web: []string{"POST /automation/approve"}},
	"delistd mcp pending":           {web: []string{"GET /automation"}},
	"delistd monitor":               {web: []string{"POST /api/inbox/scan", "POST /api/inbox/rescan", "POST /api/inbox/reclassify", "POST /api/inbox/unmatched", "POST /api/inbox/unmatched/attach"}},
	"delistd oauth":                 {web: []string{"POST /oauth/start"}},
	"delistd oauth login":           {web: []string{"POST /oauth/start", "GET /oauth/status"}},
	"delistd passphrase":            {web: []string{"POST /settings/passphrase"}},
	"delistd passphrase clear":      {web: []string{"POST /settings/passphrase"}},
	"delistd passphrase set":        {web: []string{"POST /settings/passphrase"}},
	"delistd pipeline":              {web: []string{"GET /", "GET /pipeline"}},
	"delistd pipeline requests":     {web: []string{"GET /history"}},
	"delistd pipeline form":         {web: []string{"POST /forms/{brokerID}/complete", "POST /forms/{brokerID}/skip"}},
	"delistd pipeline reply-adid":   {web: []string{"POST /pipeline/responses/{responseID}/reply-adid"}},
	"delistd pipeline refuse-id":    {web: []string{"POST /pipeline/responses/{responseID}/refuse-id"}},
	"delistd pipeline replies":      {web: []string{"GET /api/pipeline/responses"}},
	"delistd pipeline review":       {web: []string{"POST /api/pipeline/responses/{responseID}/reviewed", "POST /api/pipeline/responses/{responseID}/type"}},
	"delistd pipeline task":         {web: []string{"POST /tasks/{taskID}/complete", "POST /tasks/{taskID}/skip"}},
	"delistd pipeline tasks":        {web: []string{"GET /tasks"}},
	"delistd profile":               {web: []string{"Settings > Profiles"}},
	"delistd profile add":           {web: []string{"POST /settings/profiles/new"}},
	"delistd profile edit":          {web: []string{"POST /settings/profiles/{profileID}/edit"}},
	"delistd profile list":          {web: []string{"Settings > Profiles"}},
	"delistd profile remove":        {web: []string{"POST /settings/profiles/{profileID}/delete"}},
	"delistd schedule":              {web: []string{"POST /settings/automation"}},
	"delistd schedule install":      {web: []string{"POST /settings/automation"}},
	"delistd schedule remove":       {web: []string{"POST /settings/automation"}},
	"delistd schedule status":       {web: []string{"GET /settings", "Settings > Automation: Installed, Last run, Next run"}},
	"delistd send":                  {web: []string{"POST /api/send-all", "POST /api/send/{brokerID}", "POST /api/send-preview"}},
	"delistd serve":                 {oneSided: "starts the web UI, the other surface"},
	"delistd social":                {web: []string{"GET /accounts", "POST /accounts/{platformID}/mark", "POST /accounts/{platformID}/email"}},
	"delistd test-email":            {web: []string{"POST /setup/test/send"}},
	"delistd update":                {web: []string{"POST /settings/brokers/update"}},
	"delistd validate-brokers":      {oneSided: "list maintenance for the repository, not an end-user task"},
}

// oneSidedFlags are flags of a command the web UI covers that the web UI itself
// does not offer, each with the reason.
var oneSidedFlags = map[string]string{
	"delistd auto --every":                "a custom foreground-loop interval; the web UI offers the intervals that divide a day (schedule.interval_hours)",
	"delistd confirm --url":               "opens an arbitrary link; the web UI opens only links a stored reply carried",
	"delistd confirm --validate-domain":   "a safety override; skipping the broker-domain check is never one click in the web UI",
	"delistd listed --format":             "machine-readable output of the same list; the Brokers page is the readable form",
	"delistd monitor --watch":             "a long-lived live watch; the web UI scans on demand and the scheduler scans hourly",
	"delistd pipeline refuse-id --reset":  "frees a stuck claim after a timed-out send; a rare repair, not a click in the web UI",
	"delistd pipeline reply-adid --reset": "frees a stuck claim after a timed-out send; a rare repair, not a click in the web UI",
	"delistd send --list":                 "a one-run list override; Settings > options.broker_list gives the same capability",
	"delistd pipeline requests --limit":   "the History page shows the newest 1000 requests; the export holds the whole history",
	"delistd update --url":                "a user-chosen list source is a trust risk; the web UI fetches only the official address",
}

// persistent flags that every command shares are the web UI's profile switch and Settings.
var globalFlags = map[string]bool{"brokers": true, "config": true, "profile": true, "help": true, "version": true}

func walkCommands(c *cobra.Command, fn func(path string, c *cobra.Command, flags []string)) {
	var flags []string
	c.LocalFlags().VisitAll(func(f *pflag.Flag) {
		if !globalFlags[f.Name] {
			flags = append(flags, f.Name)
		}
	})
	// a group's own persistent flags (history --yes) belong to it
	c.PersistentFlags().VisitAll(func(f *pflag.Flag) {
		if !globalFlags[f.Name] && !contains(flags, f.Name) {
			flags = append(flags, f.Name)
		}
	})
	sort.Strings(flags)
	fn(c.CommandPath(), c, flags)
	for _, s := range c.Commands() {
		if s.Name() == "help" || s.Name() == "completion" || s.Deprecated != "" {
			continue
		}
		walkCommands(s, fn)
	}
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func TestEveryCommandHasAWebCounterpartOrAReason(t *testing.T) {
	seen := map[string]bool{}
	seenFlags := map[string]bool{}
	walkCommands(newRootCmd(), func(path string, c *cobra.Command, flags []string) {
		if path == "delistd" {
			return // the bare command starts the web UI
		}
		seen[path] = true
		p, ok := commandParity[path]
		if !ok {
			t.Errorf("%q is not in commandParity: say where the web UI does it, or why only the CLI can", path)
			return
		}
		if (len(p.web) == 0) == (p.oneSided == "") {
			t.Errorf("%q needs exactly one of web and oneSided", path)
		}
		for _, f := range flags {
			seenFlags[path+" --"+f] = true
		}
	})
	for path := range commandParity {
		if !seen[path] {
			t.Errorf("commandParity has %q, which is no longer a command: remove it", path)
		}
	}
	for key, why := range oneSidedFlags {
		if !seenFlags[key] {
			t.Errorf("oneSidedFlags has %q, which is no longer a flag: remove it", key)
		}
		if why == "" {
			t.Errorf("oneSidedFlags %q needs a reason", key)
		}
	}
}

// coveredFlags pins every flag of a command the web UI covers, so adding a flag
// forces the same decision as adding a command: offer it in the web UI and list
// it here, or list it in oneSidedFlags with the reason.
var coveredFlags = map[string][]string{
	"delistd brokers add":         {"category", "email", "name", "opt-out-url", "region", "website"},
	"delistd bounces clear":       {"days", "include-unverified", "remove"},
	"delistd complaint":           {"lang", "output"},
	"delistd confirm":             {"broker", "dry-run", "pending"},
	"delistd draft":               {"category", "output", "region"},
	"delistd export":              {"format", "output", "since"},
	"delistd history":             {"yes"},
	"delistd history clear":       {"what"},
	"delistd brokers list":        {"all-countries", "category", "missing-email", "region", "search"},
	"delistd listed mark":         {"listed", "not-found", "note", "unsure"},
	"delistd bounces mark":        {"note"},
	"delistd mark-sent":           {"category", "dry-run", "region"},
	"delistd monitor":             {"days", "reclassify", "unmatched", "attach", "broker"},
	"delistd oauth login":         {"client-id", "email"},
	"delistd passphrase set":      {"yes"},
	"delistd pipeline replies":    {"limit", "needs-review", "search", "type"},
	"delistd pipeline refuse-id":  {"send"},
	"delistd pipeline reply-adid": {"label", "send"},
	"delistd pipeline review":     {"type"},
	"delistd pipeline tasks":      {"all"},
	"delistd auto":                {"once"},
	"delistd profile add": {"address", "city", "country", "date-of-birth", "email", "first-name", "id", "imap-host", "imap-port", "last-name",
		"mail-address", "mail-password-stdin", "mail-provider", "mail-remove", "mail-username", "middle-name", "national-id", "nationality", "other-emails", "other-names",
		"other-phones", "phone", "previous-addresses", "smtp-host", "smtp-port", "state", "zip"},
	"delistd profile edit": {"address", "city", "country", "date-of-birth", "email", "first-name", "imap-host", "imap-port", "last-name",
		"mail-address", "mail-password-stdin", "mail-provider", "mail-remove", "mail-username", "middle-name", "national-id", "nationality", "other-emails", "other-names",
		"other-phones", "phone", "previous-addresses", "smtp-host", "smtp-port", "state", "zip"},
	"delistd send":       {"broker", "category", "dry-run", "exclude", "ignore-daily-limit", "manual", "region", "resend", "status"},
	"delistd social":     {"all", "category", "country", "email", "login", "mark", "mine", "send", "sent"},
	"delistd test-email": {"to"},
	"delistd update":     {"check", "force"},
}

func TestEveryFlagIsCoveredOrExplained(t *testing.T) {
	walkCommands(newRootCmd(), func(path string, c *cobra.Command, flags []string) {
		if path == "delistd" || commandParity[path].oneSided != "" {
			return
		}
		for _, f := range flags {
			key := path + " --" + f
			if _, ok := oneSidedFlags[key]; ok {
				continue
			}
			if !contains(coveredFlags[path], f) {
				t.Errorf("%s: flag --%s is neither in coveredFlags (the web UI offers it) nor oneSidedFlags (with a reason)", path, f)
			}
		}
	})
	for path, fl := range coveredFlags {
		found := false
		walkCommands(newRootCmd(), func(p string, c *cobra.Command, flags []string) {
			if p != path {
				return
			}
			found = true
			for _, f := range fl {
				if !contains(flags, f) {
					t.Errorf("coveredFlags lists %s --%s, which no longer exists", path, f)
				}
			}
		})
		if !found {
			t.Errorf("coveredFlags lists %q, which is no longer a command", path)
		}
	}
}

// Every "METHOD /path" the map names must still be a route, so a renamed or
// deleted handler cannot leave the map claiming a counterpart that is gone.
func TestParityRoutesExist(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "internal", "web", "routes.go"))
	if err != nil {
		t.Fatal(err)
	}
	routes := string(src)
	for cmdPath, p := range commandParity {
		for _, w := range p.web {
			method, path, ok := strings.Cut(w, " ")
			if !ok || (method != "GET" && method != "POST" && method != "DELETE") || !strings.HasPrefix(path, "/") {
				continue // a page or a Settings card, named for people
			}
			found := false
			for _, cand := range []string{path, strings.TrimPrefix(path, "/api"), strings.TrimPrefix(path, "/setup")} {
				if cand != "" && strings.Contains(routes, `"`+cand+`"`) {
					found = true
				}
			}
			if !found {
				t.Errorf("%s: %s is not a route in internal/web/routes.go", cmdPath, w)
			}
		}
	}
}

// docs/ui-cli-parity.md names every one-sided command and flag.
func TestParityDocNamesTheOneSidedItems(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "ui-cli-parity.md"))
	if err != nil {
		t.Fatal(err)
	}
	for path, p := range commandParity {
		if p.oneSided == "" {
			continue
		}
		name := strings.TrimPrefix(path, "delistd ")
		if !strings.Contains(string(doc), "`"+name) {
			t.Errorf("docs/ui-cli-parity.md does not mention the one-sided command %q", name)
		}
	}
	for key := range oneSidedFlags {
		flag := key[strings.LastIndex(key, " --")+1:]
		if !strings.Contains(string(doc), flag) {
			t.Errorf("docs/ui-cli-parity.md does not mention the one-sided flag %q (%s)", flag, key)
		}
	}
}

// Why a command has no MCP tool. An agent finishes removal tasks inside a batch
// a person approved; anything that widens what it may do stays with the person.
const (
	mcpSettings = "settings and profiles decide what an agent may do and send"
	mcpPerson   = "a person's own judgement, mark or approval"
	mcpRecords  = "reports and records for the person, not a step of a removal task"
	mcpSetup    = "setup, scheduling or another surface"
	mcpRepo     = "repository tooling"
)

// mcpParity gives each command its MCP tools, or the reason there are none.
var mcpParity = map[string]struct {
	tools []string
	none  string
}{
	"delistd brokers list":   {tools: []string{"list_brokers"}},
	"delistd confirm":        {tools: []string{"open_task", "observe_page", "record_result"}},
	"delistd draft":          {tools: []string{"prepare_batch"}},
	"delistd fill":           {tools: []string{"open_task", "observe_page", "get_screenshot", "browser_action", "record_result"}},
	"delistd monitor":        {tools: []string{"scan_inbox", "list_unmatched_replies"}},
	"delistd pipeline":       {tools: []string{"get_status"}},
	"delistd pipeline task":  {tools: []string{"record_result"}},
	"delistd pipeline form":  {tools: []string{"record_result"}},
	"delistd pipeline tasks": {tools: []string{"list_tasks", "get_task"}},
	"delistd send":           {tools: []string{"prepare_batch", "begin_batch", "send_email", "retry_action", "end_batch"}},
	"delistd update":         {tools: []string{"check_list_update"}},

	"delistd brokers":               {none: mcpRecords},
	"delistd brokers add":           {none: mcpSettings},
	"delistd config":                {none: mcpSettings},
	"delistd config add":            {none: mcpSettings},
	"delistd config get":            {none: mcpSettings},
	"delistd config list":           {none: mcpSettings},
	"delistd config rm":             {none: mcpSettings},
	"delistd config secret":         {none: mcpSettings},
	"delistd config set":            {none: mcpSettings},
	"delistd oauth":                 {none: mcpSettings},
	"delistd oauth login":           {none: mcpSettings},
	"delistd passphrase":            {none: mcpSettings},
	"delistd passphrase clear":      {none: mcpSettings},
	"delistd passphrase set":        {none: mcpSettings},
	"delistd profile":               {none: mcpSettings},
	"delistd profile add":           {none: mcpSettings},
	"delistd profile edit":          {none: mcpSettings},
	"delistd profile list":          {none: mcpSettings},
	"delistd profile remove":        {none: mcpSettings},
	"delistd bounces":               {none: mcpPerson},
	"delistd bounces clear":         {none: mcpPerson},
	"delistd bounces mark":          {none: mcpPerson},
	"delistd history":               {none: mcpPerson},
	"delistd history clear":         {none: mcpPerson},
	"delistd history delete-failed": {none: mcpPerson},
	"delistd listed":                {none: mcpPerson},
	"delistd listed mark":           {none: mcpPerson},
	"delistd mark-sent":             {none: mcpPerson},
	"delistd mcp approve":           {none: mcpPerson},
	"delistd mcp pending":           {none: mcpPerson},
	"delistd pipeline refuse-id":    {none: mcpPerson},
	"delistd pipeline reply-adid":   {none: mcpPerson},
	"delistd pipeline review":       {none: mcpPerson},
	"delistd social":                {none: mcpPerson},
	"delistd complaint":             {none: mcpRecords},
	"delistd export":                {none: mcpRecords},
	"delistd pipeline replies":      {none: mcpRecords},
	"delistd pipeline requests":     {none: mcpRecords},
	"delistd auto":                  {none: mcpSetup},
	"delistd healthcheck":           {none: mcpSetup},
	"delistd init":                  {none: mcpSetup},
	"delistd mcp":                   {none: mcpSetup},
	"delistd schedule":              {none: mcpSetup},
	"delistd schedule install":      {none: mcpSetup},
	"delistd schedule remove":       {none: mcpSetup},
	"delistd schedule status":       {none: mcpSetup},
	"delistd serve":                 {none: mcpSetup},
	"delistd test-email":            {none: mcpSetup},
	"delistd audit-brokers":         {none: mcpRepo},
	"delistd guides":                {none: mcpRepo},
	"delistd validate-brokers":      {none: mcpRepo},
}

// Every command says which MCP tools do the same or why none does, and every
// tool belongs to a command, so none of the three surfaces drifts unnoticed.
func TestEveryCommandHasMCPToolsOrAReason(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "internal", "mcpserver", "testdata", "surface.golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	unused := map[string]bool{}
	for _, m := range regexp.MustCompile(`\bregister\(s, "([a-z_]+)"`).FindAllStringSubmatch(mcpSource(t), -1) {
		unused[m[1]] = true
		if !strings.Contains(string(raw), `"`+m[1]+`"`) {
			t.Errorf("tool %s is not in the golden file", m[1])
		}
	}
	known := maps.Clone(unused)
	seen := map[string]bool{}
	walkCommands(newRootCmd(), func(path string, _ *cobra.Command, _ []string) {
		if path == "delistd" {
			return
		}
		seen[path] = true
		p, ok := mcpParity[path]
		if !ok || (len(p.tools) == 0) == (p.none == "") {
			t.Errorf("%q needs MCP tools or a reason in mcpParity", path)
		}
		for _, tool := range p.tools {
			if !known[tool] {
				t.Errorf("%q names the MCP tool %q, which does not exist", path, tool)
			}
			delete(unused, tool)
		}
	})
	for path := range mcpParity {
		if !seen[path] {
			t.Errorf("mcpParity has %q, which is no longer a command: remove it", path)
		}
	}
	for tool := range unused {
		t.Errorf("no command names the MCP tool %q", tool)
	}
}

func mcpSource(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("..", "..", "internal", "mcpserver", "server.go"))
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}
