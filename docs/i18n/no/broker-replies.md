<!-- description: Slik håndterer De svar fra datameglere på forespørslene Deres om sletting: bekreftelser, legitimasjonskontroller, avslag, og hva Delistd klassifiserer automatisk. -->

# Håndtere svar fra meglere

Hva De gjør når en datamegler svarer på en forespørsel om sletting. De fleste svar krever
ingen endring i repoet; de som gjør det, er fakta om selve megleren, og de føres inn i
`data/brokers.yaml`.

## Hvordan svarene når Dem

Svarene havner i e-postkontoen De sendte fra. `delistd monitor` henter e-post fra
meglerdomener over IMAP, klassifiserer hver enkelt (`internal/inbox/classify.go`) og skriver
historikk- og pipeline-radene; `delistd pipeline` viser hva som fortsatt trenger et menneske.
Å lese innboksen for hånd er den samme jobben uten skrivingene til databasen.

Status per forespørsel (sendt, bekreftet mottatt, bekreftet, forfalt) ligger i e-postkontoen Deres og i
SQLite-historikken; ikke i dette repoet. Bare fakta om *selve megleren* føres inn i
`data/brokers.yaml`. Se [EU-NOTES.md](../EU-NOTES.md) for hvorfor det ikke finnes noen
fil for gjennomgangsstatus her.

**Ubekreftede avsendere.** `From`-hodet kan forfalskes, så et svar som lyder som suksess eller «ingen data lagret» stoles bare på når mottaksserveren innestod for avsenderen (`dmarc=pass`, eller `dkim=pass` for avsenderens domene) eller svaret siterer `Message-ID` til en e-post Delistd sendte til den megleren. Ellers holdes det tilbake: lagret med «Trenger gjennomgang» og tillit begrenset til 0,5, uten endring i forespørselens status; siden Pipeline viser det slik at De kan lese det. `Authentication-Results`-hodet tros bare når authserv-id-en samsvarer med innboksvertens domene, en kjent leverandør eller `inbox.auth_server_id`, og DKIM må være signert av avsenderens domene (`header.d`; `header.i` bare som reserve; avslappet justering). E-post uten et pålitelig hode regnes som ubekreftet, ikke som forfalsket. «Merk som gjennomgått» fjerner flagget og setter, for et suksess- eller ingen-data-svar, statusen; et gjennomgått svar flagges ikke igjen av en ny skanning eller `monitor --reclassify`. Returmeldinger får samme kontroll, og en returmelding som siterer en `Message-ID` Delistd sendte, regnes også som bekreftet; alle andre for en ekte meglers adresse rapporteres som ubekreftet og ryddes bare med `bounces clear --include-unverified`. Siden for svaret og `delistd pipeline replies` viser hvorfor avsenderen ikke er bekreftet.

**Sette typen på et svar selv.** Når klassifisereren ikke kan avgjøre hva et svar betyr («We do not hold any personal data about you», «The data related to the details you provided has been deleted»), åpne det fra Trenger gjennomgang og bruk «Angi typen selv» på gjennomgangssiden: fullført, ingen data lagret, skjema kreves, bekreftelse kreves eller avvist. Typen lagres med full tillit, flaggene fjernes, en ny skanning eller `delistd monitor --reclassify` lar det være i fred, og meglerens siste forespørsel flyttes til det tilsvarende steget, akkurat som om svaret hadde kommet klassifisert slik (et svar eldre enn siste sending lar steget være). CLI gjør det samme med `delistd pipeline replies --needs-review` for å liste dem og `delistd pipeline review <id> [--type t]` for å avgjøre ett.

**Oppfølgingsbrev.** Med `options.followup` på får en megler som ikke har svart i det hele tatt etter fristen, et oppfølgingsbrev (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) ved neste sending; det vises i historikken og bevisrapporten under det malnavnet. Ethvert svar, også en returmelding eller et uklassifisert svar, gjør at neste sending igjen er en vanlig forespørsel, så klassifiser svarene før neste syklus. En megler som fortsatt er taus etter oppfølgingen, blir ikke spurt igjen før `resend_after_days`; lag heller et utkast til klage med `delistd complaint`.

