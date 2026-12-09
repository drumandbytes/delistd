{{- /* The translated twin of guide-body.md. Same data (site/data/guides.json), but every sentence comes from the
language's i18n file; the English page keeps its text in cmd/delistd/cmd_guides.go. Extra keys on the dict:
letter (localized GDPR letter, or the English one when the language has none), letter_en, related, reading,
english_url (the notice at the top points there: the translation is AI-drafted and the English page prevails).
Broker free text (notes, holds, ...) is English: it is the broker's own words. */ -}}
{{- $n := replace .name "<" "&lt;" -}}
{{- $cat := i18n (printf "cat_%s" (replace .category "-" "_")) -}}
> {{ i18n "guide_translation_notice" (dict "Link" .english_url) }}

{{ if .where_i18n_here }}{{ i18n "guide_intro_where" (dict "Name" $n "Where" .where_i18n_here "Category" $cat) }}{{ else if eq .region "eu" }}{{ i18n "guide_intro_eu" (dict "Name" $n "Category" $cat) }}{{ else if eq .region "us" }}{{ i18n "guide_intro_us" (dict "Name" $n "Category" $cat) }}{{ else }}{{ i18n "guide_intro" (dict "Name" $n "Category" $cat) }}{{ end }}
{{ with .notes }}
> {{ replace . "<" "&lt;" }}
{{ end }}

## {{ i18n "guide_h_glance" }}

- **{{ i18n "guide_type" }}:** {{ i18n (printf "guide_type_%s" (replace .category "-" "_")) }}
- **{{ i18n "guide_law" }}:** {{ i18n (printf "guide_law_%s" .window) }}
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

{{ if .where_i18n_here }}> **{{ i18n "guide_who" }}** {{ i18n "guide_scope" (dict "Name" $n "Where" .where_i18n_here) }}

{{ end -}}
{{ $letterNote := or .gdpr .ccpa -}}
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
{{ if or .letter .ccpa }}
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
{{ with .ccpa }}
### {{ i18n "guide_letter_ccpa" }}

{{ i18n "guide_letter_english" }}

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
## {{ i18n "guide_h_about" }}

{{ i18n (printf "guide_cat_%s" (replace $.category "-" "_")) }}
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
