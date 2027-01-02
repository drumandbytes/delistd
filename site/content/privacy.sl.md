---
title: "Zasebnost"
description: "Kaj zbira ta spletna stran (brez piškotkov, zbirna štetja obiskov), česar orodje Delistd na vašem računalniku ne zbira (do nas ne pride nič o vaši uporabi) in kaj hrani Drumandbytes OÜ, ko zaprosite za plačljivo pomoč pri nastavitvi."
---

*To je prevod za udobje; merodajna je angleška različica.*

Pod tem imenom so tri različne stvari in imajo zelo različne odgovore: orodje in ta spletna stran, ki zbirata skoraj nič, ter neobvezna plačljiva storitev nastavitve, ki nekaj vaših podatkov hrani.

## Orodje

Delistd teče na vašem računalniku. Vaš profil, posredniki, ki ste jih kontaktirali,
in vsak prejeti odgovor ostanejo v lokalni zbirki podatkov na tem računalniku.
Zahteve za izbris gredo neposredno iz vašega poštnega računa posredniku.

Nam se ne pošlje nič. Ni računa, ni sinhronizacije, ni telemetrije in nobenega
našega strežnika na poti. Ne bi vam mogli povedati, koliko ljudi uporablja
Delistd ali katerim posrednikom so pisali, ker česa takega nikoli ne prejmemo.

To izhaja iz tega, kako je orodje zgrajeno, in to lahko preverite v izvorni kodi.

### Kaj zapusti vaš računalnik

To so edine povezave, ki jih vzpostavi Delistd. Vsaka je vidna v izvorni kodi.

| Kam | Kaj prejme | Kdaj |
| --- | --- | --- |
| Vaš ponudnik e-pošte | Zahteve za izbris, ki jih pošljete (SMTP), in prijava za branje odgovorov (IMAP). Če vklopite kopije (privzeto izklopljene), gre vsako e-sporočilo tudi na vaš lastni naslov | Ko pošljete ali iščete odgovore |
| Posredniki podatkov | Sama zahteva: vaše ime in podatki, ki ste jih vnesli, po e-pošti iz vašega nabiralnika. Obrazci za odjavo in potrditvene povezave se odprejo na spletnem mestu posrednika | Ko pošljete, izpolnite obrazec ali potrdite povezavo |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Prenos javnega seznama posrednikov. Nobeni vaši podatki; zahteva navaja samo `delistd-update-brokers` | Samo ko zaženete `delistd update` ali pritisnete gumb v Nastavitvah. Če vklopite obvestilo o novih seznamih (privzeto izklopljeno), Delistd vpraša tudi enkrat na dan. Poizvedbo lahko pošlje tudi pomočnik UI, povezan z Delistd. |
| Microsoft | Prijava za račune Outlook.com, Hotmail in Live | Ob prijavi in ko se žeton obnovi |
| Vaš pomočnik z umetno inteligenco | Kar vrnejo orodja, če zaženete `delistd mcp` in odobrite paket | Samo medtem ko teče `delistd mcp` |

Nič drugega se ne kontaktira. Delistd ne preverja novih različic, ne nalaga pisav ali skript z drugih mest in ne pošilja poročil o zrušitvah. [Model varnosti in zasebnosti](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) navaja, kje se vsaka od teh točk uveljavlja v kodi.

### Prijava v Outlook.com

Microsoft za račune Outlook.com, Hotmail in Live sprejema samo OAuth. Če
uporabite to prijavo, Delistd odobrite na Microsoftovi lastni strani in vaš
računalnik komunicira neposredno z Microsoftom. Prijava (osveževalni žeton) je
shranjena na vašem računalniku, šifrirana kot geslo, in se uporablja samo za
pošiljanje vaših zahtev in branje odgovorov. Drumandbytes je aplikacijo »Delistd«
pri Microsoftu registriral, vendar ne prejema žetonov, pošte ali seznama, kdo se
je prijavil. Microsoft kot ponudnik vašega računa prijavo obdeluje po lastnih
pogojih zasebnosti. Microsoft na svoji strani za odobritev aplikacijo prikaže kot aplikacijo preverjenega izdajatelja (Drumandbytes OÜ). Delistd lahko kadar koli prekličete v
dovoljenjih aplikacij svojega Microsoftovega računa.

## Ta spletna stran

Stran so statične strani, ki jih streže Cloudflare Pages. Cloudflare stoji pred
njo in vodi dve vrsti zbirnih štetij:

- Ogledi strani (Cloudflare Web Analytics): katere strani se obiskujejo,
  približno kolikokrat, in napotitelji.
- Napotitve: katero spletno mesto ali povezava je poslala obisk: ime
  napotitvenega mesta (ali kratka oznaka, ki jo dodamo svojim povezavam) in pot
  strani, brez poizvedbenega niza. Hrani se tri mesece.

Nobeno ne nastavlja piškotkov, ne uporablja medstranskega identifikatorja in
ne shranjuje vašega naslova IP. V njih vas ne moremo izpostaviti, zato tudi ni
pasice za piškotke, ki bi jo morali odkljukati.

Pri strežbi te strani sodeluje en obdelovalec:

| Kdo | Kaj vidi | Zakaj |
| --- | --- | --- |
| Cloudflare | Vaš naslov IP in glave zahteve, kot vsak spletni strežnik | Strežba strani, zbirna štetja obiskovalcev |

## Plačljiva nastavitev in podpora

Orodje in ta spletna stran nikoli ne vidita vaših poverilnic ali odgovorov posrednikov. Če od [Drumandbytes OÜ](/sl/support/) zaprosite za ponudbo ali plačate pomoč pri nastavitvi, gre za ločeno razmerje, Drumandbytes OÜ (Estonija, podrobnosti spodaj) pa je upravljavec podatkov, ki jih to zajema.

Kaj zbiramo od vas: vaše ime in e-poštni naslov, kar nam poveste o svoji nastavitvi (operacijski sistem, država, ponudnik pošte), izbran čas in podatke za obračun na računu. Te podatke nam morate dati, da vam lahko pripravimo ponudbo in opravimo delo.

| Kaj | Zakaj | Kako dolgo |
| --- | --- | --- |
| Ime, e-poštni naslov in kar ste nam napisali | Da vam odgovorimo, pripravimo ponudbo in opravimo delo | Dokler je povpraševanje ali delo odprto; če ne postanete stranka, nato izbrisano |
| Korespondenca s strankami | Da vam nudimo podporo in rešujemo morebitne zahtevke | Do tri leta po delu, nato izbrisano |
| Podatki za obračun na računu | Da vam izstavimo račun in izpolnimo računovodske obveznosti | Sedem let, kot zahteva estonski zakon o računovodstvu |

Seje nastavitve v živo se ne snemajo. Med sejo lahko vidimo vaš zaslon, ki lahko prikazuje vaš profil ali odgovore posrednikov, vendar od tega ne obdržimo ničesar. Geslo za nabiralnik vtipkate na svojem računalniku; mi ga nikoli ne prejmemo, ne zapišemo in po seji ne obdržimo nobenega dostopa do vašega stroja.

Kdo še ravna z njimi: Za izvajanje uporabljamo nekaj ponudnikov, ki delujejo po naših navodilih:

| Kdo | S čim ravna | Zakaj |
| --- | --- | --- |
| Stripe | Vaši plačilni podatki in račun | Sprejem plačila, potrdila in morebitni davek |
| Naš ponudnik e-pošte | Vaša sporočila k nam in od nas | Odgovarjanje vam |

Nekateri od teh ponudnikov lahko podatke obdelujejo zunaj EGP. Kjer to počnejo, se opirajo na zaščitne ukrepe, ki jih zakon priznava, na primer sklep o ustreznosti ali standardne pogodbene klavzule. Vaših podatkov ne prodajamo in jih ne uporabljamo za trženje, o vas pa ne sprejemamo avtomatiziranih odločitev.

Ostalo zajemajo [pogoji za plačljivo nastavitev](/support/terms/).

## Pravna podlaga

Zbirna analitika brez piškotkov na javni strani: zakoniti interes,
6. člen, odstavek 1, točka (f) GDPR. Vedeti, približno koliko ljudi najde
projekt, je sorazmerno in nikogar ne more identificirati.

Plačljiva nastavitev in podpora: izvedba korakov, ki jih zahtevate pred
sklenitvijo pogodbe, in izpolnjevanje pogodbe (6. člen, odstavek 1, točka (b)),
ter hramba računov, ker to zahteva zakon (6. člen, odstavek 1, točka (c)).

## Vaše pravice

O vas s te spletne strani ne hranimo nobenih osebnih podatkov; nič ni shranjeno
razen zbirnih štetij in tistega, kar zgoraj navedeni obdelovalci hranijo v
svojih dnevnikih. Zato ni ničesar vašega, kar bi lahko izvozili ali izbrisali.

Če ste nam pisali ali ste bili stranka, lahko vprašate, kaj hranimo, zahtevate
popravek ali izbris, zahtevate omejitev uporabe, prejmete podatke v uporabni
obliki ali ugovarjate naši uporabi. Izbris ne zajema računov, ki jih moramo
hraniti po zakonu. Kjer se opiramo na vaše soglasje, ga lahko kadar koli
prekličete. Pišite na <privacy@drumandbytes.com> in odgovorimo v enem mesecu.

Če uporabljate orodje, so podatki na vašem računalniku, pod vašim nadzorom.
Izbrišite zbirko podatkov in jih ni več.

## Kdo je odgovoren

Delistd vodi Drumandbytes OÜ (matična številka 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estonija. Za vse na tej strani, vključno z zgoraj navedenimi
pravicami, pišite na <privacy@drumandbytes.com>.

Vse lahko javno sprožite tudi kot
[GitHub issue](https://github.com/drumandbytes/delistd/issues/new).

Če menite, da smo se zmotili, se lahko pritožite estonskemu inšpektoratu za
varstvo podatkov (Andmekaitse Inspektsioon, <https://www.aki.ee>) ali, če ste
drugje v EU ali EGP, svojemu nacionalnemu organu za varstvo podatkov; glejte [Organi za varstvo zasebnosti](/sl/authorities/).