**Minimale brev.** Med `options.minimal_details` på har brevene bare navn, e-post og land, så regn med flere svar av typen «we need more information to find you». Svar på dem for hånd med den ekstra informasjonen megleren ber om; det er den tiltenkte avveiningen, ikke en feil hos megleren.

**Svar fra et annet domene.** Et svar knyttes til en megler først etter avsenderens domene, deretter etter et underdomene av det (`mg.mailer.intelius.com` for `intelius.com`). Det nærmeste indekserte overordnede domenet vinner, og delte plattformer som `hubspot.com` eier ingen underdomener.

En personvernplattform eller et hjelpesenter (OneTrust, Zendesk, Jira) som svarer fra sitt eget domene, knyttes til megleren gjennom `Message-ID`-en det siterer i `In-Reply-To` eller `References`: megleren er den hvis forespørsel hadde den id-en. Den siterte id-en er hvordan svaret ble funnet, så et suksess- eller ingen-data-svar fra en slik avsender trenger fortsatt et bestått `dmarc`- eller `dkim`-resultat, ellers holdes det tilbake for gjennomgang.

Når ingenting av dette gir treff, lister `delistd monitor --unmatched` nylig e-post som ser ut som et svar (domenet til en personvernplattform eller et emne som høres ut som personvern), og `delistd monitor --attach <message-id> --broker <id>` legger en under megleren De oppgir. På siden Pipeline er det samme Ukoblede svar, deretter Arkiver under denne datamegleren. De leser det, så det regnes som bekreftet, og dets egen `Message-ID` beholdes slik at plattformens neste svar i den tråden knyttes til megleren av seg selv. Ingenting lagres før De legger det til.

Fortsatt ikke knyttet til noen megler: et svar fra et annet domene som ikke siterer noe av vårt (mange ticketsystemer sender sin første bekreftelse som en ny tråd), og et for en forespørsel uten lagret `Message-ID`, for eksempel en som er markert som sendt for hånd.

**Hvilken profil som får et svar.** Når flere profiler deler en e-postkonto, føres et svar under profilen hvis e-post hadde `Message-ID`-en det siterer (`In-Reply-To` eller `References`). Et svar som ikke siterer noe, går til profilen som sist sendte e-post til den megleren.

**Tilkoblingsgrenser.** `monitor` gir hver innboks 30 sekunder til å koble til, 60 sekunder per IMAP-kommando og 5 minutter til sammen, slik at en server som henger ikke kan stoppe en skanning.

Når De har håndtert et svar, flytt det ut av innboksen (Papirkurv går fint: det kan
angres, og ingenting her tømmer papirkurven).

## Svar → handling

Klassifiseringene tilsvarer `ResponseType` i `internal/inbox/response.go`.

