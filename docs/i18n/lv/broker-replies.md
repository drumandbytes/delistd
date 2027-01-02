<!-- description: Kā rīkoties ar datu brokeru atbildēm uz jūsu dzēšanas pieprasījumiem: apstiprinājumi, personas pārbaudes, atteikumi un ko Delistd klasificē automātiski. -->

# Brokeru atbilžu apstrāde

Ko darīt, kad datu brokeris atbild uz dzēšanas pieprasījumu. Lielākajai daļai atbilžu repozitorijā
izmaiņas nav vajadzīgas; tās, kurām vajag, ir paša brokera līmeņa fakti, kas tiek reģistrēti `data/brokers.yaml`.

## Kā atbildes nonāk pie jums

Atbildes nonāk pastkastē, no kuras sūtījāt. `delistd monitor` pa IMAP izvelk brokeru domēnu
pastu, klasificē katru (`internal/inbox/classify.go`) un raksta
vēstures un procesa rindas; `delistd pipeline` rāda, kam vēl vajag cilvēku.
Iesūtnes lasīšana ar roku ir tas pats darbs bez ierakstiem datubāzē.

Statuss katram pieprasījumam (nosūtīts, saņemšana apstiprināta, dzēšana apstiprināta, nokavēts) atrodas jūsu pastkastē un
SQLite vēsturē; nevis šajā repozitorijā. Tikai fakti par *pašu brokeri* tiek ierakstīti
`data/brokers.yaml`. Kāpēc šeit nav pārskatīšanas statusa faila, skatiet [EU-NOTES.md](../EU-NOTES.md).

**Neverificēti sūtītāji.** Galveni `From` var viltot, tāpēc atbildei, kas izskatās pēc sekmīgas izpildes vai “datu nav”, uzticas tikai tad, ja saņēmējserveris par sūtītāju galvojis (`dmarc=pass` vai `dkim=pass` sūtītāja domēnam) vai atbilde citē tāda e-pasta `Message-ID`, ko Delistd nosūtīja šim brokerim. Pretējā gadījumā tā tiek aizturēta: saglabāta ar atzīmi “Jāpārskata”, tās ticamība ierobežota līdz 0,5 un pieprasījuma statuss nemainās; lapa Process to parāda, lai jūs to izlasītu. Galvenei `Authentication-Results` uzticas tikai tad, ja tās authserv-id atbilst iesūtnes hosta domēnam, zināmam pakalpojumu sniedzējam vai `inbox.auth_server_id`, un DKIM jābūt parakstītam ar sūtītāja domēnu (`header.d`; `header.i` tikai kā rezerve; relaxed alignment). Pasts bez uzticamas galvenes skaitās neverificēts, nevis viltots. “Atzīmēt kā pārskatītu” noņem atzīmi un sekmīgas vai “datu nav” atbildes gadījumā piemēro statusu; pārskatīta atbilde netiek atzīmēta atkārtoti ne pēc atkārtotas skenēšanas, ne pēc `monitor --reclassify`. Atlēkšanas paziņojumiem tiek veikta tā pati pārbaude, un atlēkšana, kas citē Delistd nosūtītu `Message-ID`, arī skaitās verificēta; jebkura cita atlēkšana par īstu brokera adresi tiek uzrādīta kā neverificēta un tiek notīrīta tikai ar `bounces clear --include-unverified`. Atbildes lapa un `delistd pipeline replies` norāda, kāpēc tās sūtītājs nav verificēts.

**Atbildes veida iestatīšana pašam.** Ja klasifikators nevar noteikt, ko atbilde nozīmē (“We do not hold any personal data about you”, “The data related to the details you provided has been deleted”), atveriet to no “Jāpārskata” un pārskatīšanas lapā izmantojiet “Iestatiet veidu paši”: completed, no data held, form required, confirmation required vai rejected. Veids tiek saglabāts ar pilnu ticamību, atzīmes tiek noņemtas, atkārtota skenēšana vai `delistd monitor --reclassify` to vairs nemaina, un brokera jaunākais pieprasījums pāriet uz atbilstošo posmu, tāpat kā tad, ja atbilde jau būtu pienākusi ar šādu klasifikāciju (atbilde, kas ir vecāka par pēdējo nosūtīšanu, posmu nemaina). CLI to pašu dara ar `delistd pipeline replies --needs-review`, lai tās uzskaitītu, un `delistd pipeline review <id> [--type t]`, lai vienu noslēgtu.

