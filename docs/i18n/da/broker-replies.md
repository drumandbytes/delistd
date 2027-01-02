<!-- description: Sådan håndterer De datamæglernes svar på Deres anmodninger om sletning: bekræftelser, legitimationskontrol, afvisninger, og hvad Delistd klassificerer automatisk. -->

# Håndtering af mæglersvar

Hvad De gør, når en datamægler svarer på en anmodning om sletning. De fleste svar kræver
ingen ændring i repoet; dem, der gør, er fakta på mæglerniveau, registreret i `data/brokers.yaml`.

## Hvordan svar når Dem

Svar lander i den postkasse, De sendte fra. `delistd monitor` henter mail fra mæglerdomæner
over IMAP, klassificerer hver enkelt (`internal/inbox/classify.go`) og skriver
historik- og pipeline-rækkerne; `delistd pipeline` viser, hvad der stadig kræver et menneske.
At læse indbakken i hånden er det samme arbejde uden skrivninger til databasen.

Status pr. anmodning (sendt, kvitteret, bekræftet, forsinket) ligger i Deres postkasse og den
SQLite-historik; ikke i dette repo. Kun fakta om *selve mægleren* kommer i
`data/brokers.yaml`. Se [EU-NOTES.md](../EU-NOTES.md) for, hvorfor der ikke er nogen
fil med gennemgangsstatus her.

**Ubekræftede afsendere.** `From`-headeren kan forfalskes, så et svar, der lyder som succes eller „ingen data gemt“, stoles kun på, når den modtagende server har stået inde for afsenderen (`dmarc=pass`, eller `dkim=pass` for afsenderens domæne), eller svaret citerer `Message-ID` fra en mail, Delistd har sendt til den mægler. Ellers tilbageholdes det: det gemmes med „Skal gennemgås“ og med sikkerheden begrænset til 0,5, uden at anmodningens status ændres; siden Pipeline viser det, så De kan læse det. `Authentication-Results`-headeren tillægges kun vægt, når dens authserv-id svarer til indbakkeværtens domæne, en kendt udbyder eller `inbox.auth_server_id`, og DKIM skal være signeret af afsenderens domæne (`header.d`; `header.i` kun som reserve; relaxed alignment). Post uden en pålidelig header regnes som ubekræftet, ikke som forfalsket. „Markér som gennemgået“ fjerner markeringen og anvender, for et svar om succes eller ingen data, statussen; et gennemgået svar markeres ikke igen af en ny scanning eller `monitor --reclassify`. Returmeddelelser får samme kontrol, og en returmeddelelse, der citerer et `Message-ID`, Delistd har sendt, regnes også som bekræftet; alle andre for en ægte mægleradresse meldes som ubekræftede og ryddes kun med `bounces clear --include-unverified`. Svarets side og `delistd pipeline replies` viser, hvorfor afsenderen ikke er bekræftet.

**Sæt selv et svars type.** Når klassificeringen ikke kan afgøre, hvad et svar betyder ("We do not hold any personal data about you", "The data related to the details you provided has been deleted"), så åbn det fra „Skal gennemgås“ og brug „Angiv typen selv“ på gennemgangssiden: completed, no data held, form required, confirmation required eller rejected. Typen gemmes med fuld sikkerhed, markeringerne fjernes, en ny scanning eller `delistd monitor --reclassify` lader den være, og mæglerens seneste anmodning flyttes til det tilsvarende trin, på samme måde som hvis svaret var ankommet klassificeret sådan (et svar, der er ældre end den seneste afsendelse, lader trinnet være). CLI'en gør det samme med `delistd pipeline replies --needs-review` til at liste dem og `delistd pipeline review <id> [--type t]` til at afgøre et.

**Opfølgningsbreve.** Når `options.followup` er slået til, får en mægler, der slet ikke har svaret efter fristen, et opfølgningsbrev (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) ved næste afsendelse; det vises i historikken og bevisrapporten under det skabelonnavn. Ethvert svar, også en returmail eller et uklassificeret svar, gør den næste afsendelse til en almindelig anmodning igen, så klassificér svar før næste cyklus. En mægler, der stadig er tavs efter opfølgningen, spørges ikke igen før `resend_after_days`; udarbejd i stedet en klage med `delistd complaint`.

