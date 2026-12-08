<!-- description: Kaip tvarkyti duomenų brokerių atsakymus į jūsų pašalinimo prašymus: patvirtinimai, tapatybės patikros, atsisakymai ir ką Delistd klasifikuoja automatiškai. -->

# Brokerių atsakymų tvarkymas

Ką daryti, kai duomenų brokeris atsako į pašalinimo prašymą. Daugumai atsakymų repozitorijos
keisti nereikia; tie, kuriems reikia, yra paties brokerio faktai, užfiksuojami `data/brokers.yaml`.

## Kaip atsakymai pasiekia jus

Atsakymai patenka į pašto dėžutę, iš kurios siuntėte. `delistd monitor` per IMAP ištraukia brokerių
domenų laiškus, klasifikuoja kiekvieną (`internal/inbox/classify.go`) ir įrašo
istorijos bei proceso eilutes; `delistd pipeline` parodo, kam dar reikia žmogaus.
Gautųjų skaitymas rankiniu būdu yra tas pats darbas be įrašų į duomenų bazę.

Kiekvieno prašymo būsena (išsiųsta, patvirtinta gavimo, patvirtinta, pavėlavusi) yra jūsų pašto dėžutėje ir
SQLite istorijoje; ne šioje repozitorijoje. Tik faktai apie *patį brokerį* patenka į
`data/brokers.yaml`. Kodėl čia nėra peržiūros būsenos failo, žr. [EU-NOTES.md](../EU-NOTES.md).

**Nepatikrinti siuntėjai.** Antraštę `From` galima suklastoti, todėl atsakymu, kuris atrodo kaip sėkmė ar „duomenų nėra“, pasitikima tik tada, kai gaunantis serveris už siuntėją laidavo (`dmarc=pass` arba `dkim=pass` siuntėjo domenui) arba atsakyme cituojamas `Message-ID` laiško, kurį Delistd išsiuntė tam brokeriui. Kitu atveju jis išsaugomas, pažymimas „needs review“, jo patikimumas ribojamas iki 0,5 ir proceso etapas nepaslenkamas; puslapis Pipeline jį parodo, kad perskaitytumėte. Laiškas be antraštės `Authentication-Results` laikomas nepatikrintu, o ne suklastotu. Grįžusių laiškų pranešimai tikrinami taip pat: pranešimas apie tikrą brokerio adresą be sėkmingo DMARC ar DKIM rezultato nurodomas kaip nepatikrintas ir niekada automatiškai neišvalomas.

**Kuris profilis gauna atsakymą.** Kai pašto dėžutę dalijasi keli profiliai, atsakymas priskiriamas profiliui, kurio laiškas turėjo cituojamą `Message-ID` (`In-Reply-To` arba `References`). Atsakymas, kuris nieko necituoja, atitenka profiliui, kuris tam brokeriui rašė paskutinis.

**Ryšio ribos.** `monitor` kiekvienai pašto dėžutei skiria 30 sekundžių prisijungti, 60 sekundžių vienai IMAP komandai ir iš viso 5 minutes, todėl užstrigęs serveris negali sustabdyti peržiūros.

Kai atsakymu jau pasirūpinote, perkelkite jį iš gautųjų (tinka Trash: tai
atstatoma, ir niekas čia šiukšlinės neištuština).

## Atsakymas → veiksmas

Klasifikacijos atitinka `ResponseType` faile `internal/inbox/response.go`.

