<!-- description: Mit ígér a Delistd szemantikus verziókezelése: a konfigurációs, parancssori, adat- és exportfelület, amely egy főverzión belül nem törik el. -->

# Stabilitás és verziókezelés

A Delistd a [szemantikus verziókezelést](https://semver.org/) követi. Az a változtatás, amely működő beállítást törhet el, új főverziót igényel; az új funkciók kisebb verziókban, a javítások és az adatkereskedői lista frissítései javítóverziókban érkeznek.

Ez az oldal meghatározza, mi számít „működő beállításnak”.

## Stabil: egy főverzión belül nem törik el

- **`config.yaml`**: a [configuration.md](configuration.md#every-key) és a [commands.md](commands.md#konfiguráció) sémájának minden kulcsa, beleértve a `social.*`, az `inbox.account_replies` és az `options.no_local_law` kulcsot. A 4.0-n működő konfiguráció minden 4.x-en ugyanúgy töltődik be és viselkedik. Az új kulcsok nem kötelezők, és a régi viselkedést adják alapértelmezésként; az `inbox.auth_server_id` is ilyen, pusztán kiegészítő kulcs. A régebbi formátumok továbbra is betöltődnek, és a következő mentéskor a jelenlegi alakban íródnak újra:
  - az `email.provider` már nem olvasott; a következő mentéskor kikerül
  - az `smtp.use_tls` kifejezetten beállítható
  - az `options.english_copy` (nem kötelező lista, kiegészítő): ha hiányzik vagy üres, a levelek a korábbi módon, csak a helyi nyelvű szöveggel mennek ki
  - az eltávolított kulcsokat, például a `pipeline.auto_confirm` értéket, figyelmen kívül hagyja
- **Parancssori parancsok és kapcsolók**, amelyeket a `delistd --help` és a `delistd <command> --help` mutat:
  - A nevek, argumentumok és jelentésük változatlan marad.
  - Kilépési kódok: a 0 sikert, a nem nulla hibát jelent. Két kapcsoló szándékosan használja ezeket: az `delistd update --check` 1-gyel lép ki, ha frissítés érhető el, az `audit-brokers --fail-on-dead` pedig nem nullával, ha egy adatkereskedő megszűnt. A `fill` és a `confirm` nem nullával lép ki, ha egy futás minden eleme sikertelen volt, az `delistd update` pedig nem nullával lép ki, ha elutasít egy olyan listát, amelyben a bejegyzések több mint 20%-ának megváltozott az e-mail-címe, az `opt_out_url` értéke, a webhelytartománya vagy az azonosítója (a `--force` alkalmazza).
  - A kivezetett kapcsoló a következő főverzióig, elavulási figyelmeztetéssel tovább működik. (A `monitor --once` az 1.x-ben ki lett vezetve, és a 2.0-ban eltávolították; az `auto --once` egy másik, jelenlegi kapcsoló.)
- **`history.db`**: a frissítések az első futtatáskor automatikusan migrálnak, kézi lépés nélkül. Oszlopok csak hozzáadódnak; ilyen bővítés a `broker_responses.reviewed`, a `broker_responses.unverified` és a `removal_requests.minimal` (a bevezetése előtti soroknál 0). A frissítés utáni visszalépés régebbi verzióra nem támogatott.
- **A `brokers.yaml` formátuma** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` és a nem kötelező `countries`, `language` és `search_url`): az `delistd update` bármely 3.x kiadáson a jelenlegi listát tölti le a `main` ágról, így a formátum csak nem kötelező mezőkkel bővülhet. Az `id` a `[A-Za-z0-9][A-Za-z0-9._-]*` mintának felel meg (a szállított azonosítók kisbetűsek); nagybetűt tartalmazó azonosítónál a piszkozat és a képernyőkép fájlneve a kisbetűsített azonosító és egy rövid hash. Az Ön saját `options.broker_file` listái érvényesek maradnak. A `delistd update` csak a listák aláírt kiadásait telepíti; a `--url` kapcsolóval egy Ön által választott, aláíratlan `brokers.yaml` fájlt is elfogad.
- **A `delistd export --format json`** mezőnevei: mezők hozzáadhatók, de soha nem nevezhetők át vagy távolíthatók el. A bizonyítékjelentést feldolgozó eszközök számíthatnak rájuk. Az 1.3 hozzáadta a `pipeline_set_by` mezőt és a `no_data_held` választ és folyamatértéket; minden kérelem tartalmazza a `minimal` mezőt (a levél `minimal_details` beállítással ment-e ki; régebbi soroknál false); a feldolgozó programoknak figyelmen kívül kell hagyniuk az általuk nem ismert értékeket.
- **`delistd mcp`**: az eszközök neve, argumentumai és eredményei, valamint az `approve`/`pending` alparancsok. Új eszközök, választható argumentumok és eredménymezők hozzáadódhatnak.

## Nem terjed ki rá: bármely kiadásban változhat

- A webes felület: oldalai, útvonalai, HTMX-végpontjai és elrendezése. Ez helyi felület, nem API.
- Az ember által olvasható parancssori kimenet: táblázatok, emojik és megfogalmazás. Bármihez, amit gép olvas, használja az `export --format json` parancsot.
- A törlési kérelem- és panaszlevelek megfogalmazása és fordításaik, valamint a webes felület lefordított szövege. Folyamatosan javul, ahogy az adatkereskedői válaszok megtanítják, mi működik.
- Az adatkereskedői listák, a `data/social.yaml` (a fiók törlési ellenőrzőlistája), a `data/authorities.yaml` és a beállításban szereplő levelezőszolgáltatói előbeállítások tartalma. Az előbeállítások csak kitöltik a mezőket, így egy megváltozott előbeállítás sosem módosít mentett konfigurációt.
- Rejtett parancsok, például a `guides`, a projekt weboldalának oldalgenerátora.
- Az `internal/` alatti Go-csomagok. A Delistd program, nem könyvtár.

## A 4.0-ban megszűnt

Az [upgrading-to-4.0.md](upgrading-to-4.0.md) felsorolja, mit távolított el a 4.0, és mit kell módosítania.

## Az Eraser → Delistd átnevezés

A projektet a 2.3-ban nevezték át Eraserről Delistdre. Minden régi név a 2.x során tovább működött. A 3.0 eltávolította az `eraser` parancsot, az `ERASER_*` környezeti változókat és a `ghcr.io/drumandbytes/eraser` kép-címkét; az [upgrading-to-3.0.md](upgrading-to-3.0.md) felsorolja, mit kell megváltoztatni. Két átirányítás maradt: az `eraser.drumandbytes.dev` a `delistd.dev` címre (az útvonal megőrzésével), valamint az `eraser` Homebrew-cask, amelyet a tap `delistd` névre nevez át.

A régi Go-modulútvonal, a `github.com/drumandbytes/eraser/cmd/eraser@latest` a 2.x-hez sosem működött (a Go `/v2` modulutótag nélkül figyelmen kívül hagyja a v2+ címkéket), és a régi útvonalon csendben a v1.8.0-t telepítette. Használja a `@main` változatot, a Homebrew-t, a Dockert vagy egy kiadás letöltését. A Go-modulútvonalakhoz nincs átirányítás.

Hogy mi kapott új nevet, és hogyan viszik tovább a meglévő beállítások, az [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names) oldalon olvasható.