| Svaret sier | Type | Handling |
|---|---|---|
| Sletting utført / sperret / «vi har ikke lenger dataene Deres» | `success` | ingen: arkiver e-posten |
| «Ingen oppføring / ingen treff for Dem» fra en ekte megler | `no_data_held` (No data held) | ingen: de er fortsatt en ekte megler, en ny innhenting senere kan liste Dem igjen |
| «Vi er ikke en datamegler» / «bare B2B, utenfor omfanget» | `rejected` | sjekk personvernerklæringen til selskapet. Hvis det ikke har opplysninger om andre enn egne kunder: fjern oppføringen fra `data/brokers.yaml`, og kontroller deretter nedre grense for antall (nedenfor). Hvis det bare har folk i jobbrollen deres: sett `b2b: true`, og legg til et datert notat. Hvis et B2B-selskap ber om å bli tatt av listen: fjern det, og noter det i [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| «Vi behandler ikke dette på e-post - bruk nettskjemaet / portalen vår» | `form_required` | sett `email: ""`, sett/oppdater `opt_out_url` til skjemaet de nevner, legg til en datert `notes:`-linje |
| «Vi har bare data for land X; slutt å sende oss forespørsler fra andre steder» | - | sett `countries: [XX]` (ISO-kode) og legg til en datert `notes:`-linje; fjern heller oppføringen hvis de ber om å bli fjernet |
| «Vi har bare mobile annonserings-ID-er; send oss Deres MAID / IDFA / AAID» | alle (et flagg, ikke en type) | Flagges «Ber om en annonserings-ID». Svar med `delistd pipeline reply-adid <id> [--label phone] --send` eller boksen «Svar med annonserings-ID» på gjennomgangssiden. ID-en kommer fra profilens `advertising_ids` og går én gang, til meglerens egen adresse. Legg den aldri i en forespørselsmal eller `notes:`. Svar som er lagret tidligere, får flagget etter `delistd monitor --reclassify` |
| Handler ikke uten et offentlig legitimasjonsdokument | - | avslå først med `delistd pipeline refuse-id <id> --send` (krav etter GDPR og UK GDPR). Hvis de står på kravet: sett `category: requires-id`, legg til en datert `notes:`-linje (brukere ekskluderer denne kategorien samlet) |
| Bekreftelses- / identitetslenke å klikke på | `confirmation_required` | klikk på den (eller kjør `delistd confirm`): ingen dataendring. `confirm` åpner bare `https`-lenker på meglerens eget domene |
| Returnert e-post / død adresse | `bounced` | `delistd bounces mark <id>`, eller sett `email: ""` + datert notat for hånd. Slett aldri en ekte megler på grunn av en returnert e-post: `MarkEmailUnreachable` i `internal/broker/broker.go` finnes slik at oppføringen overlever til en fungerende adresse dukker opp senere |
| Avslår med et reelt lovfestet unntak (FCRA / GLBA / DPPA), ekte blindgate | `rejected` | sett `email: ""`, legg til en datert `notes:`-linje som viser til grunnlaget; behold raden (se `goodhire`-oppføringen) |

Et `no_data_held`-svar krever ingen handling, men sjekk det først: forespørselen flyttes til «Ingen data lagret» bare når svaret er sikkert (minst 0,7) og ikke er markert for gjennomgang. Emnelinjer som «not found» eller «no record» regnes ikke som avslag i seg selv; innholdet avgjør. Bruk handlingen for ny klassifisering (`monitor --reclassify`) på et eldre svar som fortsatt vises som `rejected` og leses som ingen oppføring. Betingede svar og krav om identitetsbekreftelse må fortsatt gjennomgås.

Ny klassifisering arbeider ut fra den lagrede teksten, uten å hente e-post. Den løser den gjeldende forespørselen og erstattet ventende arbeid bare når det siste svaret er sikkert, og beholder nyere forespørsler og oppgaver, fullført eller hoppet over arbeid, manuell pipeline-fremdrift, de opprinnelige meldingene og oppgavenotatene.

«Fjern oppføringen» eller «tøm e-postadressen» er en skjønnsavgjørelse: slett når
selskapet virkelig ikke er en megler og det ikke er noe å komme tilbake til; tøm + notat
når de er en megler De bare ikke når på e-post, eller en blindgate som er verdt å huske.

## Redigere `data/brokers.yaml`

- **Daterte notater**: `notes: '<sammendrag> (YYYY-MM-DD): <detalj, med sitat fra svaret der det er nyttig>'`. Legg til i et eksisterende notat i stedet for å erstatte historikken.
- **Commits**: én oppførings endring per commit der det er praktisk, med scope `fix(brokers):` eller `chore(brokers):`. Conventional Commits; release-please leser dem.
- **Genererte filer**: `site/data/brokers.json` og `site/data/guides.json` lages av `delistd guides` og er git-ignorert; Hugo bygger veiledningssidene fra dem (`site/content/brokers/_content.gotmpl`). Ikke generer dem på nytt for en dataendring.
- **Nedre grense for antall**: etter hver tilføyelse/fjerning, kjør `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, nettstedet og oppsettssiden i nettgrensesnittet hevder alle «1 400+»: hold det sanne antallet på eller over 1 400, eller rett opp alle ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker`-CI feiler også under `MinSaneBrokerCount` (200).
