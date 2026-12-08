<!-- description: Odesílejte a sledujte žádosti o výmaz pro více než jednu osobu z jedné instalace Delistd, s plně oddělenou historií pro každý profil. -->

# Více profilů

Jedna instalace může odesílat a sledovat žádosti o výmaz pro více než jednu identitu (manžela či manželku, člena rodiny) ze stejné konfigurace, seznamu zprostředkovatelů a schránky, přičemž historie, stav pipeline a odesílací úlohy každého profilu zůstávají oddělené. Většině instalací stačí profil, který vytvoří `delistd init`; vše níže se týká až chvíle, kdy spustíte `delistd profile add`.

Instalace s jediným profilem nepotřebuje žádné změny. `config.Load` přesune starší blok `profile:` na nejvyšší úrovni (před 0.11) do `profiles:` jako `id: default` a původní uloží jako `config.yaml.1x.bak`. V historii byl do `removal_requests`, `broker_responses` a `pending_tasks` přidán sloupec `profile_id TEXT NOT NULL DEFAULT 'default'`, který doplní každý starý řádek; kontroluje to `TestMigrationBackfillsExistingRowsToDefaultProfile`.

## Konfigurace

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` je vyřešený seznam (jeden prázdný `default` před nastavením); `PrimaryProfile()` je záznam `default`, jinak první, a je to ten, který upravuje `init`.
- `GetProfile(id)` vyřeší jeden: prázdné `id` s jediným profilem je tento profil, prázdné `id` s několika profily je chyba se seznamem ID (proto je `--profile` „povinný, pokud je nejednoznačný“) a neprázdné `id` se shoduje bez ohledu na velikost písmen, jinak je chyba.
- `Validate()` zkontroluje každý profil (jedinečná ID bez ohledu na velikost písmen, povinné jméno a e-mail).

Kód je v `internal/config/profiles.go` a `mail.go`.

### E-mailové účty pro jednotlivé profily

Ve výchozím stavu každý profil sdílí bloky `email:` (SMTP) a `inbox:` (IMAP) na nejvyšší úrovni. Profil může místo toho nastavit vlastní blok `mail:`, aby se žádosti jednotlivých osob nehromadily na jedné adrese, což snižuje limity odesílání na zprostředkovatele a usnadňuje přiřazování odpovědí ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Obě pole jsou volitelná: profil může odesílat z vlastního účtu a přesto sdílet výchozí schránku, nebo naopak. Poskytovatelé jen pro odesílání (Amazon SES) dostanou pouze `email`, takže jejich odpovědi spadnou do sdílené schránky.

`EmailForProfile(p)` a `InboxForProfile(p)` vrací platný účet (přepsání, jinak sdílený blok); každá odesílací cesta prochází přes `EmailForProfile`. `ConfiguredInboxes()` vypíše každou odlišnou zapnutou schránku napříč profily, deduplikovanou podle adresy: `delistd monitor` prohledá každou (souběžně jen pod `--watch`; každá schránka je omezena 5minutovým časovým limitem prohledání), zatímco prohledání, opětovné prohledání a reklasifikace ve webovém rozhraní pokrývají jen schránku aktivního profilu, takže pro všechny spusťte `monitor`. `delistd profile add|edit` a webové formuláře profilu (`partials/mail-account.html`, `mailform.go`) nastavují přepsání stejnými předvolbami jako nastavení.

## Rozsah historie

Téměř každá metoda `history.Store` přijímá `profileID` a podle něj filtruje. Jedna je záměrně globální, `GetAllBrokerResponses`, protože pracuje s jedinou sdílenou schránkou.

**Sdílená schránka.** Schránka sdílená několika profily nese všechny jejich odpovědi pohromadě, takže odpověď se přiřadí profilu, který danému zprostředkovateli skutečně psal, ne profilu, který je aktivní v relaci provádějící prohledání. `Store.ResolveProfileForReply(brokerID, refs)` nejprve hledá řádek `removal_requests`, jehož `Message-ID` odpověď cituje (`In-Reply-To`, pak `References`, bez ohledu na velikost písmen, špičaté závorky se ignorují). Teprve když žádný nesedí, vrátí se k `ResolveProfileForBroker`, tedy k nejnovější žádosti tomuto zprostředkovateli napříč všemi profily (pak `default`). `inbox.RecordReply` ji volá pro každý e-mail před uložením klasifikované odpovědi. Dva profily, které psaly témuž zprostředkovateli, tak každý dostane svou odpověď, když cituje jejich zprávu.

**Sdílený denní limit.** Odesílací limit poskytovatele patří účtu, proto se `options.daily_send_limit` počítá na schránku: `Config.MailboxProfileIDs` uvádí každý profil, který odesílá přes stejného hostitele SMTP a stejné uživatelské jméno (bez ohledu na velikost písmen), a `send` počítá odeslané za posledních 24 hodin ze všech. Profil s vlastním účtem `mail.email` počítá jen sám sebe. E-maily o smazání účtu se započítávají do stejného součtu. Profily sdílející jeden účet tedy sdílejí jeden limit, ne každý svůj.

## CLI

Globální příznak `--profile <id>` prochází přes `resolveProfile(cfg)` a platí pro `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` a `mark-sent`. `profile list|add|edit|remove` spravují záznamy. Opětovné spuštění `init` na existující konfiguraci zachová profily přidané pomocí `profile add` a udržuje záznam `default` v souladu s právě znovu zadanými poli.

## Webové rozhraní

- Aktivní profil je obyčejné cookie `delistd_profile`, ne `SessionStore`, který existuje jen pro průvodce nastavením. `Server.activeProfile(r)` ho ověří vůči nakonfigurovaným profilům a vrátí se k prvnímu.
- `POST /api/profile` (`handleAPISwitchProfile`) ověří `profile_id`, nastaví cookie a přesměruje na hodnotu `redirect` ze stejného původu.
- Data šablony každé stránky nesou `Profiles`, `ActiveProfile` a `CurrentPath`, takže navigace může vykreslit přepínač (automaticky odesílaný `<select>`, zobrazený jen s více než jedním profilem), aniž by to musel zapojovat každý handler.
- Odesílací úlohy nesou `ProfileID` a `JobManager.GetActive(profileID)` a `CreateIfNoActive(total, profileID)` jsou vymezeny profilem, takže dva profily mohou odesílat současně bez kolize „úloha už je aktivní“.

## Přidání datové cesty pro jednotlivé profily

Nová metoda `history.Store` nebo cesta ve webu či CLI, která sahá na uživatelsky specifická data, přijímá `profileID` a podle něj filtruje, stejně jako stávající. Pokud data pocházejí ze sdílené schránky, určete vlastníka pomocí `ResolveProfileForBroker`, místo abyste použili aktivní profil.
