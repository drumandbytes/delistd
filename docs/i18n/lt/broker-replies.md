<!-- description: Kaip tvarkyti duomenų tarpininkų atsakymus į jūsų pašalinimo prašymus: patvirtinimai, tapatybės patikros, atsisakymai ir ką Delistd klasifikuoja automatiškai. -->

# Tarpininkų atsakymų tvarkymas

Ką daryti, kai duomenų tarpininkas atsako į pašalinimo prašymą. Daugumai atsakymų repozitorijos
keisti nereikia; tie, kuriems reikia, yra paties tarpininko faktai, užfiksuojami `data/brokers.yaml`.

## Kaip atsakymai pasiekia jus

Atsakymai patenka į pašto dėžutę, iš kurios siuntėte. `delistd monitor` per IMAP ištraukia tarpininkų
domenų laiškus, klasifikuoja kiekvieną (`internal/inbox/classify.go`) ir įrašo
istorijos bei proceso eilutes; `delistd pipeline` parodo, kam dar reikia žmogaus.
Gautųjų skaitymas rankiniu būdu yra tas pats darbas be įrašų į duomenų bazę.

Kiekvieno prašymo būsena (išsiųsta, patvirtinta gavimo, patvirtinta, pavėlavusi) yra jūsų pašto dėžutėje ir
SQLite istorijoje; ne šioje repozitorijoje. Tik faktai apie *patį tarpininką* patenka į
`data/brokers.yaml`. Kodėl čia nėra peržiūros būsenos failo, žr. [EU-NOTES.md](../EU-NOTES.md).

**Nepatikrinti siuntėjai.** Antraštę `From` galima suklastoti, todėl atsakymu, kuris atrodo kaip sėkmė ar „duomenų nėra“, pasitikima tik tada, kai gaunantis serveris laidavo už siuntėją (`dmarc=pass` arba `dkim=pass` siuntėjo domenui) arba atsakyme cituojamas `Message-ID` laiško, kurį Delistd išsiuntė tam tarpininkui. Kitu atveju jis sulaikomas: išsaugomas su žyma „Reikia peržiūros“, jo patikimumas ribojamas iki 0,5, o prašymo būsena nekeičiama; puslapis „Eiga“ jį parodo, kad perskaitytumėte. Antrašte `Authentication-Results` tikima tik tada, kai jos authserv-id sutampa su gautųjų serverio domenu, žinomu teikėju arba `inbox.auth_server_id`, o DKIM turi būti pasirašytas siuntėjo domeno (`header.d`; `header.i` tik kaip atsarginis variantas; „relaxed“ sutapimas). Laiškas be patikimos antraštės laikomas nepatikrintu, o ne suklastotu. „Pažymėti kaip peržiūrėtą“ nuima žymą ir, jei atsakymas yra sėkmės arba „duomenų nėra“ tipo, pritaiko būseną; peržiūrėtas atsakymas nebežymimas iš naujo nei per pakartotinę peržiūrą, nei per `monitor --reclassify`. Pranešimai apie grįžusius laiškus tikrinami taip pat, o grįžęs laiškas, cituojantis Delistd išsiųstą `Message-ID`, taip pat laikomas patikrintu; bet kuris kitas pranešimas apie tikrą tarpininko adresą nurodomas kaip nepatikrintas ir išvalomas tik su `bounces clear --include-unverified`. Atsakymo puslapis ir `delistd pipeline replies` nurodo, kodėl jo siuntėjas nepatvirtintas.

**Atsakymo tipo nustatymas patiems.** Kai klasifikatorius negali nustatyti, ką atsakymas reiškia („We do not hold any personal data about you“, „The data related to the details you provided has been deleted“), atidarykite jį iš „Reikia peržiūros“ ir peržiūros puslapyje naudokite „Tipą nustatykite patys“: completed, no data held, form required, confirmation required arba rejected. Tipas išsaugomas su visišku patikimumu, žymos nuimamos, pakartotinė peržiūra ar `delistd monitor --reclassify` jo nebekeičia, o naujausias tarpininko prašymas pereina į atitinkamą etapą taip pat, lyg atsakymas būtų atėjęs jau taip suklasifikuotas (atsakymas, senesnis už paskutinį siuntimą, etapo nekeičia). CLI daro tą patį: `delistd pipeline replies --needs-review` juos išvardija, o `delistd pipeline review <id> [--type t]` vieną užbaigia.

**Priminimo laiškai.** Kai įjungta `options.followup`, tarpininkas, iš kurio pasibaigus terminui negauta visiškai jokio atsakymo, per kitą siuntimą gauna priminimo laišką (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); istorijoje ir įrodymų ataskaitoje jis rodomas tuo šablono pavadinimu. Bet koks atsakymas, įskaitant grįžusį laišką ar nesuklasifikuotą atsakymą, kitą siuntimą vėl paverčia paprastu prašymu, todėl suklasifikuokite atsakymus prieš kitą ciklą. Tarpininko, kuris tyli ir po priminimo, neklausiama iš naujo iki `resend_after_days`; vietoj to parenkite skundą su `delistd complaint`.

