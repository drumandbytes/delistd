---
title: "Persónuvernd"
description: "Hvað þessi vefur safnar (án vefkaka, samanlagðar heimsóknatölur), hverju Delistd-forritið á tölvunni yðar safnar ekki (ekkert um notkun yðar berst til okkar) og hvað Drumandbytes OÜ geymir þegar þér biðjið um greidda uppsetningaraðstoð."
---

Þýðingin er til hægðarauka; enska útgáfan er bindandi.

Þrír ólíkir hlutir eru undir þessu nafni og svörin við þeim eru mjög ólík: forritið og þessi vefur, sem safna nánast engu, og valfrjáls greidd uppsetningarþjónusta, sem geymir sumar upplýsingar um yður.

## Forritið

Delistd keyrir á yðar eigin tölvu. Prófíllinn yðar, gagnamiðlararnir sem þér hafið haft samband við og
öll svör sem þér hafið fengið haldast í staðbundnum gagnagrunni á þeirri tölvu. Eyðingarbeiðnir
fara beint úr pósthólfinu yðar til gagnamiðlarans.

Ekkert er sent til okkar. Enginn notandareikningur, engin samstilling, engin fjarmæling og enginn
þjónn á okkar vegum á leiðinni. Við gætum ekki sagt yður hversu margir nota Delistd, né
hvaða gagnamiðlurum þeir hafa skrifað, því við fáum aldrei neitt af því.

Þetta leiðir af því hvernig forritið er smíðað og þér getið sannreynt það í frumkóðanum.

### Hvað fer úr vélinni yðar

Þetta eru einu tengingarnar sem Delistd myndar. Hver þeirra sést í frumkóðanum.

| Til | Hvað það fær | Hvenær |
| --- | --- | --- |
| Tölvupóstveitan yðar | Eyðingarbeiðnirnar sem þér sendið (SMTP) og innskráning til að lesa svörin (IMAP). Ef þér kveikið á afritum (sjálfgefið er slökkt á þeim) fer hver tölvupóstur líka á yðar eigið netfang | Þegar þér sendið eða leitið að svörum |
| Gagnamiðlararnir | Beiðnin sjálf: nafnið yðar og upplýsingarnar sem þér slóguð inn, með tölvupósti úr yðar eigin pósthólfi. Afskráningareyðublöð og staðfestingartenglar opnast á vefsvæði miðlarans | Þegar þér sendið, fyllið út eyðublað eða staðfestið tengil |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Niðurhal á opinbera listanum yfir gagnamiðlara. Engar upplýsingar um yður; beiðnin tilgreinir aðeins `delistd-update-brokers` | Aðeins þegar þér keyrið `delistd update` eða ýtið á hnappinn í Stillingum. Ef þér kveikið á tilkynningu um nýja lista (sjálfgefið er slökkt á henni) spyr Delistd líka einu sinni á dag. Gervigreindaraðstoð sem er tengd við Delistd getur líka spurt. |
| Microsoft | Innskráningin, fyrir Outlook.com-, Hotmail- og Live-reikninga | Við innskráningu og þegar aðgangslykillinn er endurnýjaður |
| Gervigreindaraðstoðarmaðurinn yðar | Það sem verkfærin skila, ef þér keyrið `delistd mcp` og samþykkið lotu | Aðeins á meðan `delistd mcp` er í gangi |

Ekkert annað er haft samband við. Delistd athugar ekki hvort nýjar útgáfur séu til, hleður ekki letri eða skriftum frá öðrum vefsvæðum og sendir ekki hrunskýrslur. [Öryggis- og persónuverndarlíkanið](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) sýnir hvar hvert þessara atriða er framfylgt í kóðanum.

### Innskráning á Outlook.com

Microsoft tekur aðeins við OAuth fyrir Outlook.com-, Hotmail- og Live-reikninga. Ef þér notið þá innskráningu samþykkið þér Delistd á síðu Microsoft sjálfs og tölvan yðar talar beint við Microsoft. Innskráningin (endurnýjunarlykill, e. refresh token) er geymd á tölvunni yðar, dulkóðuð eins og lykilorð, og notuð eingöngu til að senda beiðnirnar yðar og lesa svör. Drumandbytes skráði „Delistd“-forritið hjá Microsoft en fær enga lykla, engan póst og engan lista yfir þá sem skráðu sig inn. Microsoft, sem þjónustuveitandi reikningsins yðar, vinnur með innskráninguna samkvæmt eigin persónuverndarskilmálum. Microsoft sýnir forritið á samþykktarsíðu sinni sem frá staðfestum útgefanda (Drumandbytes OÜ). Þér getið afturkallað Delistd hvenær sem er í forritaheimildum Microsoft-reikningsins yðar.

## Þessi vefur

Vefurinn er kyrrstæðar síður sem Cloudflare Pages þjónar. Cloudflare situr fyrir framan
hann og heldur utan um tvenns konar samanlagðar tölur:

- Síðuflettingar (Cloudflare Web Analytics): hvaða síður eru heimsóttar, um það bil
  hversu oft, og tilvísanir.
- Tilvísanir: hvaða vefur eða tengill sendi heimsókn: nafn vefsins sem vísaði (eða
  stutt merki sem við bætum við okkar eigin tengla) og slóð síðunnar, án
  fyrirspurnarstrengsins. Geymt í þrjá mánuði.

Hvorugt setur vefkökur, notar auðkenni milli vefja eða geymir IP-töluna yðar.
Við getum ekki greint yður út úr þeim, og þess vegna er heldur enginn
vefkökuborði til að smella í gegnum.

