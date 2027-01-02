---
title: "Öryggis- og persónuverndarlíkan"
description: "Hvað Delistd geymir, hvað fer úr tölvunni yðar, hvernig tölvupóstlykilorð eru vernduð og hvaða athuganir gilda um svör gagnamiðlara, tengla og uppfærslur á listanum."
---

Þýðingin er til hægðarauka; enska útgáfan er bindandi.

Delistd keyrir á yðar eigin tölvu. Þessi síða lýsir því hvað það geymir, hvað það sendir og hvernig það meðhöndlar gögn sem það getur ekki treyst. Athuganirnar sem lýst er eru í kóðanum.

## Hvað fer úr tölvunni yðar

- Beiðnir um eyðingu fara af tölvupóstreikningi yðar til gagnamiðlaranna. Delistd les svör með innskráningu í yðar eigið pósthólf. Ef þér kveikið á afritum (sjálfgefið er slökkt á þeim) fer hver tölvupóstur líka á yðar eigið netfang.
- Afskráningareyðublöð og staðfestingartenglar opnast á vefsvæði gagnamiðlarans sjálfs.
- GitHub fær beiðni um opinbera listann yfir gagnamiðlara þegar þér biðjið um uppfærslu. Engar upplýsingar um yður eru sendar. Ef þér kveikið á tilkynningu um nýja lista (sjálfgefið er slökkt á henni) spyr Delistd líka einu sinni á dag. Gervigreindaraðstoð sem er tengd við Delistd getur líka spurt.
- Outlook.com-reikningar skrá sig inn beint hjá Microsoft.
- Ekkert fer til Delistd-verkefnisins. Það er enginn notandareikningur, samstilling eða fjarmæling.

## Hvað er geymt

Prófíllinn yðar, stillingar og saga eru skrár undir `~/.delistd`. Stillingaskráin er aðeins læsileg fyrir yður. Tölvupóstlykilorð eru dulkóðuð með lykli sem er bundinn við vélina yðar og notandann, þannig að afrituð skrá virkar ekki annars staðar. Þér getið bætt við aðgangssetningu; eftir það er ekki hægt að afkóða lykilorðin án hennar og engin endurheimt er til ef þér gleymið henni. Merkingar yðar á gátlista um eyðingu aðganga eru geymdar í sögugagnagrunninum og aldrei í stillingaskránni.

## Vefviðmótið

Það hlustar aðeins á localhost og hefur enga innskráningu. Það hafnar beiðnum til annarra vélarheita og beiðnum sem aðrar vefsíður hafa hafið. Ef þér keyrið það í gámi skuluð þér aðeins birta gáttina á `127.0.0.1`.

## Svörum er ekki treyst

- Svar sem hljómar eins og „lokið“ eða „við eigum engin gögn um yður“ breytir stöðu beiðni aðeins ef móttökupóstþjónninn ábyrgðist sendandann (staðist DMARC- eða DKIM-prófun) eða svarið vitnar í skilaboðin sem þér sendið. Annars er það geymt svo þér getið lesið það og merkt til yfirferðar.
- Tilkynning um óskilaðan tölvupóst án slíkrar sönnunar er aldrei notuð til að fjarlægja netfang gagnamiðlara sjálfkrafa.
- Þegar margir prófílar eru á einu pósthólfi er svar skráð undir prófílnum sem sendi skilaboðin sem það vitnar í.
- Staðfestingartenglar opnast aðeins ef þeir nota `https`, vísa á lén sendandi gagnamiðlara og haldast þar í gegnum allar áframsendingar. Eyðublöð eru aðeins fyllt út á `https`-síðum gagnamiðlarans sjálfs.

## Listi gagnamiðlara

Uppfærslur eru undirritaðar. Delistd hafnar listum sem eru ekki undirritaðir með lykli þess og ekki er hægt að slökkva á þessari athugun. Listinn ákveður hvert gögnin yðar eru send. Uppfærsla er staðfest áður en hún kemur í stað nokkurs hlutar og Delistd hafnar uppfærslu þar sem meira en 20 % núverandi gagnamiðlara hafa breytt netfangi, afskráningartengli eða vefsvæði (eða verið bætt við eða fjarlægð), nema þér gefið `--force`. Eftir uppfærslu á Delistd gildir listinn sem er innbyggður í nýju útgáfuna fram yfir eldra niðurhal þar til þér uppfærið aftur.

## Sendingarmörk

Dagleg mörk (450 sjálfgefið) eru talin fyrir allt pósthólfið: prófílar sem senda af sama reikningi deila þeim, og það gera líka tölvupóstar um eyðingu aðganga. Delistd stöðvast eftir þrjár misheppnaðar auðkenningar í röð.

Allar upplýsingar eru í [öryggisskjölunum](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Til að tilkynna vandamál skuluð þér opna [GitHub-issue](https://github.com/drumandbytes/delistd/issues) eða skrifa á {{< param supportEmail >}}.

## Tilkynning um öryggisveikleika

Opnið ekki opinbert issue vegna öryggisveikleika. Notið [einkatilkynningu um veikleika](https://github.com/drumandbytes/delistd/security/advisories/new) á GitHub eða skrifið á contact@drumandbytes.com. Þér fáið móttökustaðfestingu innan 5 virkra daga og fyrsta mat innan 10. Lagfæringa er getið í útgáfuskýringum. Fullar reglur eru í [öryggisstefnu Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Látið aldrei lykilorð eða aðgangslykil fylgja.
