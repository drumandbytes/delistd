<!-- description: Sådan håndterer du datamæglernes svar på dine anmodninger om sletning: bekræftelser, legitimationskontrol, afvisninger, og hvad Delistd klassificerer automatisk. -->

# Håndtering af mæglersvar

Hvad du gør, når en datamægler svarer på en anmodning om sletning. De fleste svar kræver
ingen ændring i repoet; dem, der gør, er fakta på mæglerniveau, registreret i `data/brokers.yaml`.

## Hvordan svar når dig

Svar lander i den postkasse, du sendte fra. `delistd monitor` henter mail fra mæglerdomæner
over IMAP, klassificerer hver enkelt (`internal/inbox/classify.go`) og skriver
historik- og pipeline-rækkerne; `delistd pipeline` viser, hvad der stadig kræver et menneske.
At læse indbakken i hånden er det samme arbejde uden skrivninger til databasen.

Status pr. anmodning (sendt, kvitteret, bekræftet, forsinket) ligger i din postkasse og den
SQLite-historik; ikke i dette repo. Kun fakta om *selve mægleren* kommer i
`data/brokers.yaml`. Se [EU-NOTES.md](../EU-NOTES.md) for, hvorfor der ikke er nogen
fil med gennemgangsstatus her.

**Ubekræftede afsendere.** `From`-headeren kan forfalskes, så et svar, der lyder som succes eller „ingen data gemt“, stoles kun på, når den modtagende server har stået inde for afsenderen (`dmarc=pass`, eller `dkim=pass` for afsenderens domæne), eller svaret citerer `Message-ID` fra en e-mail, Delistd har sendt til den mægler. Ellers gemmes det, markeres „needs review“ med tillid begrænset til 0,5, og det rykker ikke pipeline-trinnet frem; siden Pipeline viser det, så du kan læse det. Post uden `Authentication-Results`-header regnes som ubekræftet, ikke som forfalsket. Returmeddelelser får samme kontrol: en for en ægte mæglers adresse uden bestået DMARC- eller DKIM-resultat meldes som ubekræftet og ryddes aldrig automatisk.

**Hvilken profil får et svar.** Når flere profiler deler en postkasse, registreres et svar under den profil, hvis e-mail bar den `Message-ID`, svaret citerer (`In-Reply-To` eller `References`). Et svar, der ikke citerer nogen, går til den profil, der senest skrev til den mægler.

**Forbindelsesgrænser.** `monitor` giver hver indbakke 30 sekunder til at oprette forbindelse, 60 sekunder pr. IMAP-kommando og 5 minutter i alt, så en hængende server ikke kan blokere en scanning.

Når du har handlet på et svar, så flyt det ud af indbakken (Papirkurven er fin: den kan
fortrydes, og intet her tømmer papirkurven).

## Svar → handling

Klassificeringerne svarer til `ResponseType` i `internal/inbox/response.go`.

| Svaret siger | Type | Handling |
|---|---|---|
| Sletning gennemført / undertrykt / "vi har ikke længere dine data" | `success` | ingen: arkivér mailen |
| "Ingen post / intet match for dig" fra en ægte mægler | `no_data_held` (No data held) | ingen: de er stadig en rigtig mægler, en fremtidig genindlæsning kan opføre dig igen |
| "Vi er ikke en datamægler" / "kun B2B, uden for omfanget" | `rejected` | fjern posten fra `data/brokers.yaml`, og kontrollér derefter bundgrænsen for antal (nedenfor) |
| "Vi behandler ikke dette pr. e-mail - brug vores webformular / portal" | `form_required` | sæt `email: ""`, sæt/opdatér `opt_out_url` til den formular, de nævner, tilføj en dateret `notes:`-linje |
| "Vi har kun data for land X; stop med at sende os anmodninger andre steder fra" | - | sæt `countries: [XX]` (ISO-kode) og tilføj en dateret `notes:`-linje; fjern i stedet posten, hvis de beder om fjernelse |
| Handler ikke uden et offentligt id-dokument | - | sæt `category: requires-id`, tilføj en dateret `notes:`-linje (brugere udelukker denne kategori samlet) |
| Bekræftelses- / identitetslink, der skal klikkes på | `confirmation_required` | klik på det (eller kør `delistd confirm`): ingen dataændring. `confirm` åbner kun `https`-links på mæglerens eget domæne |
| Returmail / død adresse | `bounced` | `delistd mark-bounced <id>`, eller sæt `email: ""` + dateret note i hånden. Slet aldrig en rigtig mægler på grund af en returmail: `MarkEmailUnreachable` i `internal/broker/broker.go` findes, så posten overlever til en senere fungerende adresse |
| Afviser med en reel lovbestemt undtagelse (FCRA / GLBA / DPPA), en ægte blindgyde | `rejected` | sæt `email: ""`, tilføj en dateret `notes:`-linje med henvisning til grundlaget; behold rækken (se posten `goodhire`) |

Et `no_data_held`-svar kræver ingen handling, men tjek det først: anmodningen flyttes kun til "No data held", når svaret er sikkert (mindst 0,7) og ikke er markeret til gennemgang. Emnelinjer som "not found" eller "no record" tæller ikke som afvisninger i sig selv; brødteksten afgør. Brug handlingen reclassify (`monitor --reclassify`) på et ældre svar, der stadig viser `rejected` og læses som ingen post. Betingede svar og anmodninger om identitetsverifikation kræver stadig gennemgang.

Reklassificering arbejder ud fra den gemte tekst uden at hente mail. Den afslutter den aktuelle anmodning og afløst afventende arbejde, kun når det seneste svar er sikkert, og beholder nyere anmodninger og opgaver, afsluttet eller sprunget over arbejde, manuel pipeline-fremdrift, de oprindelige beskeder og opgavenoterne.

"Fjern posten" kontra "tøm e-mailen" er en vurdering: slet, når
virksomheden reelt ikke er en mægler, og der ikke er noget at vende tilbage til; tøm +
note, når de er en mægler, du blot ikke kan nå pr. e-mail, eller en blindgyde, det er værd at
huske.

## Redigering af `data/brokers.yaml`

- **Daterede noter**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Føj til en eksisterende note frem for at erstatte dens historik.
- **Commits**: én posts ændring pr. commit, hvor det er praktisk, med scope `fix(brokers):` eller `chore(brokers):`. Conventional Commits; release-please læser dem.
- **Genererede filer**: `site/data/brokers.json` og `site/data/guides.json` produceres af `delistd guides` og er git-ignoreret; Hugo bygger vejledningssiderne ud fra dem (`site/content/brokers/_content.gotmpl`). Generér dem ikke igen for en dataændring.
- **Bundgrænse for antal**: efter enhver tilføjelse/fjernelse kør `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, hjemmesiden og opsætningssiden i weblinjefladen hævder alle "1,300+": hold det sande antal på eller over 1.300, eller ret dem alle ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI fejler også under `MinSaneBrokerCount` (200).
