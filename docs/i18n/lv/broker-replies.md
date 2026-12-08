<!-- description: Kā rīkoties ar datu brokeru atbildēm uz jūsu dzēšanas pieprasījumiem: apstiprinājumi, personas pārbaudes, atteikumi un ko Delistd klasificē automātiski. -->

# Brokeru atbilžu apstrāde

Ko darīt, kad datu brokeris atbild uz dzēšanas pieprasījumu. Lielākajai daļai atbilžu repozitorijā
izmaiņas nav vajadzīgas; tās, kurām vajag, ir paša brokera līmeņa fakti, kas tiek reģistrēti `data/brokers.yaml`.

## Kā atbildes nonāk pie jums

Atbildes nonāk pastkastē, no kuras sūtījāt. `delistd monitor` pa IMAP izvelk brokeru domēnu
pastu, klasificē katru (`internal/inbox/classify.go`) un raksta
vēstures un procesa rindas; `delistd pipeline` rāda, kam vēl vajag cilvēku.
Iesūtnes lasīšana ar roku ir tas pats darbs bez ierakstiem datubāzē.

Statuss katram pieprasījumam (nosūtīts, apstiprināts, apliecināts, nokavēts) atrodas jūsu pastkastē un
SQLite vēsturē; nevis šajā repozitorijā. Tikai fakti par *pašu brokeri* tiek ierakstīti
`data/brokers.yaml`. Kāpēc šeit nav pārskatīšanas statusa faila, skatiet [EU-NOTES.md](../EU-NOTES.md).

**Neverificēti sūtītāji.** Galveni `From` var viltot, tāpēc atbildei, kas izskatās pēc sekmīgas izpildes vai „dati nav“, uzticas tikai tad, ja saņēmējserveris par sūtītāju galvoja (`dmarc=pass` vai `dkim=pass` sūtītāja domēnam) vai atbilde citē `Message-ID` e-pastam, ko Delistd nosūtīja šim brokerim. Pretējā gadījumā tā tiek saglabāta, atzīmēta kā „needs review“, tās ticamība ierobežota līdz 0,5 un procesa posms netiek virzīts uz priekšu; lapa Pipeline to parāda, lai jūs to izlasītu. Pasts bez galvenes `Authentication-Results` tiek uzskatīts par neverificētu, nevis viltotu. Atlēkušo vēstuļu paziņojumiem ir tā pati pārbaude: paziņojums par īstu brokera adresi bez veiksmīga DMARC vai DKIM rezultāta tiek uzrādīts kā neverificēts un nekad netiek notīrīts automātiski.

**Kurš profils saņem atbildi.** Ja pastkasti koplieto vairāki profili, atbilde tiek piesaistīta profilam, kura e-pastam bija citētais `Message-ID` (`In-Reply-To` vai `References`). Atbilde, kas neko necitē, tiek piešķirta profilam, kas šim brokerim rakstīja pēdējais.

**Savienojuma ierobežojumi.** `monitor` katrai iesūtnei dod 30 sekundes savienojuma izveidei, 60 sekundes katrai IMAP komandai un kopā 5 minūtes, tāpēc uzkāries serveris nevar apturēt skenēšanu.

Kad esat rīkojies pēc atbildes, pārvietojiet to ārpus iesūtnes (der Trash: tas ir
atgriezeniski, un šeit nekas neiztukšo miskasti).

## Atbilde → darbība

Klasifikācijas atbilst `ResponseType` failā `internal/inbox/response.go`.

