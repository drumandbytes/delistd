<!-- description: Mit ígér a Delistd szemantikus verziókezelése az 1.x-ben: a konfigurációs, parancssori, adat- és API-felület, amely kisebb kiadások között nem fog elromlani. -->

# Stabilitás és verziókezelés

A Delistd a [szemantikus verziókezelést](https://semver.org/) követi. Az a változtatás, amely működő beállítást törhet el, új főverziót igényel; az új funkciók kisebb verziókban, a javítások és az adatkereskedői lista frissítései javítóverziókban érkeznek.

Ez az oldal meghatározza, mi számít „működő beállításnak”.

## Stabil: egy főverzión belül nem törik el

- **`config.yaml`**: a [configuration.md](configuration.md#every-key) és a [commands.md](commands.md#konfiguráció) sémájának minden kulcsa, beleértve a `social.*`, az `inbox.account_replies` és az `options.no_local_law` kulcsot. A 3.0-n működő konfiguráció minden 3.x-en ugyanúgy töltődik be és viselkedik. Az új kulcsok nem kötelezők, és a régi viselkedést adják alapértelmezésként. A régebbi formátumok továbbra is betöltődnek, és a következő mentéskor a jelenlegi alakban íródnak újra:
  - Az 1.x formátumok az első betöltéskor átalakulnak (az eredeti `config.yaml.1x.bak` néven megmarad): a 0.11 előtti legfelső szintű `profile:` blokkból `profiles: [{id: default}]` lesz, a szabad szöveges `country` pedig ISO-kóddá válik
  - az `email.provider` már nem olvasott; a következő mentéskor kikerül
  - az `smtp.use_tls` kifejezetten beállítható
  - az eltávolított kulcsokat, például a `pipeline.auto_confirm` értéket, figyelmen kívül hagyja
- **Parancssori parancsok és kapcsolók**, amelyeket a `delistd --help` és a `delistd <command> --help` mutat:
  - A nevek, argumentumok és jelentésük változatlan marad.
  - Kilépési kódok: a 0 sikert, a nem nulla hibát jelent. Két kapcsoló szándékosan használja ezeket: az `update-brokers --check` 1-gyel lép ki, ha frissítés érhető el, az `audit-brokers --fail-on-dead` pedig nem nullával, ha egy adatkereskedő megszűnt. A `fill` és a `confirm` nem nullával lép ki, ha egy futás minden eleme sikertelen volt, az `update-brokers` pedig nem nullával lép ki, ha elutasít egy olyan listát, amely az e-mail-címek több mint 20%-át megváltoztatja (a `--force` alkalmazza).
  - A kivezetett kapcsoló a következő főverzióig, elavulási figyelmeztetéssel tovább működik. (A `monitor --once` az 1.x-ben ki lett vezetve, és a 2.0-ban eltávolították; az `auto --once` egy másik, jelenlegi kapcsoló.)
- **`history.db`**: a frissítések az első futtatáskor automatikusan migrálnak, kézi lépés nélkül. A frissítés utáni visszalépés régebbi verzióra nem támogatott.
- **A `brokers.yaml` formátuma** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes` és a nem kötelező `countries` és `language`): az `update-brokers` bármely 3.x kiadáson a jelenlegi listát tölti le a `main` ágról, így a formátum csak nem kötelező mezőkkel bővülhet. Az Ön saját `options.broker_file` listái érvényesek maradnak.
- **A `delistd export --format json`** mezőnevei: mezők hozzáadhatók, de soha nem nevezhetők át vagy távolíthatók el. A bizonyítékjelentést feldolgozó eszközök számíthatnak rájuk. Az 1.3 hozzáadta a `pipeline_set_by` mezőt és a `no_data_held` választ és folyamatértéket; a felhasználóknak figyelmen kívül kell hagyniuk az általuk nem ismert értékeket.

## Nem terjed ki rá: bármely kiadásban változhat

- A webes felület: oldalai, útvonalai, HTMX-végpontjai és elrendezése. Ez helyi felület, nem API.
- Az ember által olvasható parancssori kimenet: táblázatok, emojik és megfogalmazás. Bármihez, amit gép olvas, használja az `export --format json` parancsot.
- A törlési kérelem- és panaszlevelek megfogalmazása és fordításaik, valamint a webes felület lefordított szövege. Folyamatosan javul, ahogy az adatkereskedői válaszok megtanítják, mi működik.
- A `delistd mcp` (az MCP-szerver, eszköznevei és argumentumai, valamint az `approve`/`pending` alparancsai). Kísérleti, és addig kívül esik a stabilitási szerződésen, amíg ide elő nem léptetik.
- Az adatkereskedői listák, a `data/social.yaml` (a fiók törlési ellenőrzőlistája), a `data/authorities.yaml` és a beállításban szereplő levelezőszolgáltatói előbeállítások tartalma. Az előbeállítások csak kitöltik a mezőket, így egy megváltozott előbeállítás sosem módosít mentett konfigurációt.
- Rejtett parancsok, például a `guides`, a projekt weboldalának oldalgenerátora.
- Az `internal/` alatti Go-csomagok. A Delistd program, nem könyvtár.

## Az Eraser → Delistd átnevezés

A projektet a 2.3-ban nevezték át Eraserről Delistdre. Minden régi név a 2.x során tovább működött. A 3.0 eltávolította az `eraser` parancsot, az `ERASER_*` környezeti változókat és a `ghcr.io/drumandbytes/eraser` kép-címkét; az [upgrading-to-3.0.md](upgrading-to-3.0.md) felsorolja, mit kell megváltoztatni. Két átirányítás maradt: az `eraser.drumandbytes.dev` a `delistd.dev` címre (az útvonal megőrzésével), valamint az `eraser` Homebrew-cask, amelyet a tap `delistd` névre nevez át.

A régi Go-modulútvonal, a `github.com/drumandbytes/eraser/cmd/eraser@latest` a 2.x-hez sosem működött (a Go `/v2` modulutótag nélkül figyelmen kívül hagyja a v2+ címkéket), és a régi útvonalon csendben a v1.8.0-t telepítette. Használja a `@main` változatot, a Homebrew-t, a Dockert vagy egy kiadás letöltését. A Go-modulútvonalakhoz nincs átirányítás.

Hogy mi kapott új nevet, és hogyan viszik tovább a meglévő beállítások, az [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names) oldalon olvasható.
