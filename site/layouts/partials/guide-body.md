{{- /* The body of a "how to opt out" page; data comes from `delistd guides` (site/data/guides.json).
A text template rendered as Markdown with raw HTML on, so broker free text gets "<" escaped:
notes like "11880-<trade>.com" would otherwise be swallowed as tags. Only "<", so quotes still
get typographer curls. */ -}}
**{{ replace .name "<" "&lt;" }}** is a {{ .category_title }} data broker{{ if .where }} ({{ .where }}){{ else if eq .region "eu" }} (EU){{ else if eq .region "us" }} (US){{ end }}.
{{ with .notes }}
> {{ replace . "<" "&lt;" }}
{{ end }}

## At a glance

- **Type:** {{ .category_label }}
- **Law that applies:** {{ .law }}
- **How to opt out:** {{ .route }}
- **Response deadline:** {{ .timeline }}
{{- if .parent }}
- **Operated by:** {{ replace .parent "<" "&lt;" }}{{ with .hq }}, {{ replace . "<" "&lt;" }}{{ end }}
{{- else if .hq }}
- **Based in:** {{ replace .hq "<" "&lt;" }}
{{- end }}
{{- with .holds }}
- **Data they say they hold:** {{ replace . "<" "&lt;" }}
{{- end }}
{{- if .verification }}
- **Identity check:** {{ replace .verification "<" "&lt;" }}
{{- else if .needs_id }}
- **Identity check:** expect to be asked for proof of identity
{{- end }}
{{- with .response_time }}
- **Response time in their policy:** {{ replace . "<" "&lt;" }}
{{- end }}

## Opt out

{{ with .scope }}> **Who this applies to:** {{ replace . "<" "&lt;" }}

{{ end -}}
{{ if .opt_out_url -}}
1. Go to **[{{ replace .opt_out_url "<" "&lt;" }}]({{ .opt_out_url }})**.
2. Follow their removal / suppression process. You may need to confirm by email or verify your identity.
{{ with .email }}3. If the form fails, email **{{ replace . "<" "&lt;" }}**{{ if or $.gdpr $.ccpa }} with the request below{{ end }}.
{{ end -}}
{{ else if .email -}}
Email **{{ replace .email "<" "&lt;" }}**{{ if or .gdpr .ccpa }} with the request below{{ end }}.
{{ else -}}
No public opt-out URL or email is on file for this broker yet. Try their website's privacy page, or contact them and cite the laws below.
{{ end }}
{{ if or .gdpr .ccpa }}
<details>
<summary>Request letter templates</summary>
{{ with .gdpr }}
### GDPR request (EU/EEA residents)

```
{{ . }}
```
{{ end }}
{{ with .ccpa }}
### CCPA request (California residents)

```
{{ . }}
```
{{ end }}
</details>
{{ end }}
{{ with .local_law }}
{{ replace . "<" "&lt;" }}
{{ end }}
{{ with .category_intro }}
## About {{ lower $.category_label }}s

{{ . }}
{{ end }}
{{ with .sources }}
## Sources

Facts above come from the broker's own pages{{ with $.researched }}, read on {{ . }}{{ end }}:

{{ range . }}- <{{ replace (replace . "<" "%3C") ">" "%3E" }}>
{{ end }}{{ end }}
{{ with .related }}
## Related guides

{{ range . }}- [How to opt out of {{ replace .name "<" "&lt;" }}](/brokers/{{ .id }}/)
{{ end }}{{ end }}
## Related reading

- [Sending a GDPR Article 17 request](/guides/sending-a-gdpr-article-17-request/)
- [When a broker ignores you](/guides/when-a-broker-ignores-you/)
- [Opting out of advertising data brokers](/guides/opting-out-of-advertising-data-brokers/)
- [All brokers Delistd covers](/brokers/)

---

*Fill in the bracketed placeholders before sending. [Delistd](https://github.com/drumandbytes/delistd) can send this and track the reply for you, or you can send it yourself.*