Einn vinnsluaðili kemur við sögu þegar þér fáið þessa síðu:

| Hver | Hvað þeir sjá | Hvers vegna |
| --- | --- | --- |
| Cloudflare | IP-töluna yðar og haus beiðninnar, eins og allir vefþjónar | Að þjóna vefnum, samanlagðar heimsóknatölur |

## Greidd uppsetning og aðstoð

Forritið og þessi vefur sjá aldrei aðgangsupplýsingarnar yðar eða svör gagnamiðlara. Ef þér biðjið [Drumandbytes OÜ](/is/support/) um tilboð, eða greiðið fyrir uppsetningaraðstoð, er það sérstakt samband, og Drumandbytes OÜ (Eistland, nánar hér að neðan) er ábyrgðaraðili þess sem það felur í sér.

Það sem við söfnum frá yður: nafn yðar og netfang, það sem þér segið okkur um uppsetninguna yðar (stýrikerfi, land, póstþjónustu), tímann sem þér veljið og reikningsupplýsingar á reikningi. Þér þurfið að gefa okkur þetta til að við getum gert tilboð og unnið verkið.

| Hvað | Hvers vegna | Hve lengi |
| --- | --- | --- |
| Nafn, netfang og það sem þér skrifuðuð okkur | Til að svara yður, gera tilboð og vinna verkið | Meðan fyrirspurnin eða verkið er opið; ef þér verðið ekki viðskiptavinur er því eytt |
| Bréfaskipti við viðskiptavini | Til að veita yður stuðning og bregðast við kröfum | Allt að þremur árum eftir verkið, síðan eytt |
| Reikningsupplýsingar á reikningi | Til að senda yður reikning og uppfylla bókhaldsskyldur okkar | Sjö ár, eins og eistnesku bókhaldslögin (Accounting Act) krefjast |

Beinar uppsetningarlotur eru ekki teknar upp. Meðan á lotu stendur getum við séð skjáinn yðar, sem gæti sýnt prófílinn yðar eða svör gagnamiðlara, en við geymum ekkert af því. Þér sláið lykilorð pósthólfsins inn á yðar eigin tölvu; við fáum það aldrei, skrifum það ekki niður né höldum neinum aðgangi að vélinni yðar eftir á.

Hverjir aðrir meðhöndla það: Við notum nokkra þjónustuaðila til að reka þetta og þeir starfa samkvæmt fyrirmælum okkar:

| Hver | Hvað þeir meðhöndla | Hvers vegna |
| --- | --- | --- |
| Stripe | Greiðsluupplýsingarnar yðar og reikninginn | Að taka við greiðslu, kvittanir og hvers kyns skatta |
| Póstþjónustuaðili okkar | Skilaboðin yðar til okkar og frá okkur | Að svara yður |

Sumir þessara þjónustuaðila kunna að vinna með gögn utan EES. Þar sem þeir gera það treysta þeir á verndarráðstafanir sem lög viðurkenna, svo sem ákvörðun um fullnægjandi vernd eða stöðluð samningsákvæði. Við seljum ekki upplýsingarnar yðar né notum þær í markaðssetningu og við tökum engar sjálfvirkar ákvarðanir um yður.

[Skilmálar greiddrar uppsetningar](/support/terms/) ná yfir afganginn.

## Lagagrundvöllur

Samanlögð greining án vefkaka á opnum vef: lögmætir hagsmunir,
f-liður 1. mgr. 6. gr. GDPR. Að vita nokkurn veginn hversu margir finna verkefnið er
í réttu hlutfalli við tilganginn og getur ekki auðkennt neinn.

Greidd uppsetning og aðstoð: ráðstafanir að yðar beiðni áður en samningur er gerður og
efndir hans (b-liður 1. mgr. 6. gr.), og varðveisla reikninga því lög krefjast
þess (c-liður 1. mgr. 6. gr.).

## Réttindi yðar

Við höfum engar persónuupplýsingar um yður frá þessum vef; ekkert er geymt umfram
samanlögðu tölurnar og það sem vinnsluaðilarnir hér að ofan geyma í eigin annálum.
Því er ekkert frá yður sem við getum flutt út eða eytt.

Ef þér hafið skrifað okkur eða verið viðskiptavinur getið þér beðið um upplýsingar um hvað við höfum, látið
leiðrétta það eða eyða því, beðið um að við takmörkum notkun þess, fengið það afhent á nothæfu
sniði eða andmælt notkun okkar á því. Eyðing nær ekki til reikninga sem okkur ber að varðveita
samkvæmt lögum. Þar sem við byggjum á samþykki yðar getið þér afturkallað það hvenær sem er. Skrifið á
<privacy@drumandbytes.com> og við svörum innan mánaðar.

Ef þér notið forritið eru gögnin á tölvunni yðar, undir yðar stjórn. Eyðið
gagnagrunninum og þau eru horfin.

## Hver ber ábyrgð

Delistd er rekið af Drumandbytes OÜ (skráningarnúmer 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Eistlandi. Skrifið á <privacy@drumandbytes.com> um allt á
þessari síðu, þar á meðal um öll réttindin hér að ofan.

Þér getið einnig vakið máls á hverju sem er opinberlega sem
[GitHub issue](https://github.com/drumandbytes/delistd/issues/new).

Ef þér teljið okkur hafa farið rangt með þetta getið þér kvartað til eistnesku persónuverndarstofnunarinnar
(Andmekaitse Inspektsioon, <https://www.aki.ee>) eða, ef þér eruð annars staðar í ESB eða á EES, til landsbundinnar persónuverndarstofnunar yðar lands; sjá [Persónuverndarstofnanir](/is/authorities/).
