// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"slices"
	"strings"
)

// navItem is a link of the main menu. Under lists the other addresses that
// belong to it, so its pages keep it marked.
type navItem struct {
	Href, Label string
	Under       []string
	Active      bool
}

var mainNav = []navItem{
	{Href: "/", Label: "Home"},
	{Href: "/todo", Label: "To do", Under: []string{"/tasks", "/pipeline", "/handoff"}},
	{Href: "/brokers", Label: "Brokers", Under: []string{"/send"}},
	{Href: "/accounts", Label: "Accounts"},
	{Href: "/settings", Label: "Settings"},
}

// subNavs are the tabs of a section, shown on exactly these pages.
var subNavs = [][]navItem{
	{{Href: "/todo", Label: "Needs you"}, {Href: "/todo/replies", Label: "Replies"}},
	{{Href: "/brokers", Label: "All brokers"}, {Href: "/brokers/requests", Label: "Requests"}, {Href: "/brokers/history", Label: "History"}},
}

func navFor(path string, accounts bool) []navItem {
	var out []navItem
	for _, n := range mainNav {
		if n.Href == "/accounts" && !accounts {
			continue
		}
		n.Active = path == n.Href || slices.ContainsFunc(append([]string{n.Href}, n.Under...), func(p string) bool {
			return p != "/" && (path == p || strings.HasPrefix(path, p+"/"))
		})
		out = append(out, n)
	}
	return out
}

func subNavFor(path string) []navItem {
	for _, tabs := range subNavs {
		if i := slices.IndexFunc(tabs, func(n navItem) bool { return n.Href == path }); i >= 0 {
			tabs = slices.Clone(tabs)
			tabs[i].Active = true
			return tabs
		}
	}
	return nil
}

// movedTo sends an address from before 4.0 to its page, filters included.
func movedTo(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		redirectWithQuery(w, r, path)
	}
}

// handlePipelineMoved splits the old Pipeline page: each of its views has a
// page of its own now.
func handlePipelineMoved(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	to := "/todo"
	switch view := q.Get("view"); {
	case view == "responses":
		to = "/todo/replies"
	case view == "requests" || view == "" && q.Get("status") != "":
		to = "/brokers/requests"
	}
	redirectWithQuery(w, r, to)
}

func redirectWithQuery(w http.ResponseWriter, r *http.Request, path string) {
	q := r.URL.Query()
	q.Del("view")
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	http.Redirect(w, r, path, http.StatusFound) //nolint:gosec // every caller passes a fixed local path; only the query comes from the request
}
