---
title: "Vprašanja in odgovori"
description: "Jasni odgovori o Delistdu: kaj počne, kaj potrebuje od vas, kam gredo vaši podatki, kaj pričakovati od posrednikov in kaj pripraviti za plačljivo sejo nastavitve."
---

## Osnove

### Kaj počne Delistd?

Posrednikom podatkov s svojega seznama pošilja zahteve za izbris podatkov, in sicer iz vašega e-poštnega računa, z besedilom, prilagojenim kraju, kjer živite (17. člen GDPR za EU, Združeno kraljestvo in EGP; CCPA za Kalifornijo). Prebere odgovore, jih razvrsti in vam pove, kateri od vas kaj zahtevajo. Vodi evidenco o tem, kaj je bilo poslano in kdaj.

### Ali je res brezplačen?

Da. Orodje, seznam posrednikov in dokumentacija so pod licenco MIT. [Plačljiva pomoč pri nastavitvi](/sl/support/) obstaja za tiste, ki tega ne želijo početi sami, in nič v orodju ni zadržano za stranke.

### Kam gredo moji podatki?

Vaši podatki ostanejo na vašem računalniku, dokler jih ne pošljete posredniku. Zahteve gredo iz vašega poštnega računa posrednikom. Nič ne gre projektu Delistd: brez računa, brez sinhronizacije, brez telemetrije. Podrobnosti so na [strani o zasebnosti](/sl/privacy/).

### Ali potrebujem tehnično znanje?

Ne. [Vodnik po korakih](/docs/) je napisan za ljudi, ki še nikoli niso uporabljali ukazne vrstice, in vzame približno 15 minut. Če raje imate ob sebi koga, glejte [plačljivo nastavitev](/sl/support/).

## Kaj potrebuje

### Kaj potrebujem?

Računalnik z macOS, Windows ali Linux (ni mobilna aplikacija), e-poštni naslov, s katerega boste pošiljali, ter svoje ime in po možnosti poštni naslov, ker posredniki z njima povežejo zahteve z zapisi.

### Zakaj geslo za aplikacijo in ne moje navadno geslo?

Geslo za aplikacijo je ločeno, 16-mestno geslo, ki ga vaš ponudnik ustvari za eno aplikacijo. Z njim je mogoče le pošiljati in brati pošto, izbrišete pa ga lahko kadar koli. Delistd nikoli ne dobi vašega pravega gesla. Tako delujejo Gmail, iCloud in Fastmail; Outlook.com, Hotmail in Live uporabljajo Microsoftovo prijavo; Proton Mail potrebuje aplikacijo Bridge.

### Ali naj uporabim svoj glavni e-poštni naslov?

Lahko, vendar vam namenski naslov za zahteve za izbris ohranja odgovore in morebitno novo nezaželeno pošto stran od glavnega nabiralnika. Priporočamo ga in ga na željo ustvarimo skupaj z vami na seji nastavitve.

### Nobenemu orodju ne želim dati dostopa do svoje e-pošte.

Potem uporabite možnost »pošljite sami«. Delistd pripravi vsako e-pošto, vi pa jo pošljete iz svoje poštne aplikacije in jo nato označite kot poslano. Je počasnejše, zato jih mnogi nekaj pošljejo ročno, ostale pa prepustijo Delistdu.

## Kaj pričakovati

### Ali bodo posredniki izbrisali vse?

Ne vsi in nihče ne more obljubiti, da bodo. Nekateri ukrepajo hitro, nekateri zahtevajo obrazec ali osebni dokument, nekateri nikoli ne odgovorijo. Delistd zabeleži, kaj je vsak odgovoril, in zahteve ponovno pošilja po urniku, ker posredniki ljudi znova uvrščajo. Če posrednik prezre rok, je poročilo o izvozu vaš dokaz za pritožbo pri organu za varstvo podatkov. Glejte [ko vas posrednik ignorira](/sl/guides/when-a-broker-ignores-you/).

### Koliko časa traja?

Po GDPR mora posrednik odgovoriti v enem mesecu, kar se lahko v zapletenih primerih podaljša. Kalifornijski zakon dovoljuje 45 dni. Odgovori prihajajo več tednov, zato računajte na ponovno pošiljanje.

### Ali Delistd najde, kje so moji podatki?

Ne. Zahteve pošilja posrednikom s svojega seznama, ki ustrezajo vaši državi in nastavitvam. Po spletu ne išče vaših podatkov in ne ve, kateri posredniki jih imajo. Mnogi bodo zato odgovorili, da nimajo ničesar, in vsak od njih je potem videl podatke v vašem pismu. Pred prvim pošiljanjem pokaže, za koliko podjetij gre, in vam omogoči, da izbor zožite. Ne more preveriti, ali je posrednik res kaj izbrisal, lahko le zabeleži njegov odgovor.

## Seznam in pisma

### Koliko posrednikov je na seznamu?

Več kot 1400. Ko je izbran celoten seznam, Delistd pošlje e-pošto več kot 800 od njih in doda povezave do obrazcev za odjavo za še več kot 200, ki jih izpolnite sami. Večina preostalih obravnava samo druge države ali pozna ljudi le po piškotku ali ID-ju naprave, zato zahteva z imenom ne najde ničesar. Manjši, ročno preverjen seznam z več kot 300 posredniki je na voljo z `send --list verified`. Vse prikazuje [imenik posrednikov](/sl/brokers/).

### Katero pismo se pošlje?

Tisto za vašo državo: pismo po GDPR za EU, EGP in Združeno kraljestvo, drugod pa predloga, ki jo izberete. Kalifornija in Kolorado imata svoji (CCPA in Colorado Privacy Act), vsaka od 20 držav z lokalnim zakonom o varstvu podatkov, od Brazilije, Mehike in Argentine do Japonske, Turčije, Saudove Arabije in Singapurja, pa dobi pismo po svojem zakonu. Glejte [pisma in organi](/templates/).

