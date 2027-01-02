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

**Kontrollimata saatjad.** Päis `From` on võltsitav, seega usaldatakse vastust, mis näib edu või "andmeid ei hoita" kinnitusena, ainult siis, kui vastuvõttev server kinnitas saatja eest (`dmarc=pass` või `dkim=pass` saatja domeenile) või vastus tsiteerib `Message-ID`-d e-kirjast, mille Delistd sellele vahendajale saatis. Vastasel juhul see hoitakse: salvestatakse märkega „Vajab läbivaatust“ ja selle usaldusväärsus piiratakse väärtusega 0,5, ilma taotluse staatust muutmata; leht „Töövoog“ näitab seda, et saaksite selle läbi lugeda. Päis `Authentication-Results` on usaldatav ainult siis, kui selle authserv-id vastab postkasti hosti domeenile, tuntud pakkujale või `inbox.auth_server_id`-le, ja DKIM peab olema allkirjastatud saatja domeeni poolt (`header.d`; `header.i` ainult varuvariandina; lõtv joondus). Post ilma usaldatava päiseta loetakse kontrollimata, mitte võltsituks. „Märgi läbivaadatuks“ eemaldab märke ja edu- või andmeid-pole-vastuse puhul rakendab oleku; läbi vaadatud vastust ei märgita uuesti ei uuesti skaneerimisel ega käsuga `monitor --reclassify`. Tagasipõrketeated läbivad sama kontrolli ja tagasipõrge, mis tsiteerib Delistdi saadetud `Message-ID`-d, loetakse samuti kontrollituks; mis tahes muu tõelise vahendaja aadressi kohta teatatakse kontrollimata ja see tühjendatakse ainult käsuga `bounces clear --include-unverified`. Vastuse leht ja `delistd pipeline replies` näitavad, miks selle saatjat ei kinnitatud.

**Vastuse tüübi ise määramine.** Kui klassifitseerija ei suuda aru saada, mida vastus tähendab („We do not hold any personal data about you“, „The data related to the details you provided has been deleted“), avage see lehelt „Vajab läbivaatust“ ja kasutage läbivaatuslehel valikut „Määrake tüüp ise“: completed, no data held, form required, confirmation required või rejected. Tüüp salvestatakse täieliku usaldusväärsusega, märked kustuvad, uuesti skaneerimine või `delistd monitor --reclassify` jätab selle rahule ja vahendaja viimane taotlus liigub vastavasse etappi, nagu oleks vastus saabunud nii klassifitseerituna (viimasest saatmisest vanem vastus jätab etapi puutumata). CLI teeb sama: `delistd pipeline replies --needs-review` loetleb need ja `delistd pipeline review <id> [--type t]` lahendab ühe.

**Järelkirjad.** Kui `options.followup` on sees, saab vahendaja, kes ei ole pärast tähtaega üldse vastanud, järgmisel saatmisel järelkirja (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); see kuvatakse ajaloos ja tõenditearuandes selle malli nime all. Iga vastus, sealhulgas tagasipõrge või klassifitseerimata kiri, teeb järgmisest saatmisest taas tavalise taotluse, seega klassifitseerige vastused enne järgmist tsüklit. Vahendajalt, kes on pärast järelkirja ikka vait, ei küsita uuesti enne `resend_after_days`; koostage selle asemel kaebus käsuga `delistd complaint`.

**Minimaalsed kirjad.** Kui `options.minimal_details` on sees, on kirjades ainult nimi, e-post ja riik, seega oodake rohkem vastuseid kujul „me vajame teie leidmiseks rohkem teavet“. Vastake neile käsitsi lisaandmetega, mida vahendaja küsib; see on kavandatud kompromiss, mitte vahendaja viga.

**Vastused teiselt domeenilt.** Vastus seostatakse vahendajaga esmalt saatja domeeni järgi, seejärel selle alamdomeeni järgi (`mg.mailer.intelius.com` domeenile `intelius.com`). Võidab lähim indekseeritud ülemdomeen ja jagatud platvormidel nagu `hubspot.com` ei ole alamdomeene.

