<!-- description: Kuidas käsitleda andmevahendajate vastuseid teie kustutamistaotlustele: kinnitused, isikukontrollid, keeldumised ja mida Delistd automaatselt klassifitseerib. -->

# Vahendajate vastuste käsitlemine

Mida teha, kui andmevahendaja kustutamistaotlusele vastab. Enamik vastuseid ei vaja
repos muudatust; need, mis vajavad, on vahendajatasandi faktid, mis salvestatakse
faili `data/brokers.yaml`.

## Kuidas vastused teieni jõuavad

Vastused saabuvad postkasti, kust saatsite. `delistd monitor` tõmbab IMAP-i kaudu
vahendajate domeenidelt tuleva posti, klassifitseerib iga kirja
(`internal/inbox/classify.go`) ning kirjutab ajaloo ja töövoo read;
`delistd pipeline` näitab, mis vajab veel inimest. Sisendkausta käsitsi
lugemine on sama töö ilma andmebaasi kirjutamiseta.

Taotluspõhine staatus (saadetud, kättesaamine kinnitatud, kinnitatud, tähtajast
möödas) elab teie postkastis ja SQLite ajaloos; mitte selles repos. Faili
`data/brokers.yaml` lähevad ainult faktid *vahendaja enda* kohta. Vaadake
[EU-NOTES.md](../EU-NOTES.md), miks siin ülevaatuse staatuse faili ei ole.

Kui olete vastuse peale tegutsenud, viige see sisendkaustast välja (Trash sobib:
see on tagasipööratav ja siin ei tühjenda miski prügikasti).

## Vastus → tegevus

Klassifikatsioonid vastavad `ResponseType` failis `internal/inbox/response.go`.

| Vastus ütleb | Tüüp | Tegevus |
|---|---|---|
| Kustutamine tehtud / allasurutud / "me ei hoia enam teie andmeid" | `success` | pole vaja: arhiveerige kiri |
| "Kirjet pole / teiega sobivust ei leitud" tõelisest vahendajast | `no_data_held` (No data held) | pole vaja: nad on endiselt tõeline vahendaja, hilisem uuesti kraapimine võib teid uuesti nimekirja lisada |
| "Me ei ole andmevahendaja" / "ainult B2B, ei kuulu ulatusse" | `rejected` | eemaldage kirje failist `data/brokers.yaml`, seejärel kontrollige arvu alampiiri (allpool) |
| "Me ei töötle seda e-posti teel - kasutage meie veebivormi / portaali" | `form_required` | määrake `email: ""`, määrake/värskendage `opt_out_url` nende nimetatud vormile, lisage kuupäevastatud rida `notes:` |
| "Me hoiame andmeid ainult riigi X kohta; lõpetage mujalt taotluste saatmine" | - | määrake `countries: [XX]` (ISO kood) ja lisage kuupäevastatud rida `notes:`; kui nad paluvad eemaldamist, eemaldage kirje hoopis |
| Ei tegutse ilma valitsuse isikut tõendava dokumendita | - | määrake `category: requires-id`, lisage kuupäevastatud rida `notes:` (kasutajad jätavad selle kategooria hulgi välja) |
| Kinnitus- / identiteedilink, mida klõpsata | `confirmation_required` | klõpsake seda (või käivitage `delistd confirm`): andmemuudatust pole |
| Tagasipõrge / surnud aadress | `bounced` | `delistd mark-bounced <id>`, või määrake käsitsi `email: ""` + kuupäevastatud märkus. Ärge kunagi kustutage tõelist vahendajat tagasipõrke pärast: `MarkEmailUnreachable` failis `internal/broker/broker.go` on olemas selleks, et kirje säiliks hilisema töötava aadressi jaoks |
| Keeldub tõelise seadusliku erandi alusel (FCRA / GLBA / DPPA), tõeline ummiktee | `rejected` | määrake `email: ""`, lisage kuupäevastatud rida `notes:`, viidates alusele; hoidke rida alles (vaadake kirjet `goodhire`) |

Vastus `no_data_held` ei vaja tegevust, kuid kontrollige see enne üle: taotlus liigub staatusesse "No data held" ainult siis, kui vastus on kindel (vähemalt 0,7) ja pole ülevaatuseks märgitud. Teemaread nagu "not found" või "no record" ei loe iseenesest keeldumiseks; otsustab sisu. Kasutage uuesti klassifitseerimise tegevust (`monitor --reclassify`) vanema vastuse puhul, mis näitab ikka veel `rejected` ja loeb nagu kirjet-pole. Tingimuslikud vastused ja isikukontrolli taotlused vajavad endiselt ülevaatust.

Uuesti klassifitseerimine töötab salvestatud tekstist, ilma posti tõmbamata. See lahendab praeguse taotluse ja asendatud ootel töö ainult siis, kui viimane vastus on kindel, ning säilitab uuemad taotlused ja ülesanded, lõpetatud või vahelejäetud töö, käsitsi töövoo edenemise, originaalsõnumid ja ülesannete märkused.

"Kirje eemaldamine" vs. "e-posti tühjendamine" on hinnang: kustutage, kui
ettevõte ei ole tõesti vahendaja ja pole, kuhu tagasi tulla; tühjendage + märkus,
kui nad on vahendaja, kellega te lihtsalt e-posti teel ühendust ei saa, või
meeldejätmist väärt ummiktee.

## Faili `data/brokers.yaml` muutmine

- **Kuupäevastatud märkused**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Lisage olemasolevale märkusele juurde, mitte ei asendage selle ajalugu.
- **Commit'id**: võimalusel ühe kirje jagu muudatust commit'i kohta, skoobiga `fix(brokers):` või `chore(brokers):`. Conventional Commits; release-please loeb neid.
- **Genereeritud failid**: `site/data/brokers.json` ja `site/data/guides.json` toodab `delistd guides` ja need on git-ignoreeritud; Hugo ehitab neist juhendilehed (`site/content/brokers/_content.gotmpl`). Ärge genereerige neid andmemuudatuse pärast uuesti.
- **Arvu alampiir**: pärast mis tahes lisamist/eemaldamist käivitage `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md` ja `EU-NOTES.md` väidavad kõik "1,000+": hoidke tegelik arv vähemalt 1000 juures või parandage need dokumendid. `internal/broker` CI ebaõnnestub samuti alla `MinSaneBrokerCount` (200).
