<!-- description: Ce promite versionarea semantică a Delistd în cadrul unei versiuni majore: configurația, CLI-ul, datele și formatele care nu se vor strica între versiunile minore. -->

# Stabilitate și versionare

Delistd urmează [versionarea semantică](https://semver.org/). O modificare care ar putea strica o configurație funcțională necesită o versiune majoră nouă; funcționalitățile noi apar în versiuni minore, iar remedierile și actualizările listei de brokeri în versiuni de patch.

Această pagină definește ce înseamnă „o configurație funcțională”.

## Stabil: nu se strică în cadrul unei versiuni majore

- **`config.yaml`**: fiecare cheie din schema din [configuration.md](configuration.md#every-key) și [commands.md](commands.md#configuration), inclusiv `social.*`, `inbox.account_replies` și `options.no_local_law`. O configurație care funcționează pe 3.0 continuă să se încarce și să se comporte la fel pe fiecare 3.x. Cheile noi sunt opționale și au implicit vechiul comportament; `inbox.auth_server_id` este o astfel de cheie aditivă. Formatele mai vechi se încarcă în continuare și sunt rescrise în forma curentă la următoarea salvare:
  - formatele 1.x sunt migrate la prima încărcare (originalul este păstrat ca `config.yaml.1x.bak`): blocul `profile:` de la nivelul superior, dinainte de 0.11, devine `profiles: [{id: default}]`, iar o `country` în text liber devine un cod ISO
  - `email.provider` nu mai este citit; dispare la următoarea salvare
  - `smtp.use_tls` poate fi setat explicit
  - `options.english_copy` (listă opțională, aditivă): absentă sau goală, păstrează scrisorile vechi, doar cu textul în limba locală
  - cheile eliminate, precum `pipeline.auto_confirm`, sunt ignorate
- **Comenzile și opțiunile CLI** afișate de `delistd --help` și `delistd <command> --help`:
  - Numele, argumentele și semnificația rămân aceleași.
  - Coduri de ieșire: 0 înseamnă succes, iar nenul înseamnă eșec. Două opțiuni le folosesc deliberat: `delistd update --check` iese cu 1 când este disponibilă o actualizare, iar `audit-brokers --fail-on-dead` iese cu cod nenul când un broker este inactiv. `fill` și `confirm` ies cu cod diferit de zero când toate elementele unei rulări au eșuat, iar `delistd update` iese cu cod diferit de zero când refuză o listă în care peste 20% dintre intrări și-au schimbat e-mailul, `opt_out_url`, domeniile site-ului sau id-ul (`--force` o aplică).
  - O opțiune retrasă continuă să funcționeze, cu un avertisment de deprecare, până la următoarea versiune majoră. (`monitor --once` a fost retrasă în 1.x și eliminată în 2.0; `auto --once` este o altă opțiune, actuală.)
- **`history.db`**: actualizările migrează automat la prima rulare, fără niciun pas manual. Coloanele sunt doar adăugate; `broker_responses.reviewed`, `broker_responses.unverified` și `removal_requests.minimal` (0 pentru rândurile dinainte de existența ei) sunt astfel de adăugiri. Revenirea la o versiune mai veche după o actualizare nu este acceptată.
- **Formatul `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` și opționalele `countries`, `language` și `search_url`): `delistd update` pe orice versiune 3.x preia lista curentă din `main`, așa că formatul poate primi doar câmpuri opționale. Un `id` corespunde expresiei `[A-Za-z0-9][A-Za-z0-9._-]*` (cele livrate sunt cu litere mici); numele fișierului de ciornă și de captură de ecran pentru un id cu majuscule este id-ul cu litere mici plus un hash scurt. Listele dvs. proprii `options.broker_file` rămân valide.
- **Numele câmpurilor din `delistd export --format json`**: câmpurile pot fi adăugate, niciodată redenumite sau eliminate. Instrumentele care procesează raportul de dovezi se pot baza pe ele. Versiunea 1.3 a adăugat `pipeline_set_by` și răspunsul și valoarea de flux `no_data_held`; fiecare cerere conține `minimal` (dacă scrisoarea a fost trimisă cu `minimal_details`; false pentru rândurile mai vechi); consumatorii ar trebui să ignore valorile pe care nu le cunosc.

## Neacoperit: se poate schimba în orice versiune

- Interfața web: paginile, rutele, endpoint-urile HTMX și aspectul. Este o interfață locală, nu un API.
- Ieșirea CLI destinată oamenilor: tabele, emoji și formulări. Folosiți `export --format json` pentru tot ce este citit de mașini.
- Formularea șabloanelor cererilor de ștergere și a scrisorilor de plângere, a traducerilor lor și a textului tradus al interfeței web. Este îmbunătățită pe măsură ce răspunsurile brokerilor ne învață ce funcționează.
- `delistd mcp` (serverul MCP, numele și argumentele instrumentelor sale și subcomenzile `approve`/`pending`). Este experimental și în afara contractului de stabilitate până când este promovat aici.
- Conținutul listelor de brokeri, al `data/social.yaml` (lista de verificare pentru ștergerea conturilor), al `data/authorities.yaml` și al presetărilor furnizorilor de e-mail din configurare. Presetările doar precompletează câmpuri, deci o presetare modificată nu schimbă niciodată o configurație salvată.
- Comenzile ascunse, precum `guides`, generatorul de pagini al site-ului proiectului.
- Pachetele Go din `internal/`. Delistd este un program, nu o bibliotecă.

## Ce dispare în Delistd 4.0

Acestea încă funcționează în 3.x. Delistd afișează o notă pentru fiecare, și doar când se aplică configurației dvs. (pagina Setări le arată și pe prima și pe a treia). O configurație deja actualizată nu vede nimic.

- **`global` alături de alte regiuni** în `options.regions` sau `--region`, de exemplu `[eu, global]`. Astăzi, `global` face ca lista să corespundă tuturor brokerilor. În 4.0 nu o mai face, deci `[eu, global]` se comportă ca `[eu]`. `[global]` singur selectează doar brokerii globali. Eliminați `global` dacă ați dorit doar UE; brokerii globali sunt deja incluși pentru orice set de regiuni, iar o listă goală înseamnă în continuare toți.
- **Fișierele de configurare 1.x și vechiul nume Eraser.** 4.0 nu mai convertește un `config.yaml` 1.x (orice încărcare 3.x o face deja și păstrează `config.yaml.1x.bak`), nu mai citește o parolă de e-mail sigilată cu vechea cheie `eraser/config-secret/v1` și nu mai detectează o programare a sistemului instalată sub numele Eraser. O încărcare 3.x salvează din nou o astfel de parolă cu cheia curentă, de la sine; dacă nu poate (configurație doar în citire sau protejată cu frază de acces), introduceți din nou parola în Setări sau cu `delistd init`. Înlocuiți o programare veche cu `delistd schedule install`.
- **Directorul de date `~/.eraser`.** 4.0 caută doar în `~/.delistd`. Dacă nota spune că datele dvs. sunt în `~/.eraser`, rulați `mv ~/.eraser ~/.delistd`.
- **Vechile nume ale comenzilor.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. Vechile nume fac același lucru până când 4.0 le elimină; schimbați-le în scripturile dumneavoastră. `audit-brokers` și `validate-brokers` nu dispar: doar nu mai apar în `--help`.

## Redenumirea Eraser → Delistd

Proiectul a fost redenumit din Eraser în Delistd în 2.3. Fiecare nume vechi a continuat să funcționeze pe parcursul 2.x. Versiunea 3.0 a eliminat comanda `eraser`, variabilele de mediu `ERASER_*` și eticheta de imagine `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) listează ce trebuie schimbat. Rămân două redirecționări: `eraser.drumandbytes.dev` către `delistd.dev` (calea păstrată) și cask-ul Homebrew `eraser`, pe care tap-ul îl redenumește în `delistd`.

Vechea cale de modul Go `github.com/drumandbytes/eraser/cmd/eraser@latest` nu a funcționat niciodată pentru 2.x (Go ignoră etichetele v2+ fără un sufix de modul `/v2`), iar sub vechea cale instala în tăcere versiunea v1.8.0. Folosiți `@main`, Homebrew, Docker sau o descărcare a unei versiuni. Nu există nicio redirecționare pentru căile de module Go.

Ce nume s-au schimbat și cum se transpun configurațiile existente se află în [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