**Minimalūs laiškai.** Kai įjungta `options.minimal_details`, laiškuose nurodomas tik vardas, el. paštas ir šalis, todėl tikėkitės daugiau atsakymų „mums reikia daugiau informacijos, kad jus rastume“. Į juos atsakykite patys, pateikdami papildomus duomenis, kurių tarpininkas prašo; tai numatytas kompromisas, o ne tarpininko klaida.

**Atsakymai iš kito domeno.** Atsakymas su tarpininku susiejamas pirmiausia pagal siuntėjo domeną, paskui pagal jo subdomeną (`mg.mailer.intelius.com` atitinka `intelius.com`). Pirmenybę turi artimiausias indeksuotas pirminis domenas, o bendros platformos, tokios kaip `hubspot.com`, subdomenų neturi.

Privatumo platforma arba pagalbos tarnybos sistema (OneTrust, Zendesk, Jira), atsakanti iš savo domeno, susiejama per `Message-ID`, kurį ji cituoja antraštėje `In-Reply-To` arba `References`: tarpininkas yra tas, kurio prašymas turėjo tą id. Cituojamas id tik parodo, kaip atsakymas buvo rastas, todėl tokio siuntėjo sėkmės ar „duomenų nėra“ atsakymui vis tiek reikia sėkmingo `dmarc` arba `dkim` rezultato, antraip jis sulaikomas peržiūrai.

Kai niekas iš to netinka, `delistd monitor --unmatched` išvardija naujausius laiškus, kurie atrodo kaip atsakymas (privatumo platformos domenas arba su privatumu susijusi tema), o `delistd monitor --attach <message-id> --broker <id>` vieną iš jų priskiria jūsų nurodytam tarpininkui. Puslapyje „Eiga“ tas pats yra „Nesusietieji atsakymai“, tada „Priskirti šiam tarpininkui“. Jūs jį perskaitėte, todėl laikoma, kad už jį laiduota, o jo paties `Message-ID` išsaugomas, kad kitas platformos atsakymas toje gijoje būtų susietas savaime. Kol nepriskiriate, niekas neišsaugoma.

Vis tiek nesusiejami: atsakymas iš kito domeno, kuris necituoja nieko iš mūsų laiško (daugelis bilietų sistemų pirmąjį patvirtinimą siunčia kaip naują giją), ir atsakymas į prašymą, kurio `Message-ID` neišsaugotas, pavyzdžiui, pažymėtą kaip išsiųstą rankomis.

**Kuris profilis gauna atsakymą.** Kai pašto dėžutę dalijasi keli profiliai, atsakymas priskiriamas profiliui, kurio laiškas turėjo cituojamą `Message-ID` (`In-Reply-To` arba `References`). Atsakymas, kuris nieko necituoja, atitenka profiliui, kuris tam tarpininkui rašė paskutinis.

**Ryšio ribos.** `monitor` kiekvienai pašto dėžutei skiria 30 sekundžių prisijungti, 60 sekundžių vienai IMAP komandai ir iš viso 5 minutes, todėl užstrigęs serveris negali sustabdyti peržiūros.

Kai atsakymu jau pasirūpinote, perkelkite jį iš gautųjų (tinka Trash: tai
atstatoma, ir niekas čia šiukšlinės neištuština).

## Atsakymas → veiksmas

Klasifikacijos atitinka `ResponseType` faile `internal/inbox/response.go`.