| Atsakyme sakoma | Tipas | Veiksmas |
|---|---|---|
| Ištrinta / nuslopinta / „nebeturime jūsų duomenų“ | `success` | nieko: suarchyvuokite laišką |
| „Nėra įrašo / neradome jūsų“ iš tikro brokerio | `no_data_held` (No data held) | nieko: jie vis dar tikras brokeris, vėlesnis pakartotinis surinkimas gali jus vėl įtraukti |
| „Nesame duomenų brokeris“ / „tik B2B, ne mūsų sritis“ | `rejected` | pašalinkite įrašą iš `data/brokers.yaml`, tada patikrinkite skaičiaus ribą (žemiau) |
| „Šio prašymo el. paštu netvarkome – naudokite mūsų formą / portalą“ | `form_required` | nustatykite `email: ""`, nustatykite/atnaujinkite `opt_out_url` į jų nurodytą formą, pridėkite datuotą eilutę `notes:` |
| „Turime duomenis tik apie šalį X; nustokite siųsti mums prašymus iš kitur“ | - | nustatykite `countries: [XX]` (ISO kodas) ir pridėkite datuotą eilutę `notes:`; jei jie prašo pašalinti, vietoj to pašalinkite įrašą |
| Nesiims veiksmų be valstybės išduoto asmens dokumento | - | nustatykite `category: requires-id`, pridėkite datuotą eilutę `notes:` (naudotojai šią kategoriją atmeta masiškai) |
| Patvirtinimo / tapatybės nuoroda, kurią reikia spustelėti | `confirmation_required` | spustelėkite ją (arba paleiskite `delistd confirm`): duomenų keisti nereikia. `confirm` atidaro tik `https` nuorodas paties brokerio domene |
| Grįžęs laiškas / negyvas adresas | `bounced` | `delistd mark-bounced <id>`, arba rankiniu būdu nustatykite `email: ""` + datuota pastaba. Niekada netrinkite tikro brokerio dėl grįžusio laiško: `MarkEmailUnreachable` faile `internal/broker/broker.go` egzistuoja tam, kad įrašas išliktų vėlesniam veikiančiam adresui |
| Atsisako dėl tikros įstatyminės išimties (FCRA / GLBA / DPPA), tikra aklavietė | `rejected` | nustatykite `email: ""`, pridėkite datuotą eilutę `notes:` su pagrindu; įrašą pasilikite (žr. `goodhire` įrašą) |

Atsakymui `no_data_held` veiksmų nereikia, bet pirmiausia jį patikrinkite: prašymas pereina į „No data held“ tik tada, kai atsakymas patikimas (bent 0,7) ir nepažymėtas peržiūrai. Temos eilutės, pvz., „not found“ ar „no record“, savaime nelaikomos atmetimu; sprendžia turinys. Naudokite perklasifikavimo veiksmą (`monitor --reclassify`) senesniam atsakymui, kuris vis dar rodo `rejected`, o skamba kaip „įrašo nėra“. Sąlyginiams atsakymams ir tapatybės patvirtinimo prašymams vis dar reikia peržiūros.

Perklasifikavimas veikia iš išsaugoto teksto, nesiųsdamas laiškų iš naujo. Jis išsprendžia dabartinį prašymą ir pakeistą laukiantį darbą tik tada, kai naujausias atsakymas patikimas, ir palieka naujesnius prašymus bei užduotis, įvykdytą ar praleistą darbą, rankinę proceso pažangą, originalius laiškus ir užduočių pastabas.

„Pašalinti įrašą“ ar „išvalyti el. paštą“ yra sprendimo reikalas: ištrinkite, kai
įmonė tikrai nėra brokeris ir nėra prie ko grįžti; išvalykite + pridėkite
pastabą, kai tai brokeris, kurio tiesiog neįmanoma pasiekti el. paštu, arba aklavietė, vertinga prisiminti.

## `data/brokers.yaml` redagavimas

- **Datuotos pastabos**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Pridėkite prie esamos pastabos, o ne pakeiskite jos istoriją.
- **Commit'ai**: kur įmanoma, vieno įrašo pakeitimas viename commit'e, su apimtimi `fix(brokers):` arba `chore(brokers):`. Conventional Commits; release-please juos skaito.
- **Sugeneruoti failai**: `site/data/brokers.json` ir `site/data/guides.json` sukuria `delistd guides` ir jie ignoruojami git; Hugo iš jų kuria vadovų puslapius (`site/content/brokers/_content.gotmpl`). Neperkurkite jų dėl duomenų pakeitimo.
- **Skaičiaus riba**: pridėję ar pašalinę paleiskite `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md` ir `EU-NOTES.md` visi teigia „1,300+“: palaikykite tikrą skaičių ne mažesnį nei 1 300 arba pataisykite tuos dokumentus. `internal/broker` CI taip pat nepavyksta, kai skaičius mažesnis nei `MinSaneBrokerCount` (200).
