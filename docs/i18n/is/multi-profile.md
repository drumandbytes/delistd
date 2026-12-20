<!-- description: Sendu og fylgstu með eyðingarbeiðnum fyrir fleiri en einn einstakling úr einni Delistd-uppsetningu, með algerlega aðskilda sögu fyrir hvern prófíl. -->

# Margir prófílar

Ein uppsetning getur sent og fylgst með eyðingarbeiðnum fyrir fleiri en eitt auðkenni (maka, fjölskyldumeðlim) úr sömu stillingum, sama lista yfir gagnamiðlara og sama pósthólfi, þar sem saga, stöðuferli og sendiverk hvers prófíls eru aðskilin. Flestar uppsetningar þurfa aðeins prófílinn sem `delistd init` býr til; allt hér að neðan skiptir máli þegar þú keyrir `delistd profile add`.

Uppsetning með einum prófíl þarfnast engra breytinga. `config.Load` flytur eldri `profile:`-blokk á efsta stigi (fyrir 0.11) yfir í `profiles:` sem `id: default` og heldur upprunalegu skránni sem `config.yaml.1x.bak`. Í sögunni var dálknum `profile_id TEXT NOT NULL DEFAULT 'default'` bætt við `removal_requests`, `broker_responses` og `pending_tasks`, sem fyllir út allar gamlar raðir; `TestMigrationBackfillsExistingRowsToDefaultProfile` athugar það.

## Stillingar

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` er leyst úr listanum (eitt autt `default` fyrir uppsetningu); `PrimaryProfile()` er `default`-færslan, annars sú fyrsta, og er það sem `init` breytir.
- `GetProfile(id)` leysir úr einu: tómt `id` með einum prófíl er sá prófíll, tómt `id` með mörgum er villa sem telur upp auðkennin (þess vegna er `--profile` „skylda ef tvírætt“), og `id` sem er ekki tómt samsvarar án tillits til há- og lágstafa eða skilar villu.
- `Validate()` athugar hvern prófíl (einstök auðkenni án tillits til há- og lágstafa, nafn og netfang skylt).

Kóðinn er í `internal/config/profiles.go` og `mail.go`.

### Póstreikningar fyrir hvern prófíl

Sjálfgefið deila allir prófílar `email:`- (SMTP) og `inbox:`- (IMAP) blokkunum á efsta stigi. Prófíll getur sett eigin `mail:`-blokk í staðinn, svo beiðnir hvers og eins hlaðist ekki upp á eitt netfang, sem lækkar sendimörk á hvern gagnamiðlara og gerir auðveldara að rekja svör ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Hvorugur reiturinn er skylda: prófíll getur sent úr eigin reikningi og samt deilt sjálfgefna pósthólfinu, eða öfugt. Þjónustuaðilar sem aðeins senda (Amazon SES) fá aðeins `email`, svo svör þeirra falla aftur á sameiginlega pósthólfið.

`EmailForProfile(p)` og `InboxForProfile(p)` skila virka reikningnum (yfirskriftinni, annars sameiginlegu blokkinni); allar sendileiðir fara í gegnum `EmailForProfile`. `ConfiguredInboxes()` telur upp hvert aðgreint virkt pósthólf yfir alla prófíla, afritalaust eftir netfangi: `delistd monitor` skannar hvert (samhliða aðeins með `--watch`; hvert pósthólf lýtur 5 mínútna skönnunartímamörkum), en skönnun, endurskönnun og endurflokkun vefviðmótsins ná aðeins yfir pósthólf virka prófílsins, svo keyrðu `monitor` fyrir þau öll. `delistd profile add|edit` og prófíleyðublöð vefsins (`partials/mail-account.html`, `mailform.go`) setja yfirskriftina með sömu forstillingum og uppsetningin.

## Afmörkun ferils

Nánast hver `history.Store`-aðferð tekur `profileID` og síar eftir því. Ein er vísvitandi altæk, `GetAllBrokerResponses`, því hún verkar á eina sameiginlega pósthólfið.

**Sameiginlegt pósthólf.** Pósthólf sem margir prófílar deila ber öll svör þeirra saman, svo svar er eignað þeim prófíl sem sendi gagnamiðlaranum í raun tölvupóst, ekki þeim sem er virkur í lotunni sem skannar. `Store.ResolveProfileForReply(brokerID, refs)` leitar fyrst að `removal_requests` línunni þar sem `Message-ID` er vitnað í af svarinu (`In-Reply-To`, síðan `References`, án tillits til há- og lágstafa, hornklofum sleppt). Aðeins þegar engin passar fellur það aftur á `ResolveProfileForBroker`, nýjustu beiðnina til þess gagnamiðlara úr öllum prófílum (síðan `default`). `inbox.RecordReply` kallar á það fyrir hvern tölvupóst áður en flokkaða svarið er vistað. Tveir prófílar sem skrifuðu til sama gagnamiðlara fá því hvor sitt svar þegar það vitnar í skilaboð þeirra.

**Sameiginlegt daglegt hámark.** Sendingarmörk þjónustuveitunnar tilheyra reikningnum, svo `options.daily_send_limit` er talið per pósthólf: `Config.MailboxProfileIDs` telur upp hvern prófíl sem sendir í gegnum sama SMTP-hýsil og notandanafn (án tillits til há- og lágstafa), og `send` telur síðustu 24 klukkustundir af sendingum þeirra allra. Prófíll með eigin `mail.email` reikning telur aðeins sjálfan sig. Tölvupóstar um eyðingu reikninga teljast í sömu heild. Prófílar sem deila einum reikningi deila því einu hámarki, ekki einu hvor.

## Skipanalína

Altæki `--profile <id>` fáninn fer í gegnum `resolveProfile(cfg)` og gildir um `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` og `mark-sent`. `profile list|add|edit|remove` stjórna færslunum. Ef `init` er keyrt aftur á stillingum sem eru til haldast prófílar sem voru bættir við með `profile add`, og `default`-færslan er höfð í takt við reitina sem þú varst að slá inn aftur.

## Vefviðmót

- Virki prófíllinn er venjuleg vefkaka, `delistd_profile`, ekki `SessionStore`, sem er til eingöngu fyrir uppsetningarhjálpina. `Server.activeProfile(r)` sannreynir hana gegn stilltum prófílum og fellur aftur á það fyrsta.
- `POST /api/profile` (`handleAPISwitchProfile`) sannreynir `profile_id`, setur vefkökuna og vísar áfram á `redirect`-gildi af sama uppruna.
- Sniðmátsgögn hverrar síðu bera `Profiles`, `ActiveProfile` og `CurrentPath`, svo yfirlitsstikan getur sýnt prófílaskiptinn (`<select>` sem sendist sjálfkrafa, sýndur aðeins með fleiri en einum prófíl) án þess að hver meðhöndlari þurfi að tengja það.
- Sendiverk bera `ProfileID`, og `JobManager.GetActive(profileID)` og `CreateIfNoActive(total, profileID)` eru afmörkuð við prófíl, svo tveir prófílar geta sent á sama tíma án þess að „verk þegar virkt“ rekist á.

## Að bæta við gagnaslóð fyrir hvern prófíl

Ný `history.Store`-aðferð eða vef- eða skipanalínuleið sem snertir notendasértæk gögn tekur `profileID` og síar eftir því, eins og þær sem fyrir eru. Ef gögnin koma úr sameiginlega pósthólfinu skaltu leysa úr eigandanum með `ResolveProfileForBroker` í stað þess að nota virka prófílinn.