### Katere jezike podpira?

Vmesnik je na voljo v 35 jezikih. Pisma po GDPR se pošljejo v jeziku posrednika, kjer prevod obstaja (24 jezikov skupaj z angleščino), pritožbe pa so napisane v 24 jezikih. Glejte [jeziki](/languages/).

### Komu se pritožim, če me posrednik ignorira?

Svojemu organu za varstvo podatkov. Delistd jih po svetu navaja 61, `delistd export` in `delistd complaint` pa uporabita organ za vašo državo. Glejte [ko vas posrednik ignorira](/sl/guides/when-a-broker-ignores-you/).

### Ali lahko zaupam odgovoru, da so bili moji podatki izbrisani?

Le toliko, kolikor je mogoče preveriti pošiljatelja. Odgovor, ki trdi, da je izbris opravljen ali da »podatkov ne hranijo«, spremeni vaše stanje le, če je prejemni poštni strežnik jamčil za pošiljatelja ali če odgovor citira vaše sporočilo. Sicer ga Delistd shrani, označi, da ga preberete, in stanja ne spremeni. Prav tako ne more potrditi, da je posrednik res kaj izbrisal.

### Ali je število poslanih e-poštnih sporočil omejeno?

Da. Privzeto 450 v drsečih 24 urah, šteto za ves nabiralnik, zato si omejitev delita tudi dva profila, ki pošiljata z istega računa. Posredniki, ki so še v čakalnem obdobju, se preskočijo (31 dni, če niso odgovorili, 180, če so potrdili izbris ali nimajo podatkov), ponovni zagon `delistd send` pa nadaljuje tam, kjer se je ustavil.

### Zakaj je bila posodobitev seznama zavrnjena?

Posodobitev seznama posrednikov, v kateri je več kot 20 % vnosov spremenilo e-poštni naslov, povezavo za odjavo ali spletno mesto ali pa so bili dodani ali odstranjeni, se zavrne, ker seznam določa, kam se pošiljajo vaši osebni podatki. Če to pričakujete (šteje tudi velika upravičena posodobitev), zaženite `delistd update --force`; gumb v spletnem vmesniku posodobitve nikoli ne vsili.

## Računi, ki jih izbrišete sami

### Ali Delistd izbriše moj račun na Facebooku, Amazonu ali Spotifyju?

Ne. Te storitve ne sprejemajo e-pošte z zahtevo za izbris. [Kontrolni seznam računov](/accounts/) ima 1589 storitev s stranjo, na kateri izbrišete račun ali zahtevate izbris svojih podatkov, po kategorijah in državah. Vsako povezavo odprete sami.

### Ali lahko storitvi piše namesto mene?

Pri desetih storitvah, katerih lastna stran pravi, naj zahtevo pošljete po e-pošti, da, vendar le, če to vklopite (Nastavitve, Kontrolni seznam računov), le za račune, ki ste jih označili kot svoje, in šele ko osnutek preberete in pošljete. Naslov je določen s kontrolnim seznamom, storitev dobi največ eno e-poštno sporočilo na 25 dni, avtomatizacija pa jih nikoli ne pošilja. Odgovori se povežejo z računom in prikažejo tam.

### Kaj se zgodi s temi odgovori v mojem nabiralniku?

Izberete sami: premik v mapo Delistd (privzeto), oznaka »prebrano«, oznaka v Gmailu, pri čemer sporočilo ostane v nabiralniku, ali pa jih Delistd pusti pri miru.

## Varnost

### Ali je varno pustiti spletni vmesnik zagnan?

Posluša samo na localhostu in nima prijave, zato naj tako tudi ostane. Gesla za pošto so šifrirana s ključem, vezanim na vaš računalnik, in jih je mogoče dodatno zakleniti z geslom za dostop. [Stran o varnosti](/sl/security/) pojasni, kaj se shranjuje in kaj počne posamezno preverjanje.

## Plačljive seje nastavitve

### Kaj naj imam pripravljeno za sejo?

- Računalnik, na katerega lahko nameščate programsko opremo (macOS, Linux ali Windows).
- E-poštni račun, ki ga z veseljem namenite zahtevam za izbris, ali pa ga ustvarimo skupaj.
- Telefon, če vam ponudnik e-pošte ob prijavi pošlje kodo.
- Svoje ime in poštni naslov, ki naj ga uporabljajo posredniki.

Osebnega dokumenta ali tehničnega znanja ne potrebujete.

### Kaj vidite in kaj obdržite?

Med sejo lahko vidimo vaš zaslon. Nič se ne snema. Geslo za nabiralnik vtipkate sami na svojem računalniku, mi ga nikoli ne prejmemo in po seji ne obdržimo nobenega dostopa.

### Kako rezerviram, plačam in spremenim rezervacijo?

Dobite ponudbo s končno ceno, nato se po e-pošti dogovorimo za termin, vi pa plačate s kartico. Termini so ponujeni vsaj 24 ur vnaprej. Vse prej je mogoče le po dogovoru, za dodatnih 10 €. Sejo lahko brezplačno prestavite z 24-urnim obvestilom. Celotno besedilo je v [pogojih](/support/terms/).

### Ali ponujate gostovano različico?

Ne. Gostovana kopija bi pomenila, da hranimo poverilnice vašega nabiralnika in vaše osebne podatke, zato Delistd teče na vašem računalniku.

Česa na tej strani manjka ali bi radi povedali nekaj besed o tem, kako vam je Delistd služil? Uporabite [obrazec za povratne informacije na GitHubu](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) ali pa pišite na [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}), če GitHuba ne uporabljate.
