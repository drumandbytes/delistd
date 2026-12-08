<!-- description: Odosielajte a sledujte žiadosti o odstránenie pre viac ako jednu osobu z jednej inštalácie Delistd, s úplne oddelenou históriou pre každý profil. -->

# Viac profilov

Jedna inštalácia môže odosielať a sledovať žiadosti o odstránenie pre viac ako jednu identitu (manžel či manželka, člen rodiny) z tej istej konfigurácie, zoznamu sprostredkovateľov a schránky, pričom história, stav pipeline a úlohy odosielania každého profilu zostávajú oddelené. Väčšina inštalácií potrebuje len profil, ktorý vytvorí `delistd init`; všetko nižšie sa týka až chvíle, keď spustíte `delistd profile add`.

Inštalácia s jedným profilom nepotrebuje žiadne zmeny. `config.Load` presunie starší blok `profile:` na najvyššej úrovni (pred 0.11) do `profiles:` ako `id: default` a pôvodný ponechá ako `config.yaml.1x.bak`. V histórii sa do `removal_requests`, `broker_responses` a `pending_tasks` pridal stĺpec `profile_id TEXT NOT NULL DEFAULT 'default'`, ktorý doplní všetky staré riadky; kontroluje to `TestMigrationBackfillsExistingRowsToDefaultProfile`.

## Konfigurácia

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` je vyriešený zoznam (jeden prázdny `default` pred nastavením); `PrimaryProfile()` je záznam `default`, inak prvý, a upravuje ho `init`.
- `GetProfile(id)` vyrieši jeden: prázdne `id` pri jedinom profile je tento profil, prázdne `id` pri viacerých je chyba s výpisom ID (preto je `--profile` „povinný, ak je nejednoznačný“) a neprázdne `id` sa porovnáva bez ohľadu na veľkosť písmen, inak je chyba.
- `Validate()` skontroluje každý profil (jedinečné ID bez ohľadu na veľkosť písmen, povinné meno a e-mail).

Kód sa nachádza v `internal/config/profiles.go` a `mail.go`.

### E-mailové účty podľa profilu

Predvolene každý profil zdieľa bloky `email:` (SMTP) a `inbox:` (IMAP) na najvyššej úrovni. Profil si môže nastaviť vlastný blok `mail:`, aby sa žiadosti jednotlivých osôb nehromadili na jednej adrese, čo znižuje limity odosielania na sprostredkovateľa a uľahčuje priraďovanie odpovedí ([#75](https://github.com/drumandbytes/delistd/issues/75)):

```yaml
profiles:
  - id: spouse
    first_name: ...
    mail:
      email:               # replaces the shared email: block for this profile's sends
        from: spouse@example.org
        smtp: { host: smtp.fastmail.com, port: 465, username: spouse@example.org, password: app-password }
      inbox:               # replaces the shared inbox: block for this profile's replies
        enabled: true
        provider: fastmail # a preset id fills server and port, or set them directly
        email: spouse@example.org
        password: app-password
