---
title: "Model varnosti in zasebnosti"
description: "Kaj Delistd shranjuje, kaj zapusti vaš računalnik, kako so zaščitena e-poštna gesla in katera preverjanja veljajo za odgovore posrednikov, povezave in posodobitve seznama."
---

*To je prevod za udobje; merodajna je angleška različica.*

Delistd teče na vašem računalniku. Ta stran opisuje, kaj hrani, kaj pošilja in kako ravna z vnosi, ki jim ne more zaupati. Opisana preverjanja so v kodi.

## Kaj zapusti vaš računalnik

- Zahteve za izbris odhajajo z vašega e-poštnega računa posrednikom. Delistd prebere odgovore s prijavo v vaš nabiralnik. Če vklopite kopije (privzeto izklopljene), gre vsako e-sporočilo tudi na vaš lastni naslov.
- Obrazci za odjavo in potrditvene povezave se odprejo na spletnem mestu samega posrednika.
- GitHub prejme zahtevo za javni seznam posrednikov, ko zahtevate posodobitev. Nobeni vaši podatki se ne pošljejo. Če vklopite obvestilo o novih seznamih (privzeto izklopljeno), Delistd vpraša tudi enkrat na dan. Poizvedbo lahko pošlje tudi pomočnik UI, povezan z Delistd.
- Računi Outlook.com se prijavijo neposredno pri Microsoftu.
- Projektu Delistd se ne pošlje nič. Računa, sinhronizacije ali telemetrije ni.

## Kaj se shrani

Vaš profil, nastavitve in zgodovina so datoteke v `~/.delistd`. Konfiguracijska datoteka je berljiva samo za vas. E-poštna gesla so šifrirana s ključem, vezanim na vaš računalnik in uporabnika, zato kopirana datoteka drugje ne deluje. Dodate lahko geslo za dostop; nato gesel brez njega ni mogoče dešifrirati, če ga pozabite, pa obnovitve ni. Vaše oznake na kontrolnem seznamu za brisanje računov so shranjene v zgodovinski zbirki podatkov, nikoli v konfiguracijski datoteki.

## Spletni vmesnik

Posluša samo na localhostu in nima prijave. Zavrača zahteve za druga imena gostiteljev in zahteve, ki so jih sprožila druga spletna mesta. Če ga poganjate v vsebniku, objavite vrata samo na `127.0.0.1`.

## Odgovorom se ne zaupa

- Odgovor, ki se glasi kot »opravljeno« ali »o vas ne hranimo podatkov«, spremeni stanje zahteve le, če je prejemni poštni strežnik jamčil za pošiljatelja (uspešen rezultat DMARC ali DKIM) ali če odgovor citira sporočilo, ki ste ga poslali. Sicer se shrani, da ga preberete, in označi za pregled.
- Obvestilo o nedostavljenem sporočilu brez takega dokaza se nikoli ne uporabi za samodejno odstranitev naslova posrednika.
- Pri več profilih v istem nabiralniku se odgovor shrani pod profil, katerega sporočilo citira.
- Potrditvene povezave se odprejo le, če uporabljajo `https`, kažejo na domeno pošiljajočega posrednika in pri vsaki preusmeritvi ostanejo na njej. Obrazci se izpolnijo le na straneh `https` samega posrednika.

## Seznam posrednikov

Posodobitve so podpisane. Delistd zavrne sezname, ki niso podpisani z njegovim ključem, in tega preverjanja ni mogoče izklopiti. Seznam določa, kam se pošiljajo vaši podatki. Posodobitev se preveri, preden karkoli nadomesti, Delistd pa zavrne posodobitev, v kateri je več kot 20 % obstoječih posrednikov spremenilo e-poštni naslov, povezavo za odjavo ali spletno mesto (ali so bili dodani ali odstranjeni), razen če podate `--force`. Po nadgradnji Delistda ima seznam, vgrajen v novo različico, prednost pred starejšim prenosom, dokler znova ne posodobite.

## Omejitve pošiljanja

Dnevna omejitev (privzeto 450) se šteje za ves nabiralnik: delijo jo profili, ki pošiljajo z istega računa, in tudi e-pošta o brisanju računov. Delistd se ustavi po treh zaporednih neuspelih overitvah.

Vse podrobnosti so v [varnostni dokumentaciji](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Za prijavo težave odprite [issue na GitHubu](https://github.com/drumandbytes/delistd/issues) ali pišite na {{< param supportEmail >}}.

## Prijava ranljivosti

Za varnostno ranljivost ne odpirajte javnega issuea. Uporabite [zasebno prijavo ranljivosti](https://github.com/drumandbytes/delistd/security/advisories/new) na GitHubu ali pišite na contact@drumandbytes.com. Potrdilo o prejemu dobite v 5 delovnih dneh, prvo oceno pa v 10. Popravki so navedeni v opombah ob izdaji. Celoten pravilnik je v [varnostni politiki Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Nikoli ne priložite gesla ali žetona.