| Atbilde saka | Veids | Darbība |
|---|---|---|
| Dzēšana veikta / apspiesta / “mums vairs nav jūsu datu” | `success` | nekas: arhivējiet e-pastu |
| “Nav ieraksta / nav atbilstības jums” no īsta brokera | `no_data_held` (No data held) | nekas: tas joprojām ir īsts brokeris, nākotnē atkārtota datu vākšana var jūs atkal iekļaut |
| “Mēs neesam datu brokeris” / “tikai B2B, ārpus darbības jomas” | `rejected` | noņemiet ierakstu no `data/brokers.yaml`, pēc tam pārbaudiet skaita slieksni (tālāk) |
| “Mēs to neapstrādāsim pa e-pastu - izmantojiet mūsu tīmekļa veidlapu / portālu” | `form_required` | iestatiet `email: ""`, iestatiet/atsvaidziniet `opt_out_url` uz viņu nosaukto veidlapu, pievienojiet datētu `notes:` rindu |
| “Mums ir dati tikai par valsti X; pārtrauciet sūtīt mums pieprasījumus no citurienes” | - | iestatiet `countries: [XX]` (ISO kods) un pievienojiet datētu `notes:` rindu; ja viņi lūdz dzēšanu, tā vietā noņemiet ierakstu |
| Neizpildīs bez valdības izdota personu apliecinoša dokumenta | - | iestatiet `category: requires-id`, pievienojiet datētu `notes:` rindu (lietotāji šo kategoriju izslēdz masveidā) |
| Apstiprinājuma / identitātes saite, uz kuras jānoklikšķina | `confirmation_required` | noklikšķiniet uz tās (vai palaidiet `delistd confirm`): datu izmaiņu nav. `confirm` atver tikai `https` saites paša brokera domēnā |
| Atlēkšana / nedarbojoša adrese | `bounced` | `delistd mark-bounced <id>` vai ar roku iestatiet `email: ""` + datētu piezīmi. Nekad nedzēsiet īstu brokeri atlēkšanas dēļ: `MarkEmailUnreachable` failā `internal/broker/broker.go` pastāv, lai ieraksts saglabātos vēlākai darbojošai adresei |
| Atsakās, balstoties uz reālu likumisku izņēmumu (FCRA / GLBA / DPPA), īsts strupceļš | `rejected` | iestatiet `email: ""`, pievienojiet datētu `notes:` rindu ar atsauci uz pamatu; saglabājiet rindu (skatiet ierakstu `goodhire`) |

Atbilde `no_data_held` nav jāapstrādā, taču vispirms to pārbaudiet: pieprasījums pāriet uz “No data held” tikai tad, ja atbilde ir droša (vismaz 0,7) un nav atzīmēta pārskatīšanai. Tēmas rindas, piemēram, “not found” vai “no record”, paši par sevi neskaitās kā noraidījumi; izšķir teksts. Izmantojiet reklasificēšanas darbību (`monitor --reclassify`) vecākai atbildei, kas joprojām rāda `rejected` un nolasās kā “ieraksta nav”. Nosacītas atbildes un identitātes pārbaudes pieprasījumi joprojām jāpārskata.

Reklasificēšana darbojas no saglabātā teksta, neielādējot pastu. Tā atrisina pašreizējo pieprasījumu un aizstātos neizpildītos darbus tikai tad, ja jaunākā atbilde ir droša, un saglabā jaunākus pieprasījumus un uzdevumus, pabeigtu vai izlaistu darbu, manuālo procesa progresu, sākotnējos ziņojumus un uzdevumu piezīmes.

“Noņemt ierakstu” pret “notīrīt e-pastu” ir izvērtējuma jautājums: dzēsiet, kad
uzņēmums patiešām nav brokeris un nav, uz ko atgriezties; notīriet + pievienojiet
piezīmi, kad tas ir brokeris, kuru ar e-pastu vienkārši nevar sasniegt, vai strupceļš, ko vērts atcerēties.

## `data/brokers.yaml` rediģēšana

- **Datētas piezīmes**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Pievienojiet esošai piezīmei, nevis aizstājiet tās vēsturi.
- **Commit**: kur praktiski, viena ieraksta izmaiņas vienā commit, ar apjomu `fix(brokers):` vai `chore(brokers):`. Conventional Commits; release-please tos lasa.
- **Ģenerētie faili**: `site/data/brokers.json` un `site/data/guides.json` tiek izveidoti ar `delistd guides` un ir git-ignored; Hugo no tiem būvē pamācību lapas (`site/content/brokers/_content.gotmpl`). Neģenerējiet tos no jauna datu rediģēšanai.
- **Skaita slieksnis**: pēc jebkādas pievienošanas/noņemšanas palaidiet `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md` un `EU-NOTES.md` visi apgalvo “1,300+”: uzturiet patieso skaitu vismaz 1300 līmenī vai labojiet šos dokumentus. `internal/broker` CI arī neizdodas zem `MinSaneBrokerCount` (200).