**Minimale breve.** Når `options.minimal_details` er slået til, indeholder brevene kun navn, mailadresse og land, så forvent flere svar i stil med „vi har brug for flere oplysninger for at finde Dem“. Besvar dem i hånden med de ekstra oplysninger, mægleren beder om; det er den tilsigtede afvejning og ikke en fejl hos mægleren.

**Svar fra et andet domæne.** Et svar knyttes til en mægler først ud fra afsenderens domæne og derefter ud fra et underdomæne af det (`mg.mailer.intelius.com` for `intelius.com`). Det nærmeste indekserede overordnede domæne vinder, og delte platforme som `hubspot.com` ejer ingen underdomæner.

En privatlivsplatform eller helpdesk (OneTrust, Zendesk, Jira), der svarer fra sit eget domæne, knyttes via det `Message-ID`, den citerer i `In-Reply-To` eller `References`: mægleren er den, hvis anmodning bar det id. Det citerede id er måden, svaret blev fundet på, så et svar om succes eller „ingen data gemt“ fra en sådan afsender kræver stadig et bestået `dmarc`- eller `dkim`-resultat; ellers tilbageholdes det til gennemgang.

Når intet af det passer, lister `delistd monitor --unmatched` nyere mail, der ligner et svar (en privatlivsplatforms domæne eller et emne, der handler om privatliv), og `delistd monitor --attach <message-id> --broker <id>` registrerer en af dem under den mægler, De angiver. De har læst den, så den regnes som stået inde for, og dens eget `Message-ID` gemmes, så platformens næste svar i den tråd passer af sig selv. Intet gemmes, før De tilknytter.

Stadig ikke knyttet: et svar fra et andet domæne, der ikke citerer noget fra os (mange sagssystemer sender deres første kvittering som en ny tråd), og et svar på en anmodning uden et gemt `Message-ID`, for eksempel en, der er markeret som sendt i hånden.

**Hvilken profil får et svar.** Når flere profiler deler en postkasse, registreres et svar under den profil, hvis mail bar den `Message-ID`, svaret citerer (`In-Reply-To` eller `References`). Et svar, der ikke citerer nogen, går til den profil, der senest skrev til den mægler.

**Forbindelsesgrænser.** `monitor` giver hver indbakke 30 sekunder til at oprette forbindelse, 60 sekunder pr. IMAP-kommando og 5 minutter i alt, så en hængende server ikke kan blokere en scanning.

Når De har handlet på et svar, så flyt det ud af indbakken (Papirkurven er fin: den kan
fortrydes, og intet her tømmer papirkurven).

## Svar → handling

Klassificeringerne svarer til `ResponseType` i `internal/inbox/response.go`.

