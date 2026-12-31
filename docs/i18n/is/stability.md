<!-- description: Hvað útgáfustýring Delistd (semantic versioning) lofar innan höfuðútgáfu: stillingar, skipanalína, gögn og JSON-útflutningur sem brotna ekki, og hvað fellur utan loforðsins. -->

# Stöðugleiki og útgáfustýring

Delistd fylgir [semantic versioning](https://semver.org/). Breyting sem gæti brotið virka uppsetningu krefst nýrrar höfuðútgáfu; nýir eiginleikar koma í minniháttar útgáfum, og lagfæringar og uppfærslur á lista gagnamiðlara í plástraútgáfum.

Þessi síða skilgreinir hvað telst „virk uppsetning“.

## Stöðugt: brotnar ekki innan höfuðútgáfu

- **`config.yaml`**: sérhver lykill í skemanu í [configuration.md](configuration.md#every-key) og [commands.md](commands.md#stillingar), þar á meðal `social.*`, `inbox.account_replies` og `options.no_local_law`. Stillingar sem virka á 4.0 halda áfram að hlaðast og hegða sér eins á hverri 4.x. Nýir lyklar eru valfrjálsir og sjálfgefin hegðun er sú gamla; `inbox.auth_server_id` er einn slíkur viðbótarlykill. Eldri skráarsnið hlaðast enn og eru endurskrifuð á núverandi formi við næstu vistun:
  - `email.provider` er ekki lengur lesið; það dettur út við næstu vistun
  - `smtp.use_tls` má stilla beint
  - `options.english_copy` (valfrjáls listi, viðbót): ef hann vantar eða er tómur haldast bréfin eins og áður, aðeins með staðfærða textanum
  - fjarlægðir lyklar eins og `pipeline.auto_confirm` eru hunsaðir
- **Skipanir og fánar í skipanalínu** sem `delistd --help` og `delistd <command> --help` sýna:
  - Nöfn, færibreytur og merking haldast óbreytt.
  - Skilakóðar: 0 þýðir að tókst og ekki-núll þýðir mistök. Tveir fánar nota þá vísvitandi: `delistd update --check` skilar 1 þegar uppfærsla er í boði, og `audit-brokers --fail-on-dead` skilar ekki-núlli þegar gagnamiðlari er dauður. `fill` og `confirm` skila ekki-núlli þegar öll atriði keyrslu mistókust, og `delistd update` skilar ekki-núlli þegar það hafnar lista þar sem meira en 20% færslna breyttu netfangi, `opt_out_url`, vefléni eða auðkenni (`--force` beitir honum).
  - Fáni sem er lagður niður heldur áfram að virka, með viðvörun um úreldingu, fram að næstu höfuðútgáfu. (`monitor --once` var lagður niður í 1.x og fjarlægður í 2.0; `auto --once` er annar, núverandi fáni.)
- **`history.db`**: uppfærslur flytja gögnin sjálfkrafa við fyrstu keyrslu án handvirks skrefs. Dálkum er aðeins bætt við; `broker_responses.reviewed`, `broker_responses.unverified` og `removal_requests.minimal` (0 fyrir raðir frá því áður en hann varð til) eru slíkar viðbætur. Að fara aftur í eldri útgáfu eftir uppfærslu er ekki stutt.
- **Snið `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes`, og valfrjálsu `countries`, `language` og `search_url`): `delistd update` á hvaða 3.x-útgáfu sem er sækir núverandi lista úr `main`, svo sniðið má aðeins fá valfrjálsa reiti. `id` samsvarar `[A-Za-z0-9][A-Za-z0-9._-]*` (þau sem fylgja með eru með lágstöfum); skráarheiti draga og skjámynda fyrir auðkenni með hástöfum er auðkennið með lágstöfum að viðbættu stuttu tætigildi. Þínir eigin `options.broker_file`-listar haldast gildir. `delistd update` setur aðeins upp undirritaðar útgáfur listanna; með `--url` tekur skipunin einnig við óundirritaðri `brokers.yaml` að þínu vali.
- **Reitaheiti `delistd export --format json`**: reiti má bæta við, aldrei endurnefna eða fjarlægja. Verkfæri sem vinna úr sönnunarskýrslunni geta treyst á þau. 1.3 bætti við `pipeline_set_by` og `no_data_held`-svarinu og pipeline-gildinu; hver beiðni ber `minimal` (hvort bréfið var sent með `minimal_details`; false fyrir eldri raðir); notendur gagnanna ættu að hunsa gildi sem þeir þekkja ekki.
- **`delistd mcp`**: heiti, færibreytur og niðurstöður verkfæra og undirskipanirnar `approve`/`pending`. Ný verkfæri, valfrjálsar færibreytur og niðurstöðureitir geta bæst við.

## Ekki tryggt: getur breyst í hvaða útgáfu sem er

- Vefviðmótið: síður þess, slóðir, HTMX-endapunktar og útlit. Það er staðbundið viðmót, ekki API.
- Læsilegt úttak skipanalínu: töflur, emoji og orðalag. Notaðu `export --format json` fyrir allt sem vélar lesa.
- Orðalag bréfa um eyðingarbeiðnir og kvartanir og þýðingar þeirra, og þýddur texti vefviðmótsins. Það er bætt eftir því sem svör gagnamiðlara kenna okkur hvað virkar.
- Efni lista gagnamiðlara, `data/social.yaml` (gátlisti um eyðingu reikninga), `data/authorities.yaml` og forstillinga póstþjónustuaðila í uppsetningunni. Forstillingar fylla aðeins út reiti fyrirfram, svo breytt forstilling breytir aldrei vistuðum stillingum.
- Faldar skipanir, svo sem `guides`, síðugerðarforrit vefs verkefnisins.
- Go-pakkar undir `internal/`. Delistd er forrit, ekki forritasafn.

## Fjarlægt í 4.0

[upgrading-to-4.0.md](upgrading-to-4.0.md) telur upp hvað 4.0 fjarlægði og hverju þarf að breyta.

## Endurnefningin Eraser → Delistd

Verkefnið var endurnefnt úr Eraser í Delistd í 2.3. Öll gömlu nöfnin héldu áfram að virka út 2.x. 3.0 fjarlægði `eraser`-skipunina, `ERASER_*`-umhverfisbreyturnar og `ghcr.io/drumandbytes/eraser`-myndmerkið; [upgrading-to-3.0.md](upgrading-to-3.0.md) telur upp hvað þarf að breyta. Tvær tilvísanir eru eftir: `eraser.drumandbytes.dev` á `delistd.dev` (slóð varðveitt) og `eraser` Homebrew-cask, sem tap-ið endurnefnir í `delistd`.

Gamla Go-einingaslóðin `github.com/drumandbytes/eraser/cmd/eraser@latest` virkaði aldrei fyrir 2.x (Go hunsar v2+ merki án `/v2` viðskeytis á einingunni) og undir gömlu slóðinni setti hún hljóðlega upp v1.8.0. Notaðu `@main`, Homebrew, Docker eða niðurhal á útgáfu. Engin tilvísun er til fyrir Go-einingaslóðir.

Hvað breytti um nafn og hvernig núverandi uppsetningar flytjast yfir er í [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