| Atsakyme sakoma | Tipas | Veiksmas |
|---|---|---|
| Ištrinta / nuslopinta / „nebeturime jūsų duomenų“ | `success` | nieko: suarchyvuokite laišką |
| „Nėra įrašo / neradome jūsų“ iš tikro tarpininko | `no_data_held` (Duomenų nelaikoma) | nieko: jie vis dar tikras tarpininkas, vėlesnis pakartotinis surinkimas gali jus vėl įtraukti |
| „Nesame duomenų tarpininkas“ / „tik B2B, ne mūsų sritis“ | `rejected` | patikrinkite jo privatumo politiką. Jei jis neturi duomenų apie žmones, išskyrus savo klientus: pašalinkite įrašą iš `data/brokers.yaml`, tada patikrinkite skaičiaus ribą (žemiau). Jei turi žmones tik pagal jų darbo pareigas: nustatykite `b2b: true` ir pridėkite pastabą su data. Jei B2B įmonė prašo išbraukti ją iš sąrašo: pašalinkite ją ir įrašykite į [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| „Šio prašymo el. paštu netvarkome – naudokite mūsų formą / portalą“ | `form_required` | nustatykite `email: ""`, nustatykite/atnaujinkite `opt_out_url` į jų nurodytą formą, pridėkite datuotą eilutę `notes:` |
| „Turime duomenis tik apie šalį X; nustokite siųsti mums prašymus iš kitur“ | - | nustatykite `countries: [XX]` (ISO kodas) ir pridėkite datuotą eilutę `notes:`; jei jie prašo pašalinti, vietoj to pašalinkite įrašą |
| Nesiims veiksmų be valstybės išduoto asmens dokumento | - | pirmiausia atsisakykite su `delistd pipeline refuse-id <id> --send` (GDPR ir UK GDPR prašymai). Jei jie nenusileidžia: nustatykite `category: requires-id`, pridėkite datuotą eilutę `notes:` (naudotojai šią kategoriją atmeta masiškai) |
| Patvirtinimo / tapatybės nuoroda, kurią reikia spustelėti | `confirmation_required` | spustelėkite ją (arba paleiskite `delistd confirm`): duomenų keisti nereikia. `confirm` atidaro tik `https` nuorodas paties tarpininko domene |
| „Turime tik mobiliuosius reklamos ID; atsiųskite savo MAID / IDFA / AAID“ | bet kuris (žyma, ne tipas) | Pažymima „Prašo reklamos identifikatoriaus“. Atsakykite su `delistd pipeline reply-adid <id> [--label phone] --send` arba peržiūros puslapio laukeliu „Atsakyti reklamos identifikatoriumi“. ID imamas iš profilio `advertising_ids` ir siunčiamas vieną kartą, paties tarpininko adresu. Niekada nerašykite jo į prašymo šabloną ar `notes:`. Anksčiau išsaugoti atsakymai žymą gauna po `delistd monitor --reclassify` |
| Grįžęs laiškas / negyvas adresas | `bounced` | `delistd bounces mark <id>`, arba rankiniu būdu nustatykite `email: ""` + datuota pastaba. Niekada netrinkite tikro tarpininko dėl grįžusio laiško: `MarkEmailUnreachable` faile `internal/broker/broker.go` egzistuoja tam, kad įrašas išliktų vėlesniam veikiančiam adresui |
| Atsisako dėl tikros įstatyminės išimties (FCRA / GLBA / DPPA), tikra aklavietė | `rejected` | nustatykite `email: ""`, pridėkite datuotą eilutę `notes:` su pagrindu; įrašą pasilikite (žr. `goodhire` įrašą) |

Atsakymui `no_data_held` veiksmų nereikia, bet pirmiausia jį patikrinkite: prašymas pereina į „Duomenų nelaikoma“ tik tada, kai atsakymas patikimas (bent 0,7) ir nepažymėtas peržiūrai. Temos eilutės, pvz., „not found“ ar „no record“, savaime nelaikomos atmetimu; sprendžia turinys. Naudokite perklasifikavimo veiksmą (`monitor --reclassify`) senesniam atsakymui, kuris vis dar rodo `rejected`, o skamba kaip „įrašo nėra“. Sąlyginiams atsakymams ir tapatybės patvirtinimo prašymams vis dar reikia peržiūros.

Perklasifikavimas veikia iš išsaugoto teksto, laiškų iš serverio iš naujo neatsisiunčiant. Jis išsprendžia dabartinį prašymą ir pakeistą laukiantį darbą tik tada, kai naujausias atsakymas patikimas, ir palieka naujesnius prašymus bei užduotis, įvykdytą ar praleistą darbą, rankinę proceso pažangą, originalius laiškus ir užduočių pastabas.

„Pašalinti įrašą“ ar „išvalyti el. paštą“ yra sprendimo reikalas: ištrinkite, kai
įmonė tikrai nėra tarpininkas ir nėra prie ko grįžti; išvalykite + pridėkite
pastabą, kai tai tarpininkas, kurio tiesiog neįmanoma pasiekti el. paštu, arba aklavietė, vertinga prisiminti.

## `data/brokers.yaml` redagavimas

- **Datuotos pastabos**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Pridėkite prie esamos pastabos, o ne pakeiskite jos istoriją.
- **Commit'ai**: kur įmanoma, vieno įrašo pakeitimas viename commit'e, su apimtimi `fix(brokers):` arba `chore(brokers):`. Conventional Commits; release-please juos skaito.
- **Sugeneruoti failai**: `site/data/brokers.json` ir `site/data/guides.json` sukuria `delistd guides` ir jie ignoruojami git; Hugo iš jų kuria vadovų puslapius (`site/content/brokers/_content.gotmpl`). Neperkurkite jų dėl duomenų pakeitimo.
- **Skaičiaus riba**: pridėję ar pašalinę įrašą paleiskite `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, svetainė ir žiniatinklio sąrankos puslapis teigia „1,400+“: palaikykite tikrąjį skaičių ne mažesnį nei 1 400 arba pataisykite juos visus ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI taip pat nepavyksta, kai skaičius mažesnis nei `MinSaneBrokerCount` (200).
