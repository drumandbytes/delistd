---
title: "Persónuvernd"
description: "Hvað þessi vefur safnar (án vefkaka, samanlagðar heimsóknatölur), hverju Delistd-forritið á tölvunni þinni safnar ekki (ekkert um notkun þína berst til okkar) og hvað Drumandbytes OÜ geymir þegar þú biður um greidda uppsetningaraðstoð."
---

Þýðingin er til hægðarauka; enska útgáfan er bindandi.

Þrír ólíkir hlutir eru undir þessu nafni og svörin við þeim eru mjög ólík: forritið og þessi vefur, sem safna nánast engu, og valfrjáls greidd uppsetningarþjónusta, sem geymir sumar upplýsingar um þig.

## Forritið

Delistd keyrir á þinni eigin tölvu. Prófíllinn þinn, gagnamiðlararnir sem þú hefur haft samband við og
öll svör sem þú hefur fengið haldast í staðbundnum gagnagrunni á þeirri tölvu. Eyðingarbeiðnir
fara beint úr pósthólfinu þínu til gagnamiðlarans.

Ekkert er sent til okkar. Enginn notandareikningur, engin samstilling, engin fjarmæling og enginn
þjónn á okkar vegum á leiðinni. Við gætum ekki sagt þér hversu margir nota Delistd, né
hvaða gagnamiðlurum þeir hafa skrifað, því við fáum aldrei neitt af því.

Þetta leiðir af því hvernig forritið er smíðað og þú getur sannreynt það í frumkóðanum.

### Hvað fer úr vélinni þinni

Þetta eru einu tengingarnar sem Delistd myndar. Hver þeirra sést í frumkóðanum.

| Til | Hvað það fær | Hvenær |
| --- | --- | --- |
| Tölvupóstveitan þín | Eyðingarbeiðnirnar sem þú sendir (SMTP) og innskráning til að lesa svörin (IMAP). Ef þú kveikir á afritum (sjálfgefið er slökkt á þeim) fer hver tölvupóstur líka á þitt eigið netfang | Þegar þú sendir eða leitar að svörum |
| Gagnamiðlararnir | Beiðnin sjálf: nafnið þitt og upplýsingarnar sem þú slóst inn, með tölvupósti úr þínu eigin pósthólfi. Afskráningareyðublöð og staðfestingartenglar opnast á vefsvæði miðlarans | Þegar þú sendir, fyllir út eyðublað eða staðfestir tengil |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Niðurhal á opinbera listanum yfir gagnamiðlara. Engar upplýsingar um þig; beiðnin tilgreinir aðeins `delistd-update-brokers` | Aðeins þegar þú keyrir `delistd update` eða ýtir á hnappinn í Stillingum. Ef þú kveikir á tilkynningu um nýja lista (sjálfgefið er slökkt á henni) spyr Delistd líka einu sinni á dag. Gervigreindaraðstoð sem er tengd við Delistd getur líka spurt. |
| Microsoft | Innskráningin, fyrir Outlook.com-, Hotmail- og Live-reikninga | Við innskráningu og þegar aðgangslykillinn er endurnýjaður |
| Gervigreindaraðstoðarmaðurinn þinn | Það sem verkfærin skila, ef þú keyrir `delistd mcp` og samþykkir lotu | Aðeins á meðan `delistd mcp` er í gangi |

Ekkert annað er haft samband við. Delistd athugar ekki hvort nýjar útgáfur séu til, hleður ekki letri eða skriftum frá öðrum vefsvæðum og sendir ekki hrunskýrslur. [Öryggis- og persónuverndarlíkanið](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) sýnir hvar hvert þessara atriða er framfylgt í kóðanum.

### Innskráning á Outlook.com

Microsoft tekur aðeins við OAuth fyrir Outlook.com-, Hotmail- og Live-reikninga. Ef þú notar þá innskráningu samþykkirðu Delistd á síðu Microsoft sjálfs og tölvan þín talar beint við Microsoft. Innskráningin (endurnýjunarlykill, e. refresh token) er geymd á tölvunni þinni, dulkóðuð eins og lykilorð, og notuð eingöngu til að senda beiðnirnar þínar og lesa svör. Drumandbytes skráði „Delistd“-forritið hjá Microsoft en fær enga lykla, engan póst og engan lista yfir þá sem skráðu sig inn. Microsoft, sem þjónustuveitandi reikningsins þíns, vinnur með innskráninguna samkvæmt eigin persónuverndarskilmálum. Microsoft sýnir forritið á samþykktarsíðu sinni sem frá staðfestum útgefanda (Drumandbytes OÜ). Þú getur afturkallað Delistd hvenær sem er í forritaheimildum Microsoft-reikningsins þíns.

## Þessi vefur

Vefurinn er kyrrstæðar síður sem Cloudflare Pages þjónar. Cloudflare situr fyrir framan
hann og heldur utan um tvenns konar samanlagðar tölur:

- Síðuflettingar (Cloudflare Web Analytics): hvaða síður eru heimsóttar, um það bil
  hversu oft, og tilvísanir.
- Tilvísanir: hvaða vefur eða tengill sendi heimsókn: nafn vefsins sem vísaði (eða
  stutt merki sem við bætum við okkar eigin tengla) og slóð síðunnar, án
  fyrirspurnarstrengsins. Geymt í þrjá mánuði.

Hvorugt setur vefkökur, notar auðkenni milli vefja eða geymir IP-töluna þína.
Við getum ekki greint þig út úr þeim, og þess vegna er heldur enginn
vefkökuborði til að smella í gegnum.