Privaatsusplatvorm või tugikeskus (OneTrust, Zendesk, Jira), mis vastab oma domeenilt, seostatakse `Message-ID` kaudu, mida see tsiteerib päistes `In-Reply-To` või `References`: vahendaja on see, kelle taotlus selle id-d kandis. Tsiteeritud id on viis, kuidas vastus leiti, seega vajab sellise saatja edu- või andmeid-pole-vastus ikkagi läbivat `dmarc` või `dkim` tulemust, muidu hoitakse see läbivaatuseks.

Kui miski sellest ei sobi, loetleb `delistd monitor --unmatched` hiljutised kirjad, mis näevad välja nagu vastus (privaatsusplatvormi domeen või privaatsust meenutav teema), ja `delistd monitor --attach <message-id> --broker <id>` paigutab ühe teie nimetatud vahendaja alla. Te loete seda, seega loetakse see kinnitatuks, ja selle enda `Message-ID` jäetakse meelde, et platvormi järgmine vastus samas lõimes sobiks ise. Midagi ei salvestata enne, kui te selle lisate.

Ikka veel seostamata: vastus teiselt domeenilt, mis ei tsiteeri meie kirjast midagi (paljud piletisüsteemid saadavad esimese kinnituse uue lõimena), ja vastus taotlusele, millel ei ole salvestatud `Message-ID`-d, näiteks käsitsi saadetuks märgitule.

**Millise profiili vastus on.** Kui mitu profiili jagab postkasti, paigutatakse vastus profiili alla, mille e-kiri kandis tsiteeritud `Message-ID`-d (`In-Reply-To` või `References`). Vastus, mis ei tsiteeri ühtegi, läheb profiilile, mis viimati sellele vahendajale kirjutas.