| Svaret siger | Type | Handling |
|---|---|---|
| Sletning gennemført / undertrykt / "vi har ikke længere Deres data" | `success` | ingen: arkivér mailen |
| "Ingen post / intet match for Dem" fra en ægte mægler | `no_data_held` („Ingen data opbevaret“) | ingen: de er stadig en rigtig mægler, de kan senere lægge Dem på listen igen |
| "Vi er ikke en datamægler" / "kun B2B, uden for omfanget" | `rejected` | tjek virksomhedens privatlivspolitik. Hvis den ikke har oplysninger om andre personer end egne kunder: fjern posten fra `data/brokers.yaml`, og kontrollér derefter bundgrænsen for antal (nedenfor). Hvis den kun har personer i deres arbejdsrolle: sæt `b2b: true`, og tilføj en dateret note. Hvis en B2B-virksomhed beder om at komme af listen: fjern den, og notér den i [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| "Vi behandler ikke dette pr. mail - brug vores webformular / portal" | `form_required` | sæt `email: ""`, sæt/opdatér `opt_out_url` til den formular, de nævner, tilføj en dateret `notes:`-linje |
| "Vi har kun data for land X; stop med at sende os anmodninger andre steder fra" | - | sæt `countries: [XX]` (ISO-kode) og tilføj en dateret `notes:`-linje; fjern i stedet posten, hvis de beder om fjernelse |
| Handler ikke uden et offentligt id-dokument | - | afvis først med `delistd pipeline refuse-id <id> --send` (anmodninger efter GDPR og UK GDPR). Hvis de fastholder kravet: sæt `category: requires-id`, tilføj en dateret `notes:`-linje (brugere udelukker denne kategori samlet) |
| Bekræftelses- / identitetslink, der skal klikkes på | `confirmation_required` | klik på det (eller kør `delistd confirm`): ingen dataændring. `confirm` åbner kun `https`-links på mæglerens eget domæne |
| "Vi har kun mobile reklame-id'er; send Deres MAID / IDFA / AAID" | enhver (en markering, ikke en type) | Markeret „Beder om et reklame-ID“. Svar med `delistd pipeline reply-adid <id> [--label phone] --send` eller feltet „Svar med reklame-ID“ på gennemgangssiden. Id'et kommer fra profilens `advertising_ids` og sendes én gang, til mæglerens egen adresse. Skriv det aldrig i en anmodningsskabelon eller i `notes:`. Svar, der er gemt tidligere, får markeringen efter `delistd monitor --reclassify` |
| Returmail / død adresse | `bounced` | `delistd bounces mark <id>`, eller sæt `email: ""` + dateret note i hånden. Slet aldrig en rigtig mægler på grund af en returmail: `MarkEmailUnreachable` i `internal/broker/broker.go` findes, så posten overlever til en senere fungerende adresse |
| Afviser med en reel lovbestemt undtagelse (FCRA / GLBA / DPPA), en ægte blindgyde | `rejected` | sæt `email: ""`, tilføj en dateret `notes:`-linje med henvisning til grundlaget; behold rækken (se posten `goodhire`) |

Et `no_data_held`-svar kræver ingen handling, men tjek det først: anmodningen flyttes kun til „Ingen data opbevaret“, når svaret er sikkert (mindst 0,7) og ikke er markeret til gennemgang. Emnelinjer som "not found" eller "no record" tæller ikke som afvisninger i sig selv; brødteksten afgør. Brug handlingen reclassify (`monitor --reclassify`) på et ældre svar, der stadig viser `rejected` og læses som ingen post. Betingede svar og anmodninger om identitetsverifikation kræver stadig gennemgang.

Reklassificering arbejder ud fra den gemte tekst uden at hente mail. Den afslutter den aktuelle anmodning og afløst afventende arbejde, kun når det seneste svar er sikkert, og beholder nyere anmodninger og opgaver, afsluttet eller sprunget over arbejde, manuel pipeline-fremdrift, de oprindelige beskeder og opgavenoterne.

"Fjern posten" kontra "tøm mailen" er en vurdering: slet, når
virksomheden reelt ikke er en mægler, og der ikke er noget at vende tilbage til; tøm +
note, når de er en mægler, De blot ikke kan nå pr. mail, eller en blindgyde, det er værd at
huske.

## Redigering af `data/brokers.yaml`

- **Daterede noter**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Føj til en eksisterende note frem for at erstatte dens historik.
- **Commits**: én posts ændring pr. commit, hvor det er praktisk, med scope `fix(brokers):` eller `chore(brokers):`. Conventional Commits; release-please læser dem.
- **Genererede filer**: `site/data/brokers.json` og `site/data/guides.json` produceres af `delistd guides` og er git-ignoreret; Hugo bygger vejledningssiderne ud fra dem (`site/content/brokers/_content.gotmpl`). Generér dem ikke igen for en dataændring.
- **Bundgrænse for antal**: efter enhver tilføjelse/fjernelse kør `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, hjemmesiden og opsætningssiden i webgrænsefladen hævder alle "1,400+": hold det sande antal på eller over 1.400, eller ret dem alle ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI fejler også under `MinSaneBrokerCount` (200).
