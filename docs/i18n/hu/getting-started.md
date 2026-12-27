<!-- description: Lépésenkénti beállítás első használóknak: a Delistd letöltése, Gmail-alkalmazásjelszó létrehozása, a beállítási varázsló futtatása és az első törlési kérelmek elküldése. -->

# Első lépések, lépésről lépésre

Ez az útmutató azoknak szól, akik még soha nem használtak parancssort vagy saját üzemeltetésű eszközt. Körülbelül 15 percet vesz igénybe. Ha elakad, ugorjon a [Hibaelhárításhoz](#hibaelhárítás).

A Delistd az Ön saját számítógépén fut, és nincs hozzá saját szerverünk. Ide kerülnek az adatai:

- **Az e-mail-szolgáltatója** (Gmail stb.): megkapja a Delistd által küldött e-maileket, és az alkalmazásjelszó segítségével engedi a válaszok olvasását.
- **Az adatkereskedők**: megkapják az Ön törlési kérelmeit, amelyek tartalmazzák a nevét és az Ön által megadott adatokat. A leiratkozási űrlapok és megerősítő hivatkozások is adatkereskedői weboldalakat nyitnak meg. Minden megkeresett adatkereskedő megkapja őket, azok is, amelyekről kiderül, hogy semmit sem tárolnak Önről.
- **GitHub**: csak ha rákattint az „update broker list” gombra (vagy futtatja a `delistd update-brokers` parancsot), és ilyenkor a Delistd egy nyilvános fájlt tölt le. Az Ön adataiból semmi nem megy el.
- **Az MI-ügynöke**: csak ha bekapcsolja a kísérleti [MCP funkciót](mcp.md).

A Delistd projekthez semmi nem jut el, és nincs követés vagy telemetria.

## Mielőtt elkezdi

Szüksége lesz a következőkre:

- Egy macOS-t, Windowst vagy Linuxot futtató számítógép. A Delistd nem telefonos alkalmazás.
- Egy e-mail-cím, amelyről szívesen küld (a Gmail, az iCloud, a Fastmail és mások is működnek). A Delistd ebből küldi az egyes törlési kérelmeket, így az adatkereskedők válaszai az Ön postaládájába érkeznek.
- A neve és, ha azt szeretné, hogy az adatkereskedők megbízhatóan megtalálják, a postai címe.

Programozni **nem** kell tudnia.

## 1. lépés: Döntse el, hogyan menjenek ki az e-mailek

A Delistd elküldheti Ön helyett az e-maileket, vagy átadhatja Önnek, hogy maga küldje el. Válasszon most, mert ez határozza meg, mit ad meg később.

| | A Delistd küldi | Ön küldi el maga |
|---|---|---|
| Beállítás | Egy extra lépés: alkalmazásjelszó létrehozása (lent) | Semmit nem kell beállítani |
| A Delistdnek átadott jelszó | Egy alkalmazásjelszó, nem a valódi | Nincs |
| Fáradság adatkereskedőnként | A küldéshez semmi; egyes válaszok az Ön közreműködését igénylik | Mindegyik e-mailt kézzel nyitja meg, nézi át és küldi el |
| Kinek jó | A legtöbb embernek | Azoknak, akik semmilyen eszköznek nem adnak e-mail-hozzáférést |

Ha az „Ön küldi el maga” lehetőséget választja, ugorjon az [5. lépésre](#5-lépés-futtassa-a-beállítási-varázslót), és az e-mail oldalon válassza a **Kihagyás** lehetőséget. A működését a [Kézi küldés](#kézi-küldés) szakasz írja le.

## 2. lépés: Alkalmazásjelszó beszerzése (Gmail)

A Delistd nem kéri a Google-jelszavát. **Alkalmazásjelszót** kér: ez egy különálló, 16 karakteres jelszó, amelyet a Google egyetlen alkalmazás számára állít elő. Csak levelek küldésére és olvasására jó, bármikor törölheti, és a valódi Google-jelszava titokban marad.

A Delistd nem használja a „Bejelentkezés Google-fiókkal” (OAuth) megoldást. A Google ehhez alkalmazás-felülvizsgálatot követel, amelyet egy saját üzemeltetésű, nyílt forráskódú eszköz észszerűen nem tud teljesíteni. Az alkalmazásjelszó a támogatott alternatíva.

1. Nyissa meg a [myaccount.google.com/security](https://myaccount.google.com/security) oldalt, és jelentkezzen be.
2. Keresse meg a **2-Step Verification** (kétlépcsős azonosítás) beállítást. Ha **Off** (kikapcsolva) áll mellette, kapcsolja be, és kövesse az utasításokat (egy telefonszám vagy hitelesítő alkalmazás megfelel). Nélküle nem érhetők el az alkalmazásjelszavak.
3. Nyissa meg a [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords) oldalt. Ha az oldal azt írja, hogy a beállítás „isn't available for your account” (nem érhető el az Ön fiókjához), lásd a [Hibaelhárítást](#hibaelhárítás).
4. Írjon be egy nevet, például `Delistd`, és kattintson a **Create** gombra.
5. A Google egy sárga dobozban megjelenít egy 16 karakteres jelszót, például `abcd efgh ijkl mnop`. Másolja ki most. A Google nem fogja újra megmutatni. A szóközök nem számítanak, amikor beilleszti a Delistdbe.

Tartsa nyitva az ablakot, vagy illessze be a jelszót ideiglenesen valahová az 5. lépésig.

Másik szolgáltatót használ? A [szolgáltatói táblázat](email-providers.md) felsorolja, mire van szüksége az egyes szolgáltatóknak (az iCloud és a Fastmail is alkalmazásjelszót használ; a Proton Mailhez a Bridge alkalmazás kell).

## 3. lépés: A Delistd letöltése

Válassza ki a számítógépének megfelelő sort.

**macOS vagy Linux Homebrew-val** (nyissa meg a Terminal alkalmazást, és illessze be ezt a két sort):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, vagy macOS/Linux Homebrew nélkül:**

1. Nyissa meg a [Releases oldalt](https://github.com/drumandbytes/delistd/releases/latest).
2. Az **Assets** alatt töltse le a rendszerének megfelelő fájlt:
   - Windows: a `_windows_amd64.exe` végű fájl (például `delistd_<version>_windows_amd64.exe`)
   - Apple-chipes Mac (M1 vagy újabb): `_darwin_arm64.tar.gz`
   - Intel-chipes Mac: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (ARM-en `_arm64`)
3. Tegye egy könnyen megtalálható helyre, például a Letöltések mappába. Macen vagy Linuxon kattintson duplán a `.tar.gz` fájlra a kicsomagoláshoz.

Nem biztos benne, melyik Macje van? Apple menü > **About This Mac**: a „Chip: Apple M…” Apple-chipet, a „Processor: Intel” Intelt jelent.

A Windows az első alkalommal kék „Windows protected your PC” képernyőt jeleníthet meg, mert a fájl nincs kódaláírással ellátva. Kattintson a **More info**, majd a **Run anyway** gombra. Macen, ha azt írja, hogy az alkalmazás nem nyitható meg, lásd a [Hibaelhárítást](#hibaelhárítás).

## 4. lépés: A Delistd indítása

**Windows:** kattintson duplán a letöltött `.exe` fájlra. Megnyílik egy fekete ablak, és a böngészője megnyitja a Delistdet. Hagyja nyitva a fekete ablakot: a bezárásával leáll a Delistd.

**macOS (letöltött fájl):** kattintson duplán a kicsomagolt `delistd` fájlra. Megnyílik a Terminal, és a böngészője megnyitja a Delistdet. Ha a macOS elutasítja, lásd a [Hibaelhárítást](#hibaelhárítás).

**macOS vagy Linux Homebrew-val:** nyissa meg a **Terminal** alkalmazást (nyomja meg a Cmd+Szóköz billentyűt, írja be: `Terminal`, nyomjon Entert), írja be: `delistd`, és nyomjon Entert.

**Linux (letöltött fájl):** nyisson egy terminált a fájlt tartalmazó mappában, és futtassa: `./delistd`.

Ha a böngésző nem nyílik meg magától, nyissa meg a **<http://localhost:8080>** címet. Ez a cím csak az Ön saját számítógépén működik. Más port használatához futtassa helyette: `delistd serve -p 3000`.

## 5. lépés: Futtassa a beállítási varázslót

Az oldal három képernyőn vezeti végig.

**1. Üdvözöljük.** Kattintson a **Kezdés** gombra. Ha inkább másik nyelvet használna, az oldal láblécében lévő választó az egész felületet átkapcsolja (35 nyelv, lásd [languages.md](languages.md)); a választást a böngészője megjegyzi.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-hu-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-hu-light.webp" alt="Az „Az Ön adatai” képernyő" width="420">
</picture>

**2. Az Ön adatai.** Adja meg a nevét, az e-mail-címét és lehetőleg a lakcímét és az országát. Az adatkereskedők ezek alapján párosítják a kérelmeket a rekordokhoz, így minél pontosabbak, annál több rekordot találnak meg. Ez az Ön számítógépén marad. A nem kötelező mezők (telefonszám, születési dátum, korábbi nevek) segítenek, de nem szükségesek. Minden megkeresett cég megkapja a kitöltött mezőket, ezért a nem kötelező mezők mérlegelést igényelnek.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-hu-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-hu-light.webp" alt="Az „E-mail-fiók összekapcsolása” képernyő kiválasztott Gmaillel" width="420">
</picture>

**3. E-mail-fiók összekapcsolása.**

- **E-mail-szolgáltató:** válassza a **Gmail** lehetőséget (vagy a sajátját). A szerverbeállítások automatikusan kitöltődnek. Hagyja figyelmen kívül a **Szerverbeállítások** legördülő menüt.
- **E-mail-cím:** a Gmail-címe.
- **Alkalmazásjelszó:** illessze be a 2. lépésben kapott 16 karakteres kódot.
- Kattintson a **Tovább** gombra.

Ha helyette kézzel küldene, kattintson a „Tovább” gomb alatti **Kihagyás - majd én küldöm el az e-maileket** lehetőségre, és hagyja üresen a mezőket.

A Delistd ezután felajánlja, hogy **tesztlevelet** küld Önnek. Kattintson rá, nézze meg a postaládáját (és a spam mappát), majd folytassa. Ha a teszt sikertelen, lásd a [Hibaelhárítást](#hibaelhárítás).

## 6. lépés: Küldje el az első kérelmeket

1. Nyissa meg a felső menüben az **Adatkereskedők** oldalt. Olvassa el **Az első küldés előtt** részt: ott látja, hány cég kapna e-mailt, és mely adatai szerepelnek az egyes levelekben. A Delistd nem tudja, melyikük tárolja az adatait: sokan azt válaszolják majd, hogy semmit, az elküldött e-mailt pedig nem lehet visszavonni.
2. Válassza ki, ki kapja meg a kérelmeit, ha szeretné, jelölje be a „Csak a nyilvántartásaim megtalálásához szükséges adatokat küldje el” lehetőséget, majd nyomja meg a **Mentés és a küldés engedélyezése** gombot. Ha előbb meg szeretné nézni, nyissa meg a **Speciális küldési szűrők** részt, és nyomja meg a **Küldés mindenkinek előnézete** gombot.
3. Kattintson a **Küldés mindenkinek** gombra. Először meg kell erősítenie, hány cég kap most e-mailt. A Delistd naponta legfeljebb 450 e-mailt küld (valamivel a Gmail korlátja alatt), és a következő futtatáskor folytatja, amíg minden adatkereskedőt meg nem keresett.
4. Hagyja békén néhány napig. Az **Irányítópult** megmutatja, ki válaszolt, és mi igényel Öntől valamit.

A „Küldés mindenkinek” azokat az adatkereskedőket keresi meg e-mailben, amelyek e-mailben fogadnak kérelmet (az 1400+ listabeli közül több mint 1000). A többi csak a saját oldalán lévő leiratkozási űrlapot fogadja el; az **Adatkereskedők** oldal megjelöli ezeket, és megadja az űrlap hivatkozását, a kitöltést Ön végzi el.

Egyes adatkereskedők egy kattintandó hivatkozással vagy kitöltendő űrlappal válaszolnak. A Delistd ezeket a **Folyamat** oldalon listázza, így látja, mi vár Önre. Az [Adatkereskedői válaszok](broker-replies.md) elmagyarázza az egyes választípusok jelentését.

Az Ön országa dönti el a levelet. Az EU-s és EGT-s profilok a GDPR-levelet küldik, az adatkereskedő nyelvén, ahol van fordítás. A helyi jog szerinti levéllel rendelkező mind a 20 ország, az Egyesült Királyságtól, Brazíliától és Mexikótól Törökországig, Szaúd-Arábiáig és Szingapúrig, a saját jogszabályára írt levelet kapja (a UK GDPR-levél angol nyelvű), a coloradói lakosok pedig a **Beállítások** alatt választhatják a Colorado Privacy Act levelet. A listát a [templates.md](templates.md) tartalmazza.

Az adatkereskedők idővel újra felveszik az embereket, ezért néhány hetente ismételje meg. Ha azt szeretné, hogy a Delistd ezt automatikusan elvégezze, nyissa meg a **Beállítások > Automatizálás** oldalt, és telepítse az ütemezést.

## Kézi küldés

A „Kihagyás” lehetőség kiválasztásakor a Delistd sosem küld semmit. Az **Adatkereskedők** oldalon minden adatkereskedőnél van egy **E-mail** hivatkozás, amely a küldésre kész üzenetet mutatja egy **Megnyitás levelezőprogramban** gombbal. Küldje el a megszokott levelezőprogramjából, majd nyomja meg a **Elküldöttnek jelölés** gombot, hogy a Delistd nyomon kövesse. 1400+ adatkereskedőnél ez lassabb, ezért sokan néhány fontosnál használják, a többit pedig a Delistdre bízzák.

## Hibaelhárítás

**Az „App passwords” oldal azt írja, hogy nem érhető el.** A Google elrejti, ha a kétlépcsős azonosítás ki van kapcsolva, az Advanced Protection fiókoknál, és sok munkahelyi vagy iskolai (Google Workspace) fióknál, ahol a rendszergazda kikapcsolta. Megoldás: kapcsolja be a kétlépcsős azonosítást, vagy használjon személyes Gmail-címet, vagy válassza a „Kihagyás” lehetőséget, és küldje kézzel.

**A tesztlevél „authentication failed” vagy „username and password not accepted” hibával meghiúsul.** Az alkalmazásjelszót elírták, vagy visszavonták. Hozzon létre egy újat a 2. lépésben, és illessze be újra a **Beállítások** alatt. Az alkalmazásjelszót használja, ne a Google-jelszavát.

**A küldés „says the sending limit was reached” üzenettel leáll.** Az e-mail-szolgáltatója egyelőre korlátozta Önt (napi limit, vagy túl sok egymás utáni bejelentkezési kísérlet). A beállítások rendben vannak: ne hozza létre újra az alkalmazásjelszót. A korlátok általában 24 órán belül visszaállnak, és a Delistd a következő futtatáskor ott folytatja, ahol abbahagyta. Ha ez gyakran előfordul, csökkentse a `daily_send_limit` értékét a szolgáltatója korlátja alá.

**A tesztlevél sosem érkezik meg.** Nézze meg a spam mappát. Utána nézze meg a Gmail **Sent** mappáját: ha ott van, a küldés működött.

**macOS: „can't be opened because Apple cannot check it for malicious software”.** A fájl nincs aláírva. Vagy kattintson rá jobb gombbal, válassza az **Open**, majd újra az **Open** lehetőséget, vagy futtassa ezt egyszer a Terminalban a fájlt tartalmazó mappából:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**A `localhost:8080` nem töltődik be.** Győződjön meg róla, hogy a 4. lépésben megnyílt fekete vagy Terminal ablak még nyitva van. Ha egy másik program használja a 8080-as portot, futtassa: `delistd serve -p 3000`, és látogassa meg a `http://localhost:3000` címet.

**Bezártam az ablakot, és a Delistd leállt.** Indítsa újra a 4. lépés szerint. A beállításai és az előzményei mentve vannak, és visszatérnek.

**Nem szeretnék nyitva hagyni egy ablakot.** A **Beállítások > Automatizálás** segítségével a számítógépe a háttérben, ütemezetten futtathatja a Delistdet.

Még mindig elakadt? [Nyisson hibajegyet](https://github.com/drumandbytes/delistd/issues/new), és írja meg, melyik lépés hiúsult meg, és mit mutatott a képernyő. Soha ne illessze be az alkalmazásjelszavát egy hibajegybe.

## Mi következik

- A **Fiókok** fül felsorolja, hol törölheti fiókját a közösségi médiában, webáruházakban, társkereső és egyéb szolgáltatásoknál, amelyek nem fogadnak törlési e-mailt: [account-checklist.md](account-checklist.md)
- [security.md](security.md): hol tárolódnak az adatai és jelszavai, és mit tesz és mit nem tesz velük a Delistd
- [broker-replies.md](broker-replies.md): mit kezdjen az egyes válaszfajtákkal
- [multi-profile.md](multi-profile.md): küldés egy partnernek vagy rokonnak is
- [commands.md](commands.md): a teljes parancs- és beállítás-referencia, ha több irányítást szeretne
