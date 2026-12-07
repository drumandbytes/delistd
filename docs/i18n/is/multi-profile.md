<!-- description: Sendu og fylgstu með eyðingarbeiðnum fyrir fleiri en einn einstakling úr einni Delistd-uppsetningu, með algerlega aðskilinn feril fyrir hvert snið. -->

# Mörg snið

Ein uppsetning getur sent og fylgst með eyðingarbeiðnum fyrir fleiri en eitt auðkenni (maka, fjölskyldumeðlim) úr sömu stillingum, sama lista yfir gagnamiðlara og sama pósthólfi, þar sem ferill, stöðuferli og sendiverk hvers sniðs eru aðskilin. Flestar uppsetningar þurfa aðeins sniðið sem `delistd init` býr til; allt hér að neðan skiptir máli þegar þú keyrir `delistd profile add`.

Uppsetning með einu sniði þarfnast engra breytinga. `config.Load` flytur eldri `profile:`-blokk á efsta stigi (fyrir 0.11) yfir í `profiles:` sem `id: default` og heldur upprunalegu skránni sem `config.yaml.1x.bak`. Í ferlinum var dálknum `profile_id TEXT NOT NULL DEFAULT 'default'` bætt við `removal_requests`, `broker_responses` og `pending_tasks`, sem fyllir út allar gamlar raðir; `TestMigrationBackfillsExistingRowsToDefaultProfile` athugar það.

## Stillingar

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` er leyst úr listanum (eitt autt `default` fyrir uppsetningu); `PrimaryProfile()` er `default`-færslan, annars sú fyrsta, og er það sem `init` breytir.
- `GetProfile(id)` leysir úr einu: tómt `id` með einu sniði er það snið, tómt `id` með mörgum er villa sem telur upp auðkennin (þess vegna er `--profile` „skylda ef tvírætt“), og `id` sem er ekki tómt samsvarar án tillits til há- og lágstafa eða skilar villu.
- `Validate()` athugar hvert snið (einstök auðkenni án tillits til há- og lágstafa, nafn og netfang skylt).

Kóðinn er í `internal/config/profiles.go` og `mail.go`.

### Póstreikningar fyrir hvert snið

Sjálfgefið deila öll snið `email:`- (SMTP) og `inbox:`- (IMAP) blokkunum á efsta stigi. Snið getur sett eigin `mail:`-blokk í staðinn, svo beiðnir hvers og eins hlaðist ekki upp á eitt netfang, sem lækkar sendimörk á hvern gagnamiðlara og gerir auðveldara að rekja svör ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Hvorugur reiturinn er skylda: snið getur sent úr eigin reikningi og samt deilt sjálfgefna pósthólfinu, eða öfugt. Þjónustuaðilar sem aðeins senda (Amazon SES) fá aðeins `email`, svo svör þeirra falla aftur á sameiginlega pósthólfið.

`EmailForProfile(p)` og `InboxForProfile(p)` skila virka reikningnum (yfirskriftinni, annars sameiginlegu blokkinni); allar sendileiðir fara í gegnum `EmailForProfile`. `ConfiguredInboxes()` telur upp hvert aðgreint virkt pósthólf yfir öll snið, afritalaust eftir netfangi: `delistd monitor` skannar hvert (samhliða aðeins með `--watch`), en skönnun, endurskönnun og endurflokkun vefviðmótsins ná aðeins yfir pósthólf virka sniðsins, svo keyrðu `monitor` fyrir þau öll. `delistd profile add|edit` og sniðeyðublöð vefsins (`partials/mail-account.html`, `mailform.go`) setja yfirskriftina með sömu forstillingum og uppsetningin.

## Afmörkun ferils

Nánast hver `history.Store`-aðferð tekur `profileID` og síar eftir því. Ein er vísvitandi altæk, `GetAllBrokerResponses`, því hún verkar á eina sameiginlega pósthólfið.

**Sameiginlegt pósthólf.** Pósthólf sem fleiri snið deila geymir öll svör þeirra saman, svo svar er eignað því sniði sem sendi þeim gagnamiðlara í raun tölvupóst, ekki því sniði sem er virkt í lotunni sem framkvæmir skönnunina. `Store.ResolveProfileForBroker(brokerID)` finnur nýjustu `removal_requests`-röðina fyrir þann gagnamiðlara yfir öll snið (með `default` sem varaleið), og `inbox.RecordReply` kallar á hana fyrir hvern tölvupóst áður en flokkaða svarið er vistað.

## Skipanalína

Altæka `--profile <id>` fánann fer í gegnum `resolveProfile(cfg)` og gildir um `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` og `mark-sent`. `profile list|add|edit|remove` stjórna færslunum. Ef `init` er keyrt aftur á stillingum sem eru til haldast snið sem bætt var við með `profile add`, og `default`-færslan er höfð í takt við reitina sem þú varst að slá inn aftur.

## Vefviðmót

- Virka sniðið er venjuleg vefkaka, `delistd_profile`, ekki `SessionStore`, sem er til eingöngu fyrir uppsetningarhjálpina. `Server.activeProfile(r)` sannreynir hana gegn stilltum sniðum og fellur aftur á það fyrsta.
- `POST /api/profile` (`handleAPISwitchProfile`) sannreynir `profile_id`, setur vefkökuna og vísar áfram á `redirect`-gildi af sama uppruna.
- Sniðmátsgögn hverrar síðu bera `Profiles`, `ActiveProfile` og `CurrentPath`, svo yfirlitsstikan getur sýnt sniðaskiptinn (`<select>` sem sendist sjálfkrafa, sýndur aðeins með fleiri en einu sniði) án þess að hver meðhöndlari þurfi að tengja það.
- Sendiverk bera `ProfileID`, og `JobManager.GetActive(profileID)` og `CreateIfNoActive(total, profileID)` eru afmörkuð við snið, svo tvö snið geta sent á sama tíma án þess að „verk þegar virkt“ rekist á.

## Að bæta við gagnaslóð fyrir hvert snið

Ný `history.Store`-aðferð eða vef- eða skipanalínuleið sem snertir notendasértæk gögn tekur `profileID` og síar eftir því, eins og þær sem fyrir eru. Ef gögnin koma úr sameiginlega pósthólfinu skaltu leysa úr eigandanum með `ResolveProfileForBroker` í stað þess að nota virka sniðið.
