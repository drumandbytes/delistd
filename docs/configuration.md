# Configuration, brokers and the Pipeline

## Configuration

Your config lives at `~/.delistd/config.yaml`; [config.example.yaml](../config.example.yaml) and [docs/commands.md](commands.md#configuration) document every key. The essentials:

```yaml
profiles:
  - id: default
    first_name: Jane
    last_name: Doe
    email: jane@example.com
    country: US          # ISO 3166-1 alpha-2; the wizard and `init` accept a name
    # address, city, state, zip_code, phone, date_of_birth, additional_emails,
    # name_variants, previous_addresses, additional_phones help brokers find you

email:
  from: jane@example.org
  smtp: { host: smtp.fastmail.com, port: 465, username: jane@example.org, password: your-app-password }

options:
  template: gdpr         # gdpr, ccpa, cpa or generic
  rate_limit_ms: 2000    # pause between emails
  daily_send_limit: 450  # keep under your provider's cap
  # regions: [us, global]
  # excluded_brokers: [spokeo]
  # excluded_categories: [requires-id]   # brokers that demand an ID document
  # broker_list: verified                # or broker_file: /path/to/your-list.yaml

# inbox:                 # replies, for `delistd monitor`
#   enabled: true
#   provider: fastmail   # or server + port
#   email: jane@example.org
#   password: your-app-password
```

**Templates.** `gdpr` invokes Article 17 (right to erasure) under EU law, `ccpa` the California Consumer Privacy Act, `cpa` the Colorado Privacy Act (C.R.S. § 6-1-1301 et seq.), and `generic` references several laws and works anywhere. EU residents should pick `gdpr`: see [EU-NOTES.md](../EU-NOTES.md).

## Brokers

The broker database (`data/brokers.yaml`) is compiled into the binary; `delistd update-brokers` pulls a fresh copy into `~/.delistd/brokers.yaml`. Add one with `delistd add-broker` or by hand:

```yaml
- id: example-broker
  name: Example Broker
  email: privacy@example.com
  opt_out_url: https://example.com/optout
  region: us            # us, eu or global
  countries: [DE]       # optional: only people connected to these countries
  category: people-search   # people-search, marketing, background-check, financial-b2b, data-intermediary, device-id-only, requires-id
```

`countries` is for brokers that hold one market's data (a German or Mexican credit bureau) and ask not to be sent requests from elsewhere. They're skipped for profiles whose `country` is outside the list; `send --broker <id>` overrides that.

**A smaller list.** The full list carries some noise (dead addresses, companies that turn out not to be brokers). The *verified* list holds only confirmed data brokers with a current first-party privacy contact, built from registries and privacy notices across the US, EU, Latin America, New Zealand and Kenya (US entries are also checked against California's registry). It does not promise that a broker acts on a request; `status` and `pipeline` show what each one actually does. A weekly CI audit keeps the full list from rotting, clearing dead email domains and opening a PR.

```bash
./delistd send --list verified                   # one run (or options.broker_list: verified)
./delistd send --broker spokeo,pipl              # explicit IDs
./delistd send --region eu --category financial-b2b
./delistd send --exclude broker-id --status never
```

`--broker`, `--region`, `--category` and `--exclude` repeat or take commas. `--status eligible` (the default) skips brokers sent to within 25 days; `never`, `failed` and `all` select by history. The web Brokers page has the same filters.

## The Pipeline

The Pipeline page (or `delistd pipeline`) lists what needs attention. Select a status card to see its requests or actions. **Responses** filters by response type and searches broker names, subjects and saved email bodies; **Action Required** also searches task notes. Filters live in the URL, so refresh and back/forward keep them. Clear "no records for you" replies show as **No data held**.