Einn vinnsluaðili kemur við sögu þegar þú færð þessa síðu:

| Hver | Hvað þeir sjá | Hvers vegna |
| --- | --- | --- |
| Cloudflare | IP-töluna þína og haus beiðninnar, eins og allir vefþjónar | Að þjóna vefnum, samanlagðar heimsóknatölur |

## Greidd uppsetning og aðstoð

Forritið og þessi vefur sjá aldrei aðgangsupplýsingarnar þínar eða svör gagnamiðlara. Ef þú biður [Drumandbytes OÜ](/is/support/) um tilboð, eða greiðir fyrir uppsetningaraðstoð, er það sérstakt samband, og Drumandbytes OÜ (Eistland, nánar hér að neðan) er ábyrgðaraðili þess sem það felur í sér.

Það sem við söfnum frá þér: nafn þitt og netfang, það sem þú segir okkur um uppsetninguna þína (stýrikerfi, land, póstþjónustu), tímann sem þú velur og reikningsupplýsingar á reikningi. Þú þarft að gefa okkur þetta til að við getum gert tilboð og unnið verkið.

| Hvað | Hvers vegna | Hve lengi |
| --- | --- | --- |
| Nafn, netfang og það sem þú skrifaðir okkur | Til að svara þér, gera tilboð og vinna verkið | Meðan fyrirspurnin eða verkið er opið; ef þú verður ekki viðskiptavinur er því eytt |
| Bréfaskipti við viðskiptavini | Til að veita þér stuðning og bregðast við kröfum | Allt að þremur árum eftir verkið, síðan eytt |
| Reikningsupplýsingar á reikningi | Til að senda þér reikning og uppfylla bókhaldsskyldur okkar | Sjö ár, eins og eistnesku bókhaldslögin (Accounting Act) krefjast |

Beinar uppsetningarlotur eru ekki teknar upp. Meðan á lotu stendur getum við séð skjáinn þinn, sem gæti sýnt prófílinn þinn eða svör gagnamiðlara, en við geymum ekkert af því. Þú slærð lykilorð pósthólfsins inn á þinni eigin tölvu; við fáum það aldrei, skrifum það ekki niður né höldum neinum aðgangi að vélinni þinni eftir á.

Hverjir aðrir meðhöndla það: Við notum nokkra þjónustuaðila til að reka þetta og þeir starfa samkvæmt fyrirmælum okkar:

| Hver | Hvað þeir meðhöndla | Hvers vegna |
| --- | --- | --- |
| Stripe | Greiðsluupplýsingarnar þínar og reikninginn | Að taka við greiðslu, kvittanir og hvers kyns skatta |
| Póstþjónustuaðili okkar | Skilaboðin þín til okkar og frá okkur | Að svara þér |

Sumir þessara þjónustuaðila kunna að vinna með gögn utan EES. Þar sem þeir gera það treysta þeir á verndarráðstafanir sem lög viðurkenna, svo sem ákvörðun um fullnægjandi vernd eða stöðluð samningsákvæði. Við seljum ekki upplýsingarnar þínar né notum þær í markaðssetningu og við tökum engar sjálfvirkar ákvarðanir um þig.

[Skilmálar greiddrar uppsetningar](/support/terms/) ná yfir afganginn.

## Lagagrundvöllur

Samanlögð greining án vefkaka á opnum vef: lögmætir hagsmunir,
f-liður 1. mgr. 6. gr. GDPR. Að vita nokkurn veginn hversu margir finna verkefnið er
í réttu hlutfalli við tilganginn og getur ekki auðkennt neinn.

Greidd uppsetning og aðstoð: ráðstafanir að þinni beiðni áður en samningur er gerður og
efndir hans (b-liður 1. mgr. 6. gr.), og varðveisla reikninga því lög krefjast
þess (c-liður 1. mgr. 6. gr.).

## Réttindi þín

Við höfum engar persónuupplýsingar um þig frá þessum vef; ekkert er geymt umfram
samanlögðu tölurnar og það sem vinnsluaðilarnir hér að ofan geyma í eigin annálum.
Því er ekkert frá þér sem við getum flutt út eða eytt.

Ef þú hefur skrifað okkur eða verið viðskiptavinur geturðu beðið um upplýsingar um hvað við höfum, látið
leiðrétta það eða eyða því, beðið um að við takmörkum notkun þess, fengið það afhent á nothæfu
sniði eða andmælt notkun okkar á því. Eyðing nær ekki til reikninga sem okkur ber að varðveita
samkvæmt lögum. Þar sem við byggjum á samþykki þínu geturðu afturkallað það hvenær sem er. Skrifaðu á
<privacy@drumandbytes.com> og við svörum innan mánaðar.

Ef þú notar forritið eru gögnin á tölvunni þinni, undir þinni stjórn. Eyddu
gagnagrunninum og þau eru horfin.

## Hver ber ábyrgð

Delistd er rekið af Drumandbytes OÜ (skráningarnúmer 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Eistlandi. Skrifaðu á <privacy@drumandbytes.com> um allt á
þessari síðu, þar á meðal um öll réttindin hér að ofan.

Þú getur einnig vakið máls á hverju sem er opinberlega sem
[GitHub issue](https://github.com/drumandbytes/delistd/issues/new).

Ef þú telur okkur hafa farið rangt með þetta geturðu kvartað til eistnesku persónuverndarstofnunarinnar
(Andmekaitse Inspektsioon, <https://www.aki.ee>) eða, ef þú ert annars staðar í ESB eða á EES, til landsbundinnar persónuverndarstofnunar þíns lands; sjá [Persónuverndarstofnanir](/is/authorities/).
