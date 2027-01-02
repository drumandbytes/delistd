// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package browser

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// FormField is one input, select or textarea on an opt-out form.
type FormField struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Type     string `json:"type"` // text, email, tel, file, checkbox, radio, select, textarea
	Required bool   `json:"required"`
}

// FormInspection is what checkform found, without filling or submitting
// anything. It reports what the page asks for so a person can decide whether a
// form is worth starting before they hand over any details.
type FormInspection struct {
	URL                    string      `json:"url"`
	Builder                string      `json:"builder"` // "OneTrust", "Google Forms", "HTML form", "unknown"
	HasForm                bool        `json:"has_form"`
	Fields                 []FormField `json:"fields"`
	NeedsID                bool        `json:"needs_id"`                 // a file upload or ID wording
	NeedsEmailConfirmation bool        `json:"needs_email_confirmation"` // a later email step
	Note                   string      `json:"note"`
}

// FormInspector fetches an opt-out form and describes it. It uses the same
// guards as the confirmation handler: public addresses only, HTTPS only, and
// (when broker domains are set) no redirect off the broker's own domains.
type FormInspector struct {
	client        *http.Client
	brokerDomains []string
}

// NewFormInspector builds an inspector that trusts brokerDomains and their
// subdomains. Pass nil to skip the domain check (a bare --url with no broker).
func NewFormInspector(brokerDomains []string) *FormInspector {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = (&net.Dialer{Timeout: 30 * time.Second, Control: dialPublicOnly}).DialContext
	return &FormInspector{
		client:        &http.Client{Timeout: 30 * time.Second, Transport: transport},
		brokerDomains: brokerDomains,
	}
}

// idPhrases mark a form that wants a government ID or photo, which a person
// usually does not want to hand over and which many brokers only demand to
// stall a request.
var idPhrases = []string{
	"government-issued", "government issued", "photo id", "photo identification",
	"driver's license", "drivers license", "driving licence", "passport",
	"upload your id", "copy of your id", "proof of identity", "identity document",
	"selfie", "upload a photo",
}

// emailConfirmPhrases mark a form that answers with an email step rather than
// finishing on the page.
var emailConfirmPhrases = []string{
	"confirmation email", "verification email", "confirm your email",
	"verify your email", "check your inbox", "check your email",
	"we will send you an email", "we'll send you an email", "link to confirm",
}

// Inspect fetches formURL and reports what it asks for. It never submits or
// fills anything.
func (fi *FormInspector) Inspect(formURL string) (*FormInspection, error) {
	res := &FormInspection{URL: formURL, Builder: "unknown"}

	if len(fi.brokerDomains) > 0 {
		ok, domain, err := matchesAllowedDomain(formURL, fi.brokerDomains)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("domain %s is not a known broker domain", domain)
		}
	}

	req, err := http.NewRequest(http.MethodGet, formURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	if err := requireHTTPS(req.URL); err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	// Redirects must stay on the broker's domains, like a confirmation link, so
	// the request can't be bounced to a third party.
	client := *fi.client
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return errTooManyRedirects
		}
		if err := requireHTTPS(next.URL); err != nil {
			return err
		}
		if len(fi.brokerDomains) > 0 {
			ok, domain, err := matchesAllowedDomain(next.URL.String(), fi.brokerDomains)
			if err != nil {
				return fmt.Errorf("redirect validation failed: %w", err)
			}
			if !ok {
				return fmt.Errorf("redirect to disallowed domain %s blocked", domain)
			}
		}
		return nil
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxConfirmBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	parseFormHTML(string(body), res)
	return res, nil
}

// parseFormHTML fills res from raw HTML. Exposed-via-package for tests.
func parseFormHTML(body string, res *FormInspection) {
	lower := strings.ToLower(body)
	res.Builder = detectBuilder(lower)
	res.NeedsID = containsAny(lower, idPhrases)
	res.NeedsEmailConfirmation = containsAny(lower, emailConfirmPhrases)

	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		res.Note = "could not parse the page as HTML; JavaScript or a later step may ask for more"
		return
	}
	labels := collectLabels(doc)
	var fields []FormField
	var inForm bool
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "form":
				inForm = true
			case "input", "select", "textarea":
				if f, ok := fieldFromNode(n, labels); ok {
					fields = append(fields, f)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	res.HasForm = inForm || len(fields) > 0
	res.Fields = fields
	// a file input is an ID upload in all but name on these forms
	for _, f := range fields {
		if f.Type == "file" {
			res.NeedsID = true
		}
	}
	switch {
	case res.Builder == "Google Forms":
		res.Note = "Google Form: fields are rendered by JavaScript, so they may not all be listed here. Open it to see the full form."
	case !res.HasForm:
		res.Note = "could not identify a form on this page; it may be built by JavaScript or be the wrong URL"
	default:
		res.Note = "JavaScript or a later step may still ask for more than is listed here"
	}
}

func detectBuilder(lowerHTML string) string {
	switch {
	case strings.Contains(lowerHTML, "onetrust") || strings.Contains(lowerHTML, "otbanner") || strings.Contains(lowerHTML, "data-ot-"):
		return "OneTrust"
	case strings.Contains(lowerHTML, "docs.google.com/forms") || strings.Contains(lowerHTML, "fb_public_load_data_") || strings.Contains(lowerHTML, "freebirdform"):
		return "Google Forms"
	case strings.Contains(lowerHTML, "<form"):
		return "HTML form"
	default:
		return "unknown"
	}
}

// collectLabels maps a control id to its <label for=id> text.
func collectLabels(root *html.Node) map[string]string {
	labels := map[string]string{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "label" {
			if forID := attr(n, "for"); forID != "" {
				labels[forID] = strings.TrimSpace(textOf(n))
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	return labels
}

func fieldFromNode(n *html.Node, labels map[string]string) (FormField, bool) {
	typ := strings.ToLower(attr(n, "type"))
	switch n.Data {
	case "select":
		typ = "select"
	case "textarea":
		typ = "textarea"
	case "input":
		if typ == "" {
			typ = "text"
		}
		// hidden and submit/button inputs aren't things a person fills in
		if typ == "hidden" || typ == "submit" || typ == "button" || typ == "image" || typ == "reset" {
			return FormField{}, false
		}
	}
	name := attr(n, "name")
	if name == "" {
		name = attr(n, "id")
	}
	label := labels[attr(n, "id")]
	if label == "" {
		label = attr(n, "aria-label")
	}
	if label == "" {
		label = attr(n, "placeholder")
	}
	if name == "" && label == "" {
		return FormField{}, false
	}
	_, required := findAttr(n, "required")
	return FormField{Name: name, Label: strings.TrimSpace(label), Type: typ, Required: required}, true
}

func attr(n *html.Node, key string) string {
	v, _ := findAttr(n, key)
	return v
}

func findAttr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val, true
		}
	}
	return "", false
}

func textOf(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(b.String()), " ")
}