```

Obe polia sú voliteľné: profil môže odosielať zo svojho účtu a stále zdieľať predvolenú schránku, alebo naopak. Poskytovatelia len na odosielanie (Amazon SES) dostanú iba `email`, takže ich odpovede sa vrátia do spoločnej schránky.

`EmailForProfile(p)` a `InboxForProfile(p)` vracajú účinný účet (prepísanie, inak spoločný blok); každá cesta odosielania prechádza cez `EmailForProfile`. `ConfiguredInboxes()` vypíše každú samostatnú povolenú schránku naprieč profilmi, deduplikovanú podľa adresy: `delistd monitor` prehľadá každú (súbežne len s `--watch`; každá schránka má časový limit prehľadávania 5 minút), zatiaľ čo prehľadanie, opätovné prehľadanie a reklasifikácia vo webovom rozhraní pokrývajú iba schránku aktívneho profilu, takže pre všetky spustite `monitor`. `delistd profile add|edit` a webové formuláre profilu (`partials/mail-account.html`, `mailform.go`) nastavujú prepísanie rovnakými predvoľbami ako pri nastavení.

## Rozsah histórie

Takmer každá metóda `history.Store` berie `profileID` a podľa neho filtruje. Jedna je zámerne globálna, `GetAllBrokerResponses`, pretože pracuje s jednou spoločnou schránkou.

**Spoločná schránka.** Schránka zdieľaná viacerými profilmi nesie všetky ich odpovede spolu, takže odpoveď sa priradí profilu, ktorý tomuto sprostredkovateľovi skutočne písal, a nie profilu aktívnemu v relácii, ktorá prehľadáva. `Store.ResolveProfileForReply(brokerID, refs)` najprv hľadá riadok `removal_requests`, ktorého `Message-ID` odpoveď cituje (`In-Reply-To`, potom `References`, bez ohľadu na veľkosť písmen a bez uhlových zátvoriek). Až keď žiadny nesedí, vráti sa k `ResolveProfileForBroker`, teda k najnovšej žiadosti tomuto sprostredkovateľovi spomedzi všetkých profilov (potom `default`). `inbox.RecordReply` ho volá pre každý e-mail pred uložením klasifikovanej odpovede. Dva profily, ktoré písali tomu istému sprostredkovateľovi, tak dostanú každý vlastnú odpoveď, keď cituje ich správu.

**Spoločný denný limit.** Odosielací limit poskytovateľa patrí účtu, preto sa `options.daily_send_limit` počíta na schránku: `Config.MailboxProfileIDs` uvádza všetky profily, ktoré odosielajú cez rovnaký hostiteľ SMTP a rovnaké používateľské meno (bez ohľadu na veľkosť písmen), a `send` počíta odoslania všetkých z nich za posledných 24 hodín. Profil s vlastným účtom `mail.email` počíta len seba. E-maily o zrušení účtu sa započítavajú do rovnakého súčtu. Profily so spoločným účtom tak zdieľajú jeden limit, nie každý svoj.

## CLI

Globálny prepínač `--profile <id>` prechádza cez `resolveProfile(cfg)` a vzťahuje sa na `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` a `mark-sent`. `profile list|add|edit|remove` spravujú záznamy. Opätovné spustenie `init` nad existujúcou konfiguráciou zachová profily pridané cez `profile add` a udržiava záznam `default` v súlade s poľami, ktoré ste práve znova zadali.

## Webové rozhranie

- Aktívny profil je obyčajné cookie `delistd_profile`, nie `SessionStore`, ktorý existuje len pre sprievodcu nastavením. `Server.activeProfile(r)` ho overí voči nakonfigurovaným profilom a záložne použije prvý.
- `POST /api/profile` (`handleAPISwitchProfile`) overí `profile_id`, nastaví cookie a presmeruje na hodnotu `redirect` v rámci rovnakého pôvodu.
- Dáta šablóny každej stránky nesú `Profiles`, `ActiveProfile` a `CurrentPath`, takže navigácia môže vykresliť prepínač (automaticky odosielaný `<select>`, zobrazený len pri viac ako jednom profile) bez toho, aby ho musel zapájať každý handler.
- Úlohy odosielania nesú `ProfileID` a `JobManager.GetActive(profileID)` a `CreateIfNoActive(total, profileID)` sú viazané na profil, takže dva profily môžu odosielať naraz bez kolízie „úloha už je aktívna“.

## Pridanie cesty k údajom podľa profilu

Nová metóda `history.Store` alebo webová či CLI cesta, ktorá sa dotýka údajov špecifických pre používateľa, berie `profileID` a podľa neho filtruje, rovnako ako existujúce. Ak údaje pochádzajú zo spoločnej schránky, vlastníka určte pomocou `ResolveProfileForBroker`, nie pomocou aktívneho profilu.
