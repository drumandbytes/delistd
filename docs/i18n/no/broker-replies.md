<!-- description: Slik håndterer du svar fra datameglere på forespørslene dine om sletting: bekreftelser, legitimasjonskontroller, avslag, og hva Delistd klassifiserer automatisk. -->

# Håndtere svar fra meglere

Hva du gjør når en datamegler svarer på en forespørsel om sletting. De fleste svar krever
ingen endring i repoet; de som gjør det, er fakta om selve megleren, og de føres inn i
`data/brokers.yaml`.

## Hvordan svarene når deg

Svarene havner i e-postkontoen du sendte fra. `delistd monitor` henter e-post fra
meglerdomener over IMAP, klassifiserer hver enkelt (`internal/inbox/classify.go`) og skriver
historikk- og pipeline-radene; `delistd pipeline` viser hva som fortsatt trenger et menneske.
Å lese innboksen for hånd er den samme jobben uten skrivingene til databasen.

Status per forespørsel (sendt, bekreftet mottatt, bekreftet, forfalt) ligger i e-postkontoen din og i
SQLite-historikken; ikke i dette repoet. Bare fakta om *selve megleren* føres inn i
`data/brokers.yaml`. Se [EU-NOTES.md](../EU-NOTES.md) for hvorfor det ikke finnes noen
fil for gjennomgangsstatus her.

**Ubekreftede avsendere.** `From`-hodet kan forfalskes, så et svar som lyder som suksess eller «ingen data lagret» stoles bare på når mottaksserveren innestod for avsenderen (`dmarc=pass`, eller `dkim=pass` for avsenderens domene) eller svaret siterer `Message-ID` til en e-post Delistd sendte til den megleren. Ellers lagres det, markeres «needs review» med tillit begrenset til 0,5, og flytter ikke prosessteget videre; siden Pipeline viser det slik at du kan lese det. E-post uten `Authentication-Results`-hode regnes som ubekreftet, ikke som forfalsket. Returmeldinger får samme kontroll: en melding for en ekte meglers adresse uten bestått DMARC- eller DKIM-resultat rapporteres som ubekreftet og ryddes aldri automatisk.

**Hvilken profil som får et svar.** Når flere profiler deler en e-postkonto, føres et svar under profilen hvis e-post hadde `Message-ID`-en det siterer (`In-Reply-To` eller `References`). Et svar som ikke siterer noe, går til profilen som sist sendte e-post til den megleren.

**Tilkoblingsgrenser.** `monitor` gir hver innboks 30 sekunder til å koble til, 60 sekunder per IMAP-kommando og 5 minutter til sammen, slik at en server som henger ikke kan stoppe en skanning.

Når du har håndtert et svar, flytt det ut av innboksen (Papirkurv går fint: det kan
angres, og ingenting her tømmer papirkurven).

## Svar → handling

Klassifiseringene tilsvarer `ResponseType` i `internal/inbox/response.go`.

| Svaret sier | Type | Handling |
|---|---|---|
| Sletting utført / undertrykt / «vi har ikke lenger dataene dine» | `success` | ingen: arkiver e-posten |
| «Ingen oppføring / ingen treff for deg» fra en ekte megler | `no_data_held` (No data held) | ingen: de er fortsatt en ekte megler, en ny innhenting senere kan liste deg igjen |
| «Vi er ikke en datamegler» / «bare B2B, utenfor omfanget» | `rejected` | fjern oppføringen fra `data/brokers.yaml`, og kontroller deretter nedre grense for antall (nedenfor) |
| «Vi behandler ikke dette på e-post - bruk nettskjemaet / portalen vår» | `form_required` | sett `email: ""`, sett/oppdater `opt_out_url` til skjemaet de nevner, legg til en datert `notes:`-linje |
| «Vi har bare data for land X; slutt å sende oss forespørsler fra andre steder» | - | sett `countries: [XX]` (ISO-kode) og legg til en datert `notes:`-linje; fjern heller oppføringen hvis de ber om å bli fjernet |
| Handler ikke uten et offentlig legitimasjonsdokument | - | sett `category: requires-id`, legg til en datert `notes:`-linje (brukere ekskluderer denne kategorien samlet) |
| Bekreftelses- / identitetslenke å klikke på | `confirmation_required` | klikk på den (eller kjør `delistd confirm`): ingen dataendring. `confirm` åpner bare `https`-lenker på meglerens eget domene |
| Avvist e-post / død adresse | `bounced` | `delistd mark-bounced <id>`, eller sett `email: ""` + datert notat for hånd. Slett aldri en ekte megler på grunn av en avvist e-post: `MarkEmailUnreachable` i `internal/broker/broker.go` finnes slik at oppføringen overlever til en fungerende adresse dukker opp senere |
| Avslår med et reelt lovfestet unntak (FCRA / GLBA / DPPA), ekte blindgate | `rejected` | sett `email: ""`, legg til en datert `notes:`-linje som viser til grunnlaget; behold raden (se `goodhire`-oppføringen) |

Et `no_data_held`-svar krever ingen handling, men sjekk det først: forespørselen flyttes til «No data held» bare når svaret er sikkert (minst 0,7) og ikke er markert for gjennomgang. Emnelinjer som «not found» eller «no record» regnes ikke som avslag i seg selv; innholdet avgjør. Bruk handlingen for ny klassifisering (`monitor --reclassify`) på et eldre svar som fortsatt vises som `rejected` og leses som ingen oppføring. Betingede svar og krav om identitetsbekreftelse må fortsatt gjennomgås.

Ny klassifisering arbeider ut fra den lagrede teksten, uten å hente e-post. Den løser den gjeldende forespørselen og erstattet ventende arbeid bare når det siste svaret er sikkert, og beholder nyere forespørsler og oppgaver, fullført eller hoppet over arbeid, manuell pipeline-fremdrift, de opprinnelige meldingene og oppgavenotatene.

«Fjern oppføringen» eller «tøm e-postadressen» er en skjønnsavgjørelse: slett når
selskapet virkelig ikke er en megler og det ikke er noe å komme tilbake til; tøm + notat
når de er en megler du bare ikke når på e-post, eller en blindgate som er verdt å huske.

## Redigere `data/brokers.yaml`

- **Daterte notater**: `notes: '<sammendrag> (YYYY-MM-DD): <detalj, med sitat fra svaret der det er nyttig>'`. Legg til i et eksisterende notat i stedet for å erstatte historikken.
- **Commits**: én oppførings endring per commit der det er praktisk, med scope `fix(brokers):` eller `chore(brokers):`. Conventional Commits; release-please leser dem.
- **Genererte filer**: `site/data/brokers.json` og `site/data/guides.json` lages av `delistd guides` og er git-ignorert; Hugo bygger veiledningssidene fra dem (`site/content/brokers/_content.gotmpl`). Ikke generer dem på nytt for en dataendring.
- **Nedre grense for antall**: etter hver tilføyelse/fjerning, kjør `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md` og `EU-NOTES.md` hevder alle «1 300+»: hold det sanne antallet på eller over 1 300, eller rett opp disse dokumentene. `internal/broker`-CI feiler også under `MinSaneBrokerCount` (200).