**Ühenduse piirangud.** `monitor` annab igale sisendkaustale 30 sekundit ühendumiseks, 60 sekundit IMAP-käsu kohta ja kokku 5 minutit, et rippuv server ei saaks skaneerimist seisma jätta.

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
| "Kirjet pole / teiega sobivust ei leitud" tõeliselt vahendajalt | `no_data_held` („Andmeid ei hoita“) | pole vaja: nad on endiselt tõeline vahendaja, hilisem uuesti kraapimine võib teid uuesti nimekirja lisada |
| "Me ei ole andmevahendaja" / "ainult B2B, ei kuulu ulatusse" | `rejected` | kontrollige ettevõtte privaatsusteadet. Kui tal pole andmeid inimeste kohta peale oma klientide: eemaldage kirje failist `data/brokers.yaml`, seejärel kontrollige arvu alampiiri (allpool). Kui ta hoiab inimesi ainult nende tööalases rollis: määrake `b2b: true` ja lisage kuupäevaga märge. Kui B2B-ettevõte palub end nimekirjast eemaldada: eemaldage ta ja märkige ta faili [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| "Me ei töötle seda e-posti teel - kasutage meie veebivormi / portaali" | `form_required` | määrake `email: ""`, määrake/värskendage `opt_out_url` nende nimetatud vormile, lisage kuupäevastatud rida `notes:` |
| "Me hoiame andmeid ainult riigi X kohta; lõpetage mujalt taotluste saatmine" | - | määrake `countries: [XX]` (ISO kood) ja lisage kuupäevastatud rida `notes:`; kui nad paluvad eemaldamist, eemaldage kirje hoopis |
| Ei tegutse ilma valitsuse isikut tõendava dokumendita | - | keelduge kõigepealt käsuga `delistd pipeline refuse-id <id> --send` (GDPR-i ja UK GDPR-i taotlused). Kui nad jäävad oma nõude juurde: määrake `category: requires-id`, lisage kuupäevastatud rida `notes:` (kasutajad jätavad selle kategooria hulgi välja) |
| Kinnitus- / identiteedilink, mida klõpsata | `confirmation_required` | klõpsake seda (või käivitage `delistd confirm`): andmemuudatust pole. `confirm` avab ainult `https`-linke vahendaja enda domeenil |
| „Me hoiame ainult mobiilseid reklaami-ID-sid; saatke oma MAID / IDFA / AAID“ | mis tahes (märge, mitte tüüp) | Märgitud „Küsib reklaami-ID-d“. Vastake käsuga `delistd pipeline reply-adid <id> [--label phone] --send` või läbivaatuslehe kastiga „Vasta reklaami-ID-ga“. ID tuleb profiili `advertising_ids` väljalt ja läheb ühe korra vahendaja enda aadressile. Ärge kunagi pange seda taotluse malli ega `notes:` sisse. Varem salvestatud vastused saavad märke pärast `delistd monitor --reclassify` |
| Tagasipõrge / surnud aadress | `bounced` | `delistd bounces mark <id>`, või määrake käsitsi `email: ""` + kuupäevastatud märkus. Ärge kunagi kustutage tõelist vahendajat tagasipõrke pärast: `MarkEmailUnreachable` failis `internal/broker/broker.go` on olemas selleks, et kirje säiliks hilisema töötava aadressi jaoks |
| Keeldub tõelise seadusliku erandi alusel (FCRA / GLBA / DPPA), tõeline ummiktee | `rejected` | määrake `email: ""`, lisage kuupäevastatud rida `notes:`, viidates alusele; hoidke rida alles (vaadake kirjet `goodhire`) |

Vastus `no_data_held` ei vaja tegevust, kuid kontrollige see enne üle: taotlus liigub staatusesse „Andmeid ei hoita“ ainult siis, kui vastus on kindel (vähemalt 0,7) ja pole läbivaatuseks märgitud. Teemaread nagu "not found" või "no record" ei loe iseenesest keeldumiseks; otsustab sisu. Kasutage uuesti klassifitseerimise tegevust (`monitor --reclassify`) vanema vastuse puhul, mis näitab ikka veel `rejected` ja loeb nagu kirjet-pole. Tingimuslikud vastused ja isikukontrolli taotlused vajavad endiselt läbivaatust.

Uuesti klassifitseerimine töötab salvestatud tekstist, ilma posti tõmbamata. See lahendab praeguse taotluse ja asendatud ootel töö ainult siis, kui viimane vastus on kindel, ning säilitab uuemad taotlused ja ülesanded, lõpetatud või vahelejäetud töö, käsitsi töövoo edenemise, originaalsõnumid ja ülesannete märkused.

"Kirje eemaldamine" vs. "e-posti tühjendamine" on hinnang: kustutage, kui
ettevõte ei ole tõesti vahendaja ja pole, kuhu tagasi tulla; tühjendage + märkus,
kui nad on vahendaja, kellega te lihtsalt e-posti teel ühendust ei saa, või
meeldejätmist väärt ummiktee.

## Faili `data/brokers.yaml` muutmine

- **Kuupäevastatud märkused**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Lisage olemasolevale märkusele juurde, mitte ei asendage selle ajalugu.
- **Commit'id**: võimalusel ühe kirje jagu muudatust commit'i kohta, skoobiga `fix(brokers):` või `chore(brokers):`. Conventional Commits; release-please loeb neid.
- **Genereeritud failid**: `site/data/brokers.json` ja `site/data/guides.json` toodab `delistd guides` ja need on git-ignoreeritud; Hugo ehitab neist juhendilehed (`site/content/brokers/_content.gotmpl`). Ärge genereerige neid andmemuudatuse pärast uuesti.
- **Arvu alampiir**: pärast mis tahes lisamist/eemaldamist käivitage `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, veebisait ja veebi seadistusleht väidavad kõik "1,400+": hoidke tegelik arv vähemalt 1400 juures või parandage need kõik ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI ebaõnnestub samuti alla `MinSaneBrokerCount` (200).
