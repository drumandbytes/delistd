{{- /* The body of a "how to opt out" page, in any language: the data is site/data/guides.json (written by
`delistd guides`), every sentence comes from the page language's i18n file. guide-pages.html adds to the dict:
letter (GDPR letter: localized, or the English one when the language has none), letter_en, ccpa_here, scope_here,
where_here, is_en, related, reading, english_url.
A text template rendered as Markdown with raw HTML on, so broker free text gets "<" escaped: notes like
"11880-<trade>.com" would otherwise be swallowed as tags. Only "<", so quotes still get typographer curls.
Broker free text (notes, holds, ...) is the broker's own English words and stays English. */ -}}
{{- $n := replace .name "<" "&lt;" -}}
{{- $cat := i18n (printf "cat_%s" (replace .category "-" "_")) -}}
{{- $key := replace .category "-" "_" -}}
{{ if not .is_en }}> {{ i18n "guide_translation_notice" (dict "Link" .english_url) }}

{{ end -}}
{{ if .where_here }}{{ i18n "guide_intro_where" (dict "Name" $n "Where" .where_here "Category" $cat) }}{{ else if eq .region "eu" }}{{ i18n "guide_intro_eu" (dict "Name" $n "Category" $cat) }}{{ else if eq .region "us" }}{{ i18n "guide_intro_us" (dict "Name" $n "Category" $cat) }}{{ else }}{{ i18n "guide_intro" (dict "Name" $n "Category" $cat) }}{{ end }}
{{ with .notes }}
> {{ replace . "<" "&lt;" }}
{{ end }}

## {{ i18n "guide_h_glance" }}

{{ with i18n (printf "guide_type_%s" $key) }}- **{{ i18n "guide_type" }}:** {{ . }}
{{ end -}}
- **{{ i18n "guide_law" }}:** {{ if eq .window "other" }}{{ .law }}{{ else }}{{ i18n (printf "guide_law_%s" .window) }}{{ end }}
- **{{ i18n "guide_route" }}:** {{ i18n (printf "guide_route_%s" .route_kind) }}
- **{{ i18n "guide_deadline" }}:** {{ i18n (printf "guide_tl_%s" .window) }}
{{- if .parent }}
- **{{ i18n "guide_operated_by" }}:** {{ replace .parent "<" "&lt;" }}{{ with .hq }}, {{ replace . "<" "&lt;" }}{{ end }}
{{- else if .hq }}
- **{{ i18n "guide_based_in" }}:** {{ replace .hq "<" "&lt;" }}
{{- end }}
{{- with .holds }}
- **{{ i18n "guide_holds" }}:** {{ replace . "<" "&lt;" }}
{{- end }}
{{- if .verification }}
- **{{ i18n "guide_identity" }}:** {{ replace .verification "<" "&lt;" }}
{{- else if .needs_id }}
- **{{ i18n "guide_identity" }}:** {{ i18n "guide_identity_expect" }}
{{- end }}
{{- with .response_time }}
- **{{ i18n "guide_response_time" }}:** {{ replace . "<" "&lt;" }}
{{- end }}

## {{ i18n "guide_h_optout" }}

{{ with .scope_here }}> **{{ i18n "guide_who" }}** {{ replace . "<" "&lt;" }}

{{ end -}}
{{ $letterNote := or .letter .ccpa_here -}}
{{ if .opt_out_url -}}
1. {{ i18n "guide_step1" (dict "URL" (replace .opt_out_url "<" "&lt;") "Link" .opt_out_url) }}
2. {{ i18n "guide_step2" }}
{{ with .email }}3. {{ if $letterNote }}{{ i18n "guide_step3_letter" (dict "Email" (replace . "<" "&lt;")) }}{{ else }}{{ i18n "guide_step3" (dict "Email" (replace . "<" "&lt;")) }}{{ end }}
{{ end -}}
{{ else if .email -}}
{{ if $letterNote }}{{ i18n "guide_email_only_letter" (dict "Email" (replace .email "<" "&lt;")) }}{{ else }}{{ i18n "guide_email_only" (dict "Email" (replace .email "<" "&lt;")) }}{{ end }}
{{ else -}}
{{ i18n "guide_none" }}
{{ end }}
{{ if $letterNote }}
<details>
<summary>{{ i18n "guide_letters" }}</summary>
{{ with .letter }}
### {{ i18n "guide_letter_gdpr" }}
{{ if $.letter_en }}
{{ i18n "guide_letter_english" }}
{{ end }}
```
{{ . }}
```
{{ end }}
{{ with .ccpa_here }}
### {{ i18n "guide_letter_ccpa" }}

```
{{ . }}
```
{{ end }}
</details>
{{ end }}
{{ with .local_law }}
{{ replace . "<" "&lt;" }}
{{ end }}
{{ with i18n (printf "guide_cat_%s" $key) }}
## {{ i18n "guide_h_about" }}

{{ . }}
{{ end }}
{{ with .sources }}
## {{ i18n "guide_h_sources" }}

{{ if $.researched }}{{ i18n "guide_sources_date" (dict "Date" $.researched) }}{{ else }}{{ i18n "guide_sources" }}{{ end }}

{{ range . }}- <{{ replace (replace . "<" "%3C") ">" "%3E" }}>
{{ end }}{{ end }}
{{ with .related }}
## {{ i18n "guide_h_related" }}

{{ range . }}- [{{ i18n "guide_title" (dict "Name" (replace .name "<" "&lt;")) }}]({{ .url }})
{{ end }}{{ end }}
## {{ i18n "guide_h_reading" }}

{{ range .reading }}- [{{ .title }}]({{ .url }})
{{ end }}
---

{{ i18n "guide_footer" }}
