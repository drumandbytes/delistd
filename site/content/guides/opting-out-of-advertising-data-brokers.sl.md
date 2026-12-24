---
title: "Odjava pri oglaševalskih posrednikih podatkov"
description: "Dolgi rep oglaševalskih posrednikov in posrednikov za dopolnjevanje podatkov, ki kupujejo in prodajajo ID-je vaših naprav in kontaktne podatke, ter zakaj ena dobro napisana e-pošta zadošča za večino."
---

Večina podjetij v [imeniku posrednikov](/sl/brokers/) niso spletna mesta za iskanje
oseb, temveč **oglaševalski posredniki in posredniki za dopolnjevanje podatkov**:
kupujejo, obogatijo in preprodajajo tržne profile (interese, nakupne namene,
približno lokacijo, značilnosti gospodinjstva) oglaševalcem in drugim podjetjem
za podatke.

Redko imajo lično stran »odstranite me«. A veljajo isti zakoni in ista e-pošta
deluje pri skoraj vseh.

## Pristop

Vsakemu pošljite zahtevo za izbris po GDPR (EU/EGP) ali zahtevo za izbris po
CCPA (Kalifornija). Delistd to opravi množično: za to je namenjen ukaz
`delistd send`, lahko pa jih pošljete tudi ročno z `delistd draft` /
`delistd send --manual`.

Pri posredniku, za katerega Delistd nima delujočega e-poštnega naslova, na
spletni strani podjetja poiščite stran o zasebnosti ali »vaše izbire glede
zasebnosti«; oglaševalska podjetja, ki jih zajemajo zakoni ameriških zveznih držav, jo
imajo vse pogosteje.

## Kaj pričakovati

- Mnogi sploh ne bodo odgovorili, a so kljub temu dolžni ukrepati.
- Nekateri bodo rekli, da vas »ne prepoznajo«, ker delujejo na podlagi
  piškotkov ali ID-jev naprav, ne vašega imena. Če nimate njihovih
  sledilnih identifikatorjev (npr. ker blokirate piškotke tretjih strani), pod
  vašim imenom morda res ni ničesar povezanega, a jih zahteva vseeno prisili,
  da preverijo.
- Nekateri vas bodo prosili, da uporabite določen obrazec. Uporabite ga.

## Identifikatorji naprav in oglaševanja {#device-ids}

Nekatera oglaševalska podjetja Vaš telefon, televizor ali brskalnik poznajo predvsem po identifikacijski številki. Ne navajajo, da hranijo Vaše ime ali e-poštni naslov, zato jim Delistd ne pošilja sporočil. Ukrepati morate z same naprave, v tem vrstnem redu.

1. Za izbris podatkov najprej na zadevni napravi ali v brskalniku odprite spodnjo povezavo podjetja. Obrazec tam prebere identifikator ali Vas prosi, da vpišete oglaševalski ID.
2. Nato preprečite nadaljnje sledenje. iPhone: Nastavitve → Zasebnost in varnost → Sledenje, izklopite »Dovoli aplikacijam, da zahtevajo sledenje«. Android: Nastavitve → Zasebnost → Oglasi, izbrišite oglaševalski ID.
3. Na pametnem televizorju izklopite prilagajanje oglasov in podatke o gledanju. V brskalniku blokirajte piškotke tretjih oseb in izbrišite obstoječe.

Če najprej izbrišete ID ali piškotke, podjetje morda starih podatkov ne bo več našlo. Nekatera podjetja ponujajo le odjavo, ne izbrisa.

### Podjetja

{{< device-id-vendors >}}
