<!-- description: Uppsetning skref fyrir skref fyrir nýja notendur: sækið Delistd, búið til forritslykilorð í Gmail, keyrið uppsetningarhjálpina og sendið fyrstu eyðingarbeiðnirnar. -->

# Að byrja, skref fyrir skref

Þessar leiðbeiningar eru fyrir fólk sem hefur aldrei notað skipanalínu eða sjálfhýst forrit. Þær taka um 15 mínútur. Ef þér eruð föst skuluð þér fara beint í [Bilanaleit](#bilanaleit).

Delistd keyrir á yðar eigin tölvu og hefur engan þjón á okkar vegum. Hvert gögnin yðar fara:

- **Póstþjónustan yðar** (Gmail o.s.frv.): tekur við tölvupóstunum sem Delistd sendir og leyfir því að lesa svör, með forritslykilorðinu yðar.
- **Gagnamiðlararnir**: fá eyðingarbeiðnirnar yðar, sem innihalda nafn yðar og þær upplýsingar sem þér slóguð inn. Það er tilgangur forritsins. Afþökkunareyðublöð og staðfestingartenglar opna einnig vefi gagnamiðlara. Allir miðlarar sem þér skrifið fá þær, líka þeir sem reynast ekki eiga neitt um yður.
- **GitHub**: aðeins ef þér smellið á „update broker list“ (eða keyrið `delistd update`), og þá sækir Delistd opna skrá. Engar upplýsingar um yður eru sendar.
- **Gervigreindarfulltrúinn yðar**: aðeins ef þér kveikið á eiginleikanum [MCP](mcp.md).

Ekkert fer til Delistd-verkefnisins og engin rakning eða fjarmæling á sér stað.

## Áður en þér byrjið

Þér þurfið:

- Tölvu með macOS, Windows eða Linux. Delistd er ekki símaforrit.
- Netfang sem þér viljið senda úr (Gmail, iCloud, Fastmail og fleiri virka). Delistd sendir hverja eyðingarbeiðni úr því, svo svör gagnamiðlara lenda í pósthólfinu yðar.
- Nafnið yðar og, ef þér viljið að gagnamiðlarar finni yður áreiðanlega, póstfangið yðar.

Þér þurfið **ekki** að kunna að forrita.

## Skref 1: Ákveðið hvernig tölvupóstar eru sendir

Delistd getur sent tölvupóstana fyrir yður eða afhent yður þá til að senda sjálf. Veljið núna, því það ræður því hvað þér sláið inn síðar.

| | Delistd sendir þá | Þér sendið þá sjálf |
|---|---|---|
| Uppsetning | Eitt aukaskref: búa til forritslykilorð (hér að neðan) | Ekkert til að setja upp |
| Lykilorð sem Delistd fær | Forritslykilorð, ekki það raunverulega | Ekkert |
| Fyrirhöfn á hvern gagnamiðlara | Engin við sendingu; sum svör krefjast aðgerða af yðar hálfu | Opna, fara yfir og senda hvern tölvupóst í höndunum |
| Hentar | Flestum | Þeim sem vilja ekki veita neinu forriti aðgang að pósti |

Ef þér veljið „senda sjálf“ skuluð þér hoppa áfram í [Skref 5](#skref-5-keyrið-uppsetningarhjálpina) og velja valkostinn **Sleppa** á póstsíðunni. Sjá [Að senda í höndunum](#að-senda-í-höndunum) um hvernig það virkar.

## Skref 2: Fáið forritslykilorð (Gmail)

Margir spyrja: „Þarf ég að slá inn Google-lykilorðið mitt?“ Nei. Delistd biður um **forritslykilorð**, sérstakt 16 stafa lykilorð sem Google býr til fyrir eitt forrit. Það getur aðeins sent og lesið póst, þér getið eytt því hvenær sem er og raunverulega Google-lykilorðið yðar helst leyndu.

Delistd notar ekki „Sign in with Google“ (OAuth). Google krefst úttektar á forritinu fyrir það, sem sjálfhýst forrit með opnum hugbúnaðarkóða getur ekki með góðu móti staðist. Forritslykilorð er studdi valkosturinn.

1. Farið á [myaccount.google.com/security](https://myaccount.google.com/security) og skráið yður inn.
2. Finnið **2-Step Verification**. Ef þar stendur **Off** skuluð þér kveikja á því og fylgja leiðbeiningunum (símanúmer eða auðkenningarforrit dugar). Forritslykilorð eru ekki í boði án þess.
3. Opnið [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Ef síðan segir að stillingin „sé ekki í boði fyrir reikninginn yðar“ skuluð þér sjá [Bilanaleit](#bilanaleit).
4. Skrifið nafn eins og `Delistd` og smellið á **Create**.
5. Google sýnir 16 stafa lykilorð í gulum reit, eins og `abcd efgh ijkl mnop`. Afritið það núna. Google sýnir það ekki aftur. Bil skipta ekki máli þegar þér límið það í Delistd.

Hafið þann glugga opinn eða límið lykilorðið einhvers staðar til bráðabirgða fram að Skrefi 5.

Notið þér annan þjónustuaðila? [Tafla yfir þjónustuaðila](email-providers.md) telur upp hvað hver þarf (iCloud og Fastmail nota einnig forritslykilorð; Proton Mail krefst Bridge-forritsins síns).

## Skref 3: Sækið Delistd

Veljið línuna sem passar við tölvuna yðar.

**macOS eða Linux með Homebrew** (opnið Terminal-forritið og límið þessar tvær línur):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, eða macOS/Linux án Homebrew:**

1. Opnið [Releases-síðuna](https://github.com/drumandbytes/delistd/releases/latest).
2. Undir **Assets** skuluð þér sækja skrána fyrir yðar kerfi:
   - Windows: skrána sem endar á `_windows_amd64.exe` (til dæmis `delistd_<version>_windows_amd64.exe`)
   - Mac með Apple-örgjörva (M1 eða nýrri): `_darwin_arm64.tar.gz`
   - Mac með Intel-örgjörva: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (eða `_arm64` á ARM)
3. Setjið hana á stað sem auðvelt er að finna, svo sem í Downloads-möppuna. Á Mac eða Linux tvísmellið þér á `.tar.gz` til að pakka henni upp.

Vitið þér ekki hvaða Mac þér eigið? Apple-valmynd > **About This Mac**: „Chip: Apple M…“ þýðir Apple-örgjörvi, „Processor: Intel“ þýðir Intel.

Windows gæti sýnt bláan skjá með „Windows protected your PC“ í fyrsta skipti því skráin er ekki kóðaundirrituð. Smellið á **More info** og svo **Run anyway**. Ef Mac segir að ekki sé hægt að opna forritið skuluð þér sjá [Bilanaleit](#bilanaleit).

## Skref 4: Ræsið Delistd

**Windows:** tvísmellið á `.exe`-skrána sem þér sóttuð. Svartur gluggi opnast og vafrinn yðar opnar Delistd. Látið svarta gluggann vera opinn: ef þér lokið honum stöðvast Delistd.

**macOS (sótt skrá):** tvísmellið á upppökkuðu `delistd`-skrána. Terminal opnast og vafrinn yðar opnar Delistd. Ef macOS neitar skuluð þér sjá [Bilanaleit](#bilanaleit).

**macOS eða Linux með Homebrew:** opnið **Terminal**-forritið (ýtið á Cmd+bilslá, skrifið `Terminal`, ýtið á Enter), skrifið `delistd` og ýtið á Enter.

**Linux (sótt skrá):** opnið skeljarglugga í möppunni með skránni og keyrið `./delistd`.

Ef vafrinn yðar opnast ekki sjálfkrafa skuluð þér opna **<http://localhost:8080>**. Þetta vistfang virkar aðeins á yðar eigin tölvu. Til að nota annað gátt (port) keyrið þér `delistd serve -p 3000` í staðinn.

## Skref 5: Keyrið uppsetningarhjálpina

Síðan leiðir yður í gegnum þrjá skjái.

**1. Velkomin.** Smellið á **Byrja**. Ef þér viljið frekar annað tungumál skiptir valmöguleikinn í síðufætinum um tungumál alls viðmótsins (35 tungumál, sjá [languages.md](languages.md)); valið er munað í vafranum yðar.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-is-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-is-light.webp" alt="Skjámyndin „Upplýsingarnar yðar“" width="420">
</picture>

**2. Upplýsingarnar yðar.** Sláið inn nafn yðar, netfang og helst heimilisfang og land. Gagnamiðlarar nota þetta til að tengja beiðnir við færslur, svo því nákvæmari sem upplýsingarnar eru, því fleiri færslur finnast. Þetta helst á tölvunni yðar. Valfrjálsir reitir (sími, fæðingardagur, fyrri nöfn) hjálpa en eru ekki nauðsynlegir. Hvert fyrirtæki sem þér skrifið fær reitina sem þér fyllið út, svo valfrjálsu reitirnir eru málamiðlun.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-is-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-is-light.webp" alt="Skjámyndin „Tengið tölvupóstinn yðar“ með Gmail valið" width="420">
</picture>

**3. Tengið tölvupóstinn yðar.**

- **Tölvupóstveita:** veljið **Gmail** (eða yðar þjónustuaðila). Þjónustustillingarnar fyllast sjálfkrafa út. Hunsið fellivalmyndina **Þjónsstillingar**.
- **Netfang:** Gmail-netfangið yðar.
- **Forritslykilorð:** límið 16 stafa kóðann úr Skrefi 2.
- Smellið á **Halda áfram**.

Til að senda í höndunum í staðinn smellið þér á **Sleppa — ég sendi tölvupóstana sjálf(ur)** undir hnappnum **Halda áfram** og skiljið reitina eftir auða.

Delistd býðst þá til að senda **prófunarpóst** til yðar. Smellið á það, athugið pósthólfið (og ruslpóstmöppuna) og haldið áfram. Ef prófunin mistekst skuluð þér sjá [Bilanaleit](#bilanaleit).

## Skref 6: Sendið fyrstu beiðnirnar

1. Opnið **Gagnamiðlarar** í efstu valmyndinni. Lesið **Áður en þér sendið í fyrsta sinn**: þar sést hve mörg fyrirtæki fengju tölvupóst og hvaða upplýsingar um yður eru í hverju bréfi. Delistd veit ekki hvert þeirra geymir gögnin yðar: mörg munu svara að þau eigi ekkert, og sendan tölvupóst er ekki hægt að afturkalla.
2. Veljið hver á að fá beiðnirnar, hakið við „Senda aðeins upplýsingar sem þarf til að finna skrár mínar“ ef þér viljið og ýtið á **Vista og leyfa sendingu**. Til að skoða fyrst skuluð þér opna **Ítarlegar sendingarsíur** og ýta á **Forskoðun á Senda til allra**.
3. Smellið á **Senda til allra**. Fyrst eruð þér beðin um að staðfesta hversu mörg fyrirtæki fá tölvupóst núna. Delistd sendir allt að 450 tölvupósta á dag (rétt undir mörkum Gmail) og heldur áfram í næstu keyrslu þar til haft hefur verið samband við alla gagnamiðlara.
4. Látið það í friði í nokkra daga. **Stjórnborð** sýnir hverjir svöruðu og hvað krefst yðar.

„Senda til allra“ sendir tölvupóst til gagnamiðlara sem taka við beiðnum í tölvupósti (yfir 750 með öllum listanum). Hinir taka aðeins við afþökkunareyðublaði á eigin vef; síðan **Gagnamiðlarar** merkir þá og tengir á eyðublaðið, og þér fyllið þau út sjálf.

Sumir gagnamiðlarar svara með tengli til að smella á eða eyðublaði til að fylla út. Delistd telur þetta upp á síðunni **Ferli**, svo þér sjáið hvað krefst yðar. [Svör gagnamiðlara](broker-replies.md) útskýrir hvað hver tegund svars þýðir.

Landið yðar ræður bréfinu. Prófílar í ESB og EES senda GDPR-bréfið, á tungumáli gagnamiðlarans þar sem þýðing er til. Löndin 20 sem eiga bréf samkvæmt lögum landsins, frá Bretlandi, Brasilíu og Mexíkó til Tyrklands, Sádi-Arabíu og Singapúr, fá bréf skrifað fyrir eigin lög (UK GDPR bréfið er á ensku), og íbúar Colorado geta valið Colorado Privacy Act bréfið undir **Stillingar**. [templates.md](templates.md) hefur listann.

Gagnamiðlarar skrá fólk aftur með tímanum, svo endurtakið á nokkurra vikna fresti. Til að láta Delistd gera það sjálfkrafa skuluð þér opna **Stillingar → Sjálfvirkni** og setja upp tímaáætlunina.

## Að senda í höndunum

Með valkostinn „Sleppa“ valinn sendir Delistd aldrei neitt. Á síðunni **Gagnamiðlarar** er hjá hverjum gagnamiðlara tengillinn **Tölvupóstur** sem sýnir tilbúna skeytið með hnappnum **Opna í póstforriti**. Sendið það úr venjulega póstforritinu yðar og ýtið svo á **Merkja sem sent** svo Delistd haldi utan um það. Það er hægara fyrir yfir 1.400 gagnamiðlara, og því nota margir það fyrir fáeina mikilvæga og láta Delistd senda afganginn.

## Bilanaleit

**Síðan „App passwords“ segir að hún sé ekki í boði.** Google felur hana þegar 2-Step Verification er slökkt, fyrir reikninga í Advanced Protection og fyrir marga vinnu- eða skólareikninga (Google Workspace) þar sem kerfisstjórinn hefur slökkt á henni. Lausn: kveikið á 2-Step Verification, eða notið persónulegt Gmail-netfang, eða notið valkostinn „Sleppa“ og sendið í höndunum.

**Prófunarpósturinn mistekst með „authentication failed“ eða „username and password not accepted“.** Forritslykilorðið var rangt slegið inn eða afturkallað. Búið til nýtt í Skrefi 2 og límið það aftur inn undir **Stillingar**. Notið forritslykilorðið, ekki Google-lykilorðið yðar.

**Sending stöðvast með „says the sending limit was reached“.** Póstþjónustan þín hefur sett þak á yður í bili (dagleg takmörkun, eða of margar innskráningartilraunir í röð). Stillingarnar eru í lagi: ekki búa til forritslykilorðið upp á nýtt. Þakið endurstillist yfirleitt innan 24 klukkustunda og Delistd heldur áfram þar sem frá var horfið næst þegar það keyrir. Ef þetta gerist ítrekað skuluð þér lækka `daily_send_limit` niður fyrir þak þjónustuaðilans.

**Prófunarpósturinn berst aldrei.** Athugið ruslpóst. Athugið svo **Sent**-möppuna í Gmail: ef hann er þar tókst sendingin.

**macOS: „can't be opened because Apple cannot check it for malicious software“.** Skráin er óundirrituð. Hægrismellið á hana, veljið **Open** og svo **Open** aftur, eða keyrið þetta einu sinni í Terminal úr möppunni sem geymir skrána:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` hleðst ekki.** Gangið úr skugga um að svarti glugginn eða Terminal-glugginn úr Skrefi 4 sé enn opinn. Ef annað forrit notar gátt 8080 skuluð þér keyra `delistd serve -p 3000` og fara á `http://localhost:3000`.

**Ég lokaði glugganum og Delistd stöðvaðist.** Ræsið það aftur eins og í Skrefi 4. Stillingarnar yðar og sagan eru vistaðar og koma aftur.

**Ég vil helst ekki hafa glugga opinn.** Notið **Stillingar → Sjálfvirkni** til að láta tölvuna keyra Delistd samkvæmt tímaáætlun í bakgrunni.

Enn föst? [Opnið issue](https://github.com/drumandbytes/delistd/issues/new) og segið hvaða skref mistókst og hvað skjárinn sýndi. Límið aldrei forritslykilorðið yðar í issue.

## Hvað næst

- **Accounts** flipinn telur upp hvar þér eyðið reikningnum yðar á samfélagsmiðlum, í netverslunum, á stefnumótasíðum og hjá annarri þjónustu sem tekur ekki við eyðingarpóstum: [account-checklist.md](account-checklist.md)
- [security.md](security.md): hvar gögnin yðar og lykilorð eru geymd, og hvað Delistd gerir og gerir ekki við þau
- [broker-replies.md](broker-replies.md): hvað á að gera við hverja tegund svars
- [multi-profile.md](multi-profile.md): að senda líka fyrir maka eða ættingja
- [commands.md](commands.md): full skipana- og stillingahandbók þegar þér viljið meiri stjórn
