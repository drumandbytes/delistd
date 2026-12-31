<!-- description: Ką žada Delistd semantinis versijavimas: konfigūracijos, CLI, duomenų ir eksporto formatai, kurie nesuges tos pačios major versijos ribose. -->

# Stabilumas ir versijavimas

Delistd laikosi [semantinio versijavimo](https://semver.org/). Pakeitimui, galinčiam sugadinti veikiančią sąranką, reikia naujos major versijos; naujos funkcijos ateina minor versijose, o pataisymai ir tarpininkų sąrašo atnaujinimai – patch versijose.

Šis puslapis apibrėžia, kas laikoma „veikiančia sąranka“.

## Stabilu: nesuges major versijos ribose

- **`config.yaml`**: kiekvienas schemos raktas [configuration.md](configuration.md#every-key) ir [commands.md](commands.md#konfigūracija), įskaitant `social.*`, `inbox.account_replies` ir `options.no_local_law`. Konfigūracija, veikianti 4.0, toliau įsikelia ir elgiasi taip pat kiekvienoje 4.x. Nauji raktai neprivalomi ir pagal numatytuosius nustatymus išlaiko seną elgseną; `inbox.auth_server_id` yra vienas tokių papildomų raktų. Senesni formatai vis dar įkeliami ir kitą kartą išsaugant perrašomi dabartine forma:
  - `email.provider` nebeskaitomas; kitą kartą išsaugant jis iškrenta
  - `smtp.use_tls` galima nustatyti aiškiai
  - `options.english_copy` (neprivalomas sąrašas, papildomas): jei jo nėra arba jis tuščias, laiškai lieka tokie kaip anksčiau, tik vietos kalba
  - pašalinti raktai, pvz., `pipeline.auto_confirm`, ignoruojami
- **CLI komandos ir vėliavėlės**, rodomos per `delistd --help` ir `delistd <command> --help`:
  - Pavadinimai, argumentai ir prasmė išlieka tokie patys.
  - Išėjimo kodai: 0 reiškia sėkmę, o nenulinis – nesėkmę. Dvi vėliavėlės juos naudoja sąmoningai: `delistd update --check` išeina su 1, kai yra atnaujinimas, o `audit-brokers --fail-on-dead` išeina su nenuliniu kodu, kai tarpininkas negyvas. `fill` ir `confirm` išeina su nenuliniu kodu, kai nepavyko kiekvienas paleidimo elementas, o `delistd update` išeina su nenuliniu kodu, kai atmeta sąrašą, kuriame daugiau nei 20 % įrašų pakeitė el. pašto adresą, `opt_out_url`, svetainės domenus ar id (`--force` jį pritaiko).
  - Atšaukta vėliavėlė toliau veikia su įspėjimu apie nebenaudojimą iki kitos major versijos. (`monitor --once` buvo atšaukta 1.x ir pašalinta 2.0; `auto --once` yra kita, dabartinė vėliavėlė.)
- **`history.db`**: atnaujinimai perkeliami automatiškai pirmą kartą paleidus, be rankinio žingsnio. Stulpeliai tik pridedami; `broker_responses.reviewed`, `broker_responses.unverified` ir `removal_requests.minimal` (0 eilutėms, sukurtoms iki jo atsiradimo) yra tokie papildymai. Grįžti prie senesnės versijos po atnaujinimo nepalaikoma.
- **`brokers.yaml` formatas** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` ir neprivalomi `countries`, `language` ir `search_url`): bet kurio 3.x leidimo `delistd update` gauna dabartinį sąrašą iš `main`, todėl formatas gali tik įgyti neprivalomų laukų. Reikšmė `id` atitinka `[A-Za-z0-9][A-Za-z0-9._-]*` (pateikiamame sąraše jie rašomi mažosiomis raidėmis); juodraščio ir ekrano nuotraukos failo pavadinimas, kai id turi didžiųjų raidžių, yra id mažosiomis raidėmis ir trumpa maišos reikšmė. Jūsų pačių `options.broker_file` sąrašai lieka galioti. `delistd update` įdiegia tik pasirašytus sąrašų leidimus; su `--url` priima ir Jūsų pasirinktą nepasirašytą `brokers.yaml`.
- **`delistd export --format json`** laukų pavadinimai: laukai gali būti pridedami, bet niekada pervadinami ar pašalinami. Įrankiai, apdorojantys įrodymų ataskaitą, gali pasikliauti jais. 1.3 pridėjo `pipeline_set_by` ir atsakymo bei proceso reikšmę `no_data_held`; kiekvienas prašymas turi `minimal` (ar laiškas išsiųstas su `minimal_details`; senesnėms eilutėms false); ataskaitą skaitančios programos turėtų ignoruoti joms nežinomas reikšmes.
- **`delistd mcp`**: įrankių pavadinimai, argumentai ir rezultatai bei subkomandos `approve`/`pending`. Gali atsirasti naujų įrankių, neprivalomų argumentų ir rezultatų laukų.

## Neapima: gali keistis bet kuriame leidime

- Žiniatinklio sąsaja: jos puslapiai, maršrutai, HTMX galiniai taškai ir išdėstymas. Tai vietinė sąsaja, o ne API.
- Žmogui skirta CLI išvestis: lentelės, emoji ir formuluotės. Viskam, ką skaito mašinos, naudokite `export --format json`.
- Pašalinimo prašymų ir skundų laiškų formuluotė bei jų vertimai, taip pat žiniatinklio sąsajos išversti tekstai. Ji tobulinama, kai tarpininkų atsakymai parodo, kas veikia.
- Tarpininkų sąrašų, `data/social.yaml` (paskyrų ištrynimo kontrolinis sąrašas), `data/authorities.yaml` ir sąrankoje esančių pašto paslaugų teikėjų šablonų turinys. Šablonai tik iš anksto užpildo laukus, todėl pasikeitęs šablonas niekada nekeičia išsaugotos konfigūracijos.
- Paslėptos komandos, pvz., `guides`, projekto svetainės puslapių generatorius.
- Go paketai po `internal/`. Delistd yra programa, o ne biblioteka.

## Pašalinta 4.0 versijoje

[upgrading-to-4.0.md](upgrading-to-4.0.md) nurodo, ką 4.0 pašalino ir ką reikia pakeisti.

## Pervadinimas Eraser → Delistd

Projektas pervadintas iš Eraser į Delistd versijoje 2.3. Visi seni pavadinimai veikė per visą 2.x. 3.0 pašalino komandą `eraser`, aplinkos kintamuosius `ERASER_*` ir vaizdo žymą `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) išvardija, ką pakeisti. Liko du nukreipimai: `eraser.drumandbytes.dev` į `delistd.dev` (kelias išsaugomas) ir Homebrew cask `eraser`, kurį tap pervadina į `delistd`.

Senasis Go modulio kelias `github.com/drumandbytes/eraser/cmd/eraser@latest` niekada neveikė 2.x (Go ignoruoja v2+ žymas be modulio priesagos `/v2`), o pagal senąjį kelią tyliai įdiegdavo v1.8.0. Naudokite `@main`, Homebrew, Docker ar atsisiuntimą iš leidimų. Go modulių keliams nukreipimo nėra.

Kas pasikeitė pavadinimuose ir kaip esamos sąrankos perkeliamos, aprašyta [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