**Atgādinājuma vēstules.** Ja `options.followup` ir ieslēgts, brokeris, no kura pēc termiņa beigām nav saņemta nekāda atbilde, nākamajā sūtīšanā saņem atgādinājuma vēstuli (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`); vēsturē un pierādījumu pārskatā tā redzama ar šo veidnes nosaukumu. Jebkura atbilde, arī atlēkšana vai neklasificēta atbilde, nākamo sūtījumu atkal padara par parastu pieprasījumu, tāpēc klasificējiet atbildes pirms nākamā cikla. Brokerim, kas klusē arī pēc atgādinājuma, līdz `resend_after_days` vairs netiek rakstīts; tā vietā sagatavojiet sūdzību ar `delistd complaint`.

**Minimālās vēstules.** Ja `options.minimal_details` ir ieslēgts, vēstulēs ir tikai vārds, e-pasts un valsts, tāpēc gaidiet vairāk atbilžu “mums vajag vairāk informācijas, lai jūs atrastu”. Uz tām atbildiet ar roku, norādot papildu datus, ko brokeris lūdz; tas ir paredzētais kompromiss, nevis brokera vaina.

**Atbildes no cita domēna.** Atbilde tiek piesaistīta brokerim vispirms pēc sūtītāja domēna, pēc tam pēc tā apakšdomēna (`mg.mailer.intelius.com` domēnam `intelius.com`). Priekšroka ir tuvākajam indeksētajam virsdomēnam, un koplietotām platformām, piemēram, `hubspot.com`, apakšdomēni nepieder.

Privātuma platforma vai palīdzības dienests (OneTrust, Zendesk, Jira), kas atbild no sava domēna, tiek piesaistīts pēc `Message-ID`, ko tas citē galvenē `In-Reply-To` vai `References`: brokeris ir tas, kura pieprasījumam bija šis id. Citētais id ir veids, kā atbilde atrasta, tāpēc sekmīgai vai “datu nav” atbildei no šāda sūtītāja tik un tā vajag sekmīgu `dmarc` vai `dkim` rezultātu, citādi tā tiek aizturēta pārskatīšanai.

Ja nekas no tā neatbilst, `delistd monitor --unmatched` uzskaita nesenas vēstules, kas izskatās pēc atbildes (privātuma platformas domēns vai ar privātumu saistīta tēma), un `delistd monitor --attach <message-id> --broker <id>` vienu no tām piesaista jūsu nosauktajam brokerim. Lapā Process tas pats ir “Nesaistītās atbildes”, pēc tam “Piešķirt šim brokerim”. Jūs to izlasījāt, tāpēc tā skaitās apliecināta, un tās `Message-ID` tiek saglabāts, lai platformas nākamā atbilde šajā sarakstē tiktu piesaistīta pati. Kamēr nepiesaistāt, nekas netiek saglabāts.

Joprojām netiek piesaistīta: atbilde no cita domēna, kas necitē neko no mūsu sūtītā (daudzas pieteikumu sistēmas pirmo apstiprinājumu sūta kā jaunu sarakstes pavedienu), un atbilde uz pieprasījumu, kuram nav saglabāta `Message-ID`, piemēram, ar roku kā nosūtītu atzīmētam.

**Kurš profils saņem atbildi.** Ja pastkasti koplieto vairāki profili, atbilde tiek piesaistīta profilam, kura e-pastam bija citētais `Message-ID` (`In-Reply-To` vai `References`). Atbilde, kas neko necitē, tiek piešķirta profilam, kas šim brokerim rakstīja pēdējais.

**Savienojuma ierobežojumi.** `monitor` katrai iesūtnei dod 30 sekundes savienojuma izveidei, 60 sekundes katrai IMAP komandai un kopā 5 minūtes, tāpēc uzkāries serveris nevar apturēt skenēšanu.

Kad esat rīkojies pēc atbildes, pārvietojiet to ārpus iesūtnes (der Trash: tas ir
atgriezeniski, un šeit nekas neiztukšo miskasti).

## Atbilde → darbība

Klasifikācijas atbilst `ResponseType` failā `internal/inbox/response.go`.

| Atbilde saka | Veids | Darbība |
|---|---|---|
| Dzēšana veikta / apspiesta / “mums vairs nav jūsu datu” | `success` | nekas: arhivējiet e-pastu |
| “Nav ieraksta / nav atbilstības jums” no īsta brokera | `no_data_held` (“Dati netiek glabāti”) | nekas: tas joprojām ir īsts brokeris, nākotnē atkārtota datu vākšana var jūs atkal iekļaut |
| “Mēs neesam datu brokeris” / “tikai B2B, ārpus darbības jomas” | `rejected` | pārbaudiet uzņēmuma privātuma politiku. Ja tam nav datu par cilvēkiem, izņemot pašu klientus: noņemiet ierakstu no `data/brokers.yaml`, pēc tam pārbaudiet skaita slieksni (tālāk). Ja tas glabā cilvēkus tikai viņu darba lomā: iestatiet `b2b: true` un pievienojiet piezīmi ar datumu. Ja B2B uzņēmums lūdz to izņemt no saraksta: noņemiet to un pierakstiet failā [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| “Mēs to neapstrādāsim pa e-pastu - izmantojiet mūsu tīmekļa veidlapu / portālu” | `form_required` | iestatiet `email: ""`, iestatiet/atsvaidziniet `opt_out_url` uz viņu nosaukto veidlapu, pievienojiet datētu `notes:` rindu |
| “Mums ir dati tikai par valsti X; pārtrauciet sūtīt mums pieprasījumus no citurienes” | - | iestatiet `countries: [XX]` (ISO kods) un pievienojiet datētu `notes:` rindu; ja viņi lūdz dzēšanu, tā vietā noņemiet ierakstu |
| Neizpildīs bez valdības izdota personu apliecinoša dokumenta | - | vispirms atsakieties ar `delistd pipeline refuse-id <id> --send` (GDPR un UK GDPR pieprasījumi). Ja viņi uzstāj: iestatiet `category: requires-id`, pievienojiet datētu `notes:` rindu (lietotāji šo kategoriju izslēdz masveidā) |
| Apstiprinājuma / identitātes saite, uz kuras jānoklikšķina | `confirmation_required` | noklikšķiniet uz tās (vai palaidiet `delistd confirm`): datu izmaiņu nav. `confirm` atver tikai `https` saites paša brokera domēnā |
| “Mums ir tikai mobilie reklāmas ID; atsūtiet savu MAID / IDFA / AAID” | jebkurš (atzīme, nevis veids) | Tiek atzīmēta ar “Prasa reklāmas identifikatoru”. Atbildiet ar `delistd pipeline reply-adid <id> [--label phone] --send` vai lodziņā “Atbildēt ar reklāmas identifikatoru” pārskatīšanas lapā. ID tiek ņemts no profila `advertising_ids` un nosūtīts vienu reizi uz paša brokera adresi. Nekad nelieciet to pieprasījuma veidnē vai `notes:`. Agrāk saglabātās atbildes atzīmi iegūst pēc `delistd monitor --reclassify` |
| Atlēkšana / nedarbojoša adrese | `bounced` | `delistd bounces mark <id>` vai ar roku iestatiet `email: ""` + datētu piezīmi. Nekad nedzēsiet īstu brokeri atlēkšanas dēļ: `MarkEmailUnreachable` failā `internal/broker/broker.go` pastāv, lai ieraksts saglabātos vēlākai darbojošai adresei |
| Atsakās, balstoties uz reālu likumisku izņēmumu (FCRA / GLBA / DPPA), īsts strupceļš | `rejected` | iestatiet `email: ""`, pievienojiet datētu `notes:` rindu ar atsauci uz pamatu; saglabājiet rindu (skatiet ierakstu `goodhire`) |

Atbilde `no_data_held` nav jāapstrādā, taču vispirms to pārbaudiet: pieprasījums pāriet uz “Dati netiek glabāti” tikai tad, ja atbilde ir droša (vismaz 0,7) un nav atzīmēta pārskatīšanai. Tēmas rindas, piemēram, “not found” vai “no record”, paši par sevi neskaitās kā noraidījumi; izšķir teksts. Izmantojiet reklasificēšanas darbību (`monitor --reclassify`) vecākai atbildei, kas joprojām rāda `rejected` un nolasās kā “ieraksta nav”. Nosacītas atbildes un identitātes pārbaudes pieprasījumi joprojām jāpārskata.

Reklasificēšana darbojas no saglabātā teksta, neielādējot pastu. Tā atrisina pašreizējo pieprasījumu un aizstātos neizpildītos darbus tikai tad, ja jaunākā atbilde ir droša, un saglabā jaunākus pieprasījumus un uzdevumus, pabeigtu vai izlaistu darbu, manuālo procesa progresu, sākotnējos ziņojumus un uzdevumu piezīmes.

“Noņemt ierakstu” pret “notīrīt e-pastu” ir izvērtējuma jautājums: dzēsiet, kad
uzņēmums patiešām nav brokeris un nav, uz ko atgriezties; notīriet + pievienojiet
piezīmi, kad tas ir brokeris, kuru ar e-pastu vienkārši nevar sasniegt, vai strupceļš, ko vērts atcerēties.

## `data/brokers.yaml` rediģēšana

- **Datētas piezīmes**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Pievienojiet esošai piezīmei, nevis aizstājiet tās vēsturi.
- **Commit**: kur praktiski, viena ieraksta izmaiņas vienā commit, ar apjomu `fix(brokers):` vai `chore(brokers):`. Conventional Commits; release-please tos lasa.
- **Ģenerētie faili**: `site/data/brokers.json` un `site/data/guides.json` tiek izveidoti ar `delistd guides` un ir git-ignored; Hugo no tiem būvē pamācību lapas (`site/content/brokers/_content.gotmpl`). Neģenerējiet tos no jauna datu rediģēšanai.
- **Skaita slieksnis**: pēc jebkādas pievienošanas/noņemšanas palaidiet `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, vietne un tīmekļa iestatīšanas lapa apgalvo “1,400+”: uzturiet patieso skaitu vismaz 1400 vai labojiet tos visus ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI arī neizdodas zem `MinSaneBrokerCount` (200).
