<!-- description: Uppsetning skref fyrir skref fyrir nýja notendur: sæktu Delistd, búðu til forritslykilorð í Gmail, keyrðu uppsetningarhjálpina og sendu fyrstu eyðingarbeiðnirnar. -->

# Að byrja, skref fyrir skref

Þessar leiðbeiningar eru fyrir fólk sem hefur aldrei notað skipanalínu eða sjálfhýst forrit. Þær taka um 15 mínútur. Ef þú ert föst(fastur) skaltu fara beint í [Bilanaleit](#bilanaleit).

Delistd keyrir á þinni eigin tölvu og hefur engan þjón á okkar vegum. Hvert gögnin þín fara:

- **Póstþjónustan þín** (Gmail o.s.frv.): tekur við tölvupóstunum sem Delistd sendir og leyfir því að lesa svör, með forritslykilorðinu þínu.
- **Gagnamiðlararnir**: fá eyðingarbeiðnirnar þínar, sem innihalda nafn þitt og þær upplýsingar sem þú slóst inn. Það er tilgangur forritsins. Afþökkunareyðublöð og staðfestingartenglar opna einnig vefi gagnamiðlara. Allir miðlarar sem þú skrifar fá þær, líka þeir sem reynast ekki eiga neitt um þig.
- **GitHub**: aðeins ef þú smellir á „update broker list“ (eða keyrir `delistd update-brokers`), og þá sækir Delistd opna skrá. Engar upplýsingar um þig eru sendar.
- **Gervigreindarfulltrúinn þinn**: aðeins ef þú kveikir á tilraunaeiginleikanum [MCP](mcp.md).

Ekkert fer til Delistd-verkefnisins og engin rakning eða fjarmæling á sér stað.

## Áður en þú byrjar

Þú þarft:

- Tölvu með macOS, Windows eða Linux. Delistd er ekki símaforrit.
- Netfang sem þú vilt senda úr (Gmail, iCloud, Fastmail og fleiri virka). Delistd sendir hverja eyðingarbeiðni úr því, svo svör gagnamiðlara lenda í pósthólfinu þínu.
- Nafnið þitt og, ef þú vilt að gagnamiðlarar finni þig áreiðanlega, póstfangið þitt.

Þú þarft **ekki** að kunna að forrita.

## Skref 1: Ákveddu hvernig tölvupóstar eru sendir

Delistd getur sent tölvupóstana fyrir þig eða afhent þér þá til að senda sjálf(ur). Veldu núna, því það ræður því hvað þú slærð inn síðar.

| | Delistd sendir þá | Þú sendir þá sjálf(ur) |
|---|---|---|
| Uppsetning | Eitt aukaskref: búa til forritslykilorð (hér að neðan) | Ekkert til að setja upp |
| Lykilorð sem Delistd fær | Forritslykilorð, ekki það raunverulega | Ekkert |
| Fyrirhöfn á hvern gagnamiðlara | Engin við sendingu; sum svör krefjast aðgerða af þinni hálfu | Opna, fara yfir og senda hvern tölvupóst í höndunum |
| Hentar | Flestum | Þeim sem vilja ekki veita neinu forriti aðgang að pósti |

Ef þú velur „senda sjálf(ur)“ skaltu hoppa áfram í [Skref 5](#skref-5-keyrðu-uppsetningarhjálpina) og velja valkostinn **Sleppa** á póstsíðunni. Sjá [Að senda í höndunum](#að-senda-í-höndunum) um hvernig það virkar.

## Skref 2: Fáðu forritslykilorð (Gmail)

Margir spyrja: „Þarf ég að slá inn Google-lykilorðið mitt?“ Nei. Delistd biður um **forritslykilorð**, sérstakt 16 stafa lykilorð sem Google býr til fyrir eitt forrit. Það getur aðeins sent og lesið póst, þú getur eytt því hvenær sem er og raunverulega Google-lykilorðið þitt helst leyndu.

Delistd notar ekki „Sign in with Google“ (OAuth). Google krefst úttektar á forritinu fyrir það, sem sjálfhýst forrit með opnum hugbúnaðarkóða getur ekki með góðu móti staðist. Forritslykilorð er studdi valkosturinn.

1. Farðu á [myaccount.google.com/security](https://myaccount.google.com/security) og skráðu þig inn.
2. Finndu **2-Step Verification**. Ef þar stendur **Off** skaltu kveikja á því og fylgja leiðbeiningunum (símanúmer eða auðkenningarforrit dugar). Forritslykilorð eru ekki í boði án þess.
3. Opnaðu [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Ef síðan segir að stillingin „sé ekki í boði fyrir reikninginn þinn“ skaltu sjá [Bilanaleit](#bilanaleit).
4. Skrifaðu nafn eins og `Delistd` og smelltu á **Create**.
5. Google sýnir 16 stafa lykilorð í gulum reit, eins og `abcd efgh ijkl mnop`. Afritaðu það núna. Google sýnir það ekki aftur. Bil skipta ekki máli þegar þú límir það í Delistd.

Hafðu þann glugga opinn eða límdu lykilorðið einhvers staðar til bráðabirgða fram að Skrefi 5.

Notarðu annan þjónustuaðila? [Tafla yfir þjónustuaðila](email-providers.md) telur upp hvað hver þarf (iCloud og Fastmail nota einnig forritslykilorð; Proton Mail krefst Bridge-forritsins síns).

## Skref 3: Sæktu Delistd

Veldu línuna sem passar við tölvuna þína.

**macOS eða Linux með Homebrew** (opnaðu Terminal-forritið og límdu þessar tvær línur):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, eða macOS/Linux án Homebrew:**

1. Opnaðu [Releases-síðuna](https://github.com/drumandbytes/delistd/releases/latest).
2. Undir **Assets** skaltu sækja skrána fyrir þitt kerfi:
   - Windows: skrána sem endar á `_windows_amd64.exe` (til dæmis `delistd_<version>_windows_amd64.exe`)
   - Mac með Apple-örgjörva (M1 eða nýrri): `_darwin_arm64.tar.gz`
   - Mac með Intel-örgjörva: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (eða `_arm64` á ARM)
3. Settu hana á stað sem auðvelt er að finna, svo sem í Downloads-möppuna. Á Mac eða Linux tvísmellirðu á `.tar.gz` til að pakka henni upp.

Veistu ekki hvaða Mac þú átt? Apple-valmynd > **About This Mac**: „Chip: Apple M…“ þýðir Apple-örgjörvi, „Processor: Intel“ þýðir Intel.

Windows gæti sýnt bláan skjá með „Windows protected your PC“ í fyrsta skipti því skráin er ekki kóðaundirrituð. Smelltu á **More info** og svo **Run anyway**. Ef Mac segir að ekki sé hægt að opna forritið skaltu sjá [Bilanaleit](#bilanaleit).

## Skref 4: Ræstu Delistd

**Windows:** tvísmelltu á `.exe`-skrána sem þú sóttir. Svartur gluggi opnast og vafrinn þinn opnar Delistd. Láttu svarta gluggann vera opinn: ef þú lokar honum stöðvast Delistd.

**macOS (sótt skrá):** tvísmelltu á upppökkuðu `delistd`-skrána. Terminal opnast og vafrinn þinn opnar Delistd. Ef macOS neitar skaltu sjá [Bilanaleit](#bilanaleit).

**macOS eða Linux með Homebrew:** opnaðu **Terminal**-forritið (ýttu á Cmd+bilslá, skrifaðu `Terminal`, ýttu á Enter), skrifaðu `delistd` og ýttu á Enter.

**Linux (sótt skrá):** opnaðu skeljarglugga í möppunni með skránni og keyrðu `./delistd`.

Ef vafrinn þinn opnast ekki sjálfkrafa skaltu opna **<http://localhost:8080>**. Þetta vistfang virkar aðeins á þinni eigin tölvu. Til að nota annað gátt (port) keyrirðu `delistd serve -p 3000` í staðinn.

## Skref 5: Keyrðu uppsetningarhjálpina

Síðan leiðir þig í gegnum þrjá skjái.

**1. Velkomin(n).** Smelltu á **Byrja**. Ef þú vilt frekar annað tungumál skiptir valmöguleikinn í síðufætinum um tungumál alls viðmótsins (35 tungumál, sjá [languages.md](languages.md)); valið er munað í vafranum þínum.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-is-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-is-light.webp" alt="Skjámyndin „Upplýsingarnar þínar“" width="420">
</picture>

**2. Upplýsingarnar þínar.** Sláðu inn nafn þitt, netfang og helst heimilisfang og land. Gagnamiðlarar nota þetta til að tengja beiðnir við færslur, svo því nákvæmari sem upplýsingarnar eru, því fleiri færslur finnast. Þetta helst á tölvunni þinni. Valfrjálsir reitir (sími, fæðingardagur, fyrri nöfn) hjálpa en eru ekki nauðsynlegir. Hvert fyrirtæki sem þú skrifar fær reitina sem þú fyllir út, svo valfrjálsu reitirnir eru málamiðlun.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-is-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-is-light.webp" alt="Skjámyndin „Tengdu tölvupóstinn þinn“ með Gmail valið" width="420">
</picture>

**3. Tengdu tölvupóstinn þinn.**

- **Tölvupóstveita:** veldu **Gmail** (eða þinn þjónustuaðila). Þjónustustillingarnar fyllast sjálfkrafa út. Hunsaðu fellivalmyndina **Þjónsstillingar**.
- **Netfang:** Gmail-netfangið þitt.
- **Forritslykilorð:** límdu 16 stafa kóðann úr Skrefi 2.
- Smelltu á **Halda áfram**.

Til að senda í höndunum í staðinn smellirðu á **Sleppa — ég sendi tölvupóstana sjálf(ur)** undir hnappnum **Halda áfram** og skilur reitina eftir auða.

Delistd býðst þá til að senda **prófunarpóst** til þín. Smelltu á það, athugaðu pósthólfið (og ruslpóstmöppuna) og haltu áfram. Ef prófunin mistekst skaltu sjá [Bilanaleit](#bilanaleit).

## Skref 6: Sendu fyrstu beiðnirnar

1. Opnaðu **Gagnamiðlarar** í efstu valmyndinni. Lestu **Áður en þú sendir í fyrsta sinn**: þar sést hve mörg fyrirtæki fengju tölvupóst og hvaða upplýsingar um þig eru í hverju bréfi. Delistd veit ekki hvert þeirra geymir gögnin þín: mörg munu svara að þau eigi ekkert, og sendan tölvupóst er ekki hægt að afturkalla.
2. Veldu hver á að fá beiðnirnar, hakaðu við „Senda aðeins upplýsingar sem þarf til að finna skrár mínar“ ef þú vilt og ýttu á **Vista og leyfa sendingu**. Til að skoða fyrst skaltu opna **Ítarlegar sendingarsíur** og ýta á **Forskoðun á Senda til allra**.
3. Smelltu á **Senda til allra**. Fyrst ertu beðin(n) um að staðfesta hversu mörg fyrirtæki fá tölvupóst núna. Delistd sendir allt að 450 tölvupósta á dag (rétt undir mörkum Gmail) og heldur áfram í næstu keyrslu þar til haft hefur verið samband við alla gagnamiðlara.
4. Láttu það í friði í nokkra daga. **Stjórnborð** sýnir hverjir svöruðu og hvað krefst þín.

„Senda til allra“ sendir tölvupóst til gagnamiðlara sem taka við beiðnum í tölvupósti (yfir 1.000 af þeim 1.400+ sem eru á listanum). Hinir taka aðeins við afþökkunareyðublaði á eigin vef; síðan **Gagnamiðlarar** merkir þá og tengir á eyðublaðið, og þú fyllir þau út sjálf(ur).

Sumir gagnamiðlarar svara með tengli til að smella á eða eyðublaði til að fylla út. Delistd telur þetta upp á síðunni **Ferli**, svo þú sjáir hvað krefst þín. [Svör gagnamiðlara](broker-replies.md) útskýrir hvað hver tegund svars þýðir.

Landið þitt ræður bréfinu. Prófílar í ESB og EES senda GDPR-bréfið, á tungumáli gagnamiðlarans þar sem þýðing er til. Löndin 20 sem eiga bréf samkvæmt lögum landsins, frá Bretlandi, Brasilíu og Mexíkó til Tyrklands, Sádi-Arabíu og Singapúr, fá bréf skrifað fyrir eigin lög (UK GDPR bréfið er á ensku), og íbúar Colorado geta valið Colorado Privacy Act bréfið undir **Stillingar**. [templates.md](templates.md) hefur listann.

Gagnamiðlarar skrá fólk aftur með tímanum, svo endurtaktu á nokkurra vikna fresti. Til að láta Delistd gera það sjálfkrafa skaltu opna **Stillingar → Sjálfvirkni** og setja upp tímaáætlunina.

## Að senda í höndunum

Með valkostinn „Sleppa“ valinn sendir Delistd aldrei neitt. Á síðunni **Gagnamiðlarar** er hjá hverjum gagnamiðlara tengillinn **Tölvupóstur** sem sýnir tilbúna skeytið með hnappnum **Opna í póstforriti**. Sendu það úr venjulega póstforritinu þínu og ýttu svo á **Merkja sem sent** svo Delistd haldi utan um það. Það er hægara fyrir yfir 1.400 gagnamiðlara, og því nota margir það fyrir fáeina mikilvæga og láta Delistd senda afganginn.

## Bilanaleit

**Síðan „App passwords“ segir að hún sé ekki í boði.** Google felur hana þegar 2-Step Verification er slökkt, fyrir reikninga í Advanced Protection og fyrir marga vinnu- eða skólareikninga (Google Workspace) þar sem kerfisstjórinn hefur slökkt á henni. Lausn: kveiktu á 2-Step Verification, eða notaðu persónulegt Gmail-netfang, eða notaðu valkostinn „Sleppa“ og sendu í höndunum.

**Prófunarpósturinn mistekst með „authentication failed“ eða „username and password not accepted“.** Forritslykilorðið var rangt slegið inn eða afturkallað. Búðu til nýtt í Skrefi 2 og límdu það aftur inn undir **Stillingar**. Notaðu forritslykilorðið, ekki Google-lykilorðið þitt.

**Sending stöðvast með „says the sending limit was reached“.** Póstþjónustan þín hefur sett þak á þig í bili (dagleg takmörkun, eða of margar innskráningartilraunir í röð). Stillingarnar eru í lagi: ekki búa til forritslykilorðið upp á nýtt. Þakið endurstillist yfirleitt innan 24 klukkustunda og Delistd heldur áfram þar sem frá var horfið næst þegar það keyrir. Ef þetta gerist ítrekað skaltu lækka `daily_send_limit` niður fyrir þak þjónustuaðilans.

**Prófunarpósturinn berst aldrei.** Athugaðu ruslpóst. Athugaðu svo **Sent**-möppuna í Gmail: ef hann er þar tókst sendingin.

**macOS: „can't be opened because Apple cannot check it for malicious software“.** Skráin er óundirrituð. Hægrismelltu á hana, veldu **Open** og svo **Open** aftur, eða keyrðu þetta einu sinni í Terminal úr möppunni sem geymir skrána:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` hleðst ekki.** Gakktu úr skugga um að svarti glugginn eða Terminal-glugginn úr Skrefi 4 sé enn opinn. Ef annað forrit notar gátt 8080 skaltu keyra `delistd serve -p 3000` og fara á `http://localhost:3000`.

**Ég lokaði glugganum og Delistd stöðvaðist.** Ræstu það aftur eins og í Skrefi 4. Stillingarnar þínar og sagan eru vistaðar og koma aftur.

**Ég vil helst ekki hafa glugga opinn.** Notaðu **Stillingar → Sjálfvirkni** til að láta tölvuna keyra Delistd samkvæmt tímaáætlun í bakgrunni.

Enn föst(fastur)? [Opnaðu issue](https://github.com/drumandbytes/delistd/issues/new) og segðu hvaða skref mistókst og hvað skjárinn sýndi. Límdu aldrei forritslykilorðið þitt í issue.

## Hvað næst

- **Accounts** flipinn telur upp hvar þú eyðir reikningnum þínum á samfélagsmiðlum, í netverslunum, á stefnumótasíðum og hjá annarri þjónustu sem tekur ekki við eyðingarpóstum: [account-checklist.md](account-checklist.md)
- [security.md](security.md): hvar gögnin þín og lykilorð eru geymd, og hvað Delistd gerir og gerir ekki við þau
- [broker-replies.md](broker-replies.md): hvað á að gera við hverja tegund svars
- [multi-profile.md](multi-profile.md): að senda líka fyrir maka eða ættingja
- [commands.md](commands.md): full skipana- og stillingahandbók þegar þú vilt meiri stjórn
