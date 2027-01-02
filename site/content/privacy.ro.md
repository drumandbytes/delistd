---
title: "Confidențialitate"
description: "Ce colectează acest site (numărători agregate de vizite, fără cookie-uri), ce nu colectează instrumentul Delistd de pe computerul dvs. (nimic despre utilizarea dvs. nu ajunge la noi) și ce păstrează Drumandbytes OÜ atunci când cereți ajutor plătit la configurare."
---

Aceasta este o traducere oferită pentru comoditate; versiunea în limba engleză este cea care face autoritate.

Sub acest nume se află trei lucruri diferite, cu răspunsuri foarte diferite: instrumentul și acest site, care colectează aproape nimic, și serviciul opțional de configurare plătită, care păstrează într-adevăr unele dintre datele dvs.

## Instrumentul

Delistd rulează pe propriul dvs. computer. Profilul dvs., brokerii pe care i-ați contactat și
fiecare răspuns primit rămân într-o bază de date locală pe acel computer. Cererile
de ștergere pleacă direct din contul dvs. de e-mail către broker.

Nimic nu ne este trimis nouă. Nu există cont, sincronizare, telemetrie și niciun
server de-al nostru pe traseu. Nu v-am putea spune câte persoane folosesc Delistd
sau cărui broker i-au scris, pentru că nu primim niciodată nimic din toate
acestea.

Aceasta decurge din modul în care este construit instrumentul și o puteți
verifica în codul sursă.

### Ce părăsește computerul dumneavoastră

Acestea sunt singurele conexiuni pe care le face Delistd. Fiecare este vizibilă în codul sursă.

| Către | Ce primește | Când |
| --- | --- | --- |
| Furnizorul dumneavoastră de e-mail | Cererile de ștergere pe care le trimiteți (SMTP) și o autentificare pentru citirea răspunsurilor (IMAP). Dacă activați copiile (dezactivate implicit), fiecare e-mail este trimis și la adresa dumneavoastră | Când trimiteți sau căutați răspunsuri |
| Brokerii de date | Cererea în sine: numele dumneavoastră și datele introduse, prin e-mail din propria căsuță poștală. Formularele de renunțare și linkurile de confirmare se deschid pe site-ul brokerului | Când trimiteți, completați un formular sau confirmați un link |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | O descărcare a listei publice de brokeri. Niciun detaliu despre dumneavoastră; cererea menționează doar `delistd-update-brokers` | Doar când rulați `delistd update` sau apăsați butonul din Setări. Dacă activați notificarea despre liste noi (dezactivată implicit), Delistd întreabă și o dată pe zi. Și un asistent AI conectat la Delistd poate face această interogare. |
| Microsoft | Autentificarea, pentru conturile Outlook.com, Hotmail și Live | La autentificare și când tokenul este reînnoit |
| Asistentul dumneavoastră AI | Ceea ce returnează instrumentele, dacă rulați `delistd mcp` și aprobați un lot | Doar cât timp rulează `delistd mcp` |

Nimic altceva nu este contactat. Delistd nu verifică versiuni noi, nu încarcă fonturi sau scripturi de pe alte site-uri și nu trimite rapoarte de eroare. [Modelul de securitate și confidențialitate](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) arată unde este impus în cod fiecare dintre aceste puncte.

### Autentificarea la Outlook.com

Microsoft acceptă doar OAuth pentru conturile Outlook.com, Hotmail și Live. Dacă folosiți această autentificare, aprobați Delistd chiar pe pagina Microsoft, iar computerul dvs. comunică direct cu Microsoft. Autentificarea (un token de reîmprospătare) este stocată pe computerul dvs., criptată ca o parolă, și folosită doar pentru a trimite cererile și a citi răspunsurile. Drumandbytes a înregistrat aplicația „Delistd” la Microsoft, dar nu primește tokenuri, nici mesaje, nici o listă cu cine s-a autentificat. Microsoft, în calitate de furnizor al contului dvs., prelucrează autentificarea conform propriilor termeni de confidențialitate. Microsoft afișează aplicația în pagina sa de aprobare ca provenind de la un editor verificat (Drumandbytes OÜ). Puteți revoca Delistd oricând din permisiunile aplicațiilor din contul dvs. Microsoft.

## Acest site

Site-ul este alcătuit din pagini statice servite de Cloudflare Pages. Cloudflare se
află în fața lui și păstrează două tipuri de numărători agregate:

- Vizualizări de pagini (Cloudflare Web Analytics): ce pagini sunt vizitate,
  aproximativ de câte ori, și site-urile de proveniență.
- Trimiteri: ce site sau link a generat o vizită: numele site-ului de
  proveniență (sau o etichetă scurtă pe care o adăugăm propriilor linkuri) și
  calea paginii, fără șirul de interogare. Se păstrează trei luni.

Niciuna nu setează cookie-uri, nu folosește un identificator între site-uri și
nu stochează adresa dvs. IP. Nu avem nicio modalitate de a vă distinge în
cadrul lor, motiv pentru care nu există nici un banner de cookie-uri prin care
să treceți.

O singură persoană împuternicită de operator este implicată în servirea acestei pagini către dvs.:

| Cine | Ce vede | De ce |
| --- | --- | --- |
| Cloudflare | Adresa dvs. IP și antetele cererii, ca orice server web | Servirea site-ului, numărători agregate de vizitatori |

## Configurare și suport plătite

Instrumentul și acest site nu vă văd niciodată datele de acces sau răspunsurile brokerilor. Dacă cereți o ofertă de la [Drumandbytes OÜ](/ro/support/) sau plătiți pentru ajutor la configurare, aceasta este o relație separată, iar Drumandbytes OÜ (Estonia, detalii mai jos) este operatorul datelor implicate.

Ce colectăm de la dvs.: numele și adresa de e-mail, ce ne spuneți despre configurarea dvs. (sistem de operare, țară, furnizor de e-mail), momentul ales și datele de facturare de pe o factură. Trebuie să ni le furnizați pentru ca să putem face oferta și să efectuăm lucrarea.

| Ce | De ce | Cât timp |
| --- | --- | --- |
| Nume, adresă de e-mail și ce ne-ați scris | Pentru a vă răspunde, a face o ofertă și a efectua lucrarea | Cât timp solicitarea sau lucrarea este deschisă; dacă nu deveniți client, se șterg |
| Corespondența cu clienții | Pentru a vă oferi suport și a rezolva eventuale reclamații | Până la trei ani după lucrare, apoi se șterge |
| Date de facturare de pe o factură | Pentru a vă factura și a ne respecta obligațiile contabile | Șapte ani, conform cerințelor Legii contabilității din Estonia |

Sesiunile de configurare în direct nu se înregistrează. În timpul unei sesiuni vă putem vedea ecranul, care poate afișa profilul dvs. sau răspunsurile brokerilor, dar nu păstrăm nimic din acestea. Parola căsuței poștale o tastați pe propriul computer; noi nu o primim niciodată, nu o notăm și nu păstrăm niciun acces la computerul dvs. după aceea.

Cine altcineva le prelucrează: Folosim câțiva furnizori pentru a opera acest serviciu, iar ei acționează conform instrucțiunilor noastre:

| Cine | Ce prelucrează | De ce |
| --- | --- | --- |
| Stripe | Datele dvs. de plată și factura | Încasarea plății, chitanțe și eventuale taxe |
| Furnizorul nostru de e-mail | Mesajele dvs. către noi și de la noi | Pentru a vă răspunde |

Unii dintre acești furnizori pot prelucra date în afara SEE. Atunci când o fac, se bazează pe garanții recunoscute de lege, precum o decizie de adecvare sau clauze contractuale standard. Nu vă vindem datele și nu le folosim în scop de marketing și nu luăm nicio decizie automatizată cu privire la dvs.

[Termenii pentru configurarea plătită](/support/terms/) acoperă restul.

## Temeiul juridic

Analiză agregată, fără cookie-uri, pe un site public: interes legitim,
articolul 6 alineatul (1) litera (f) din GDPR. Faptul de a ști aproximativ câte
persoane găsesc proiectul este proporțional și nu poate identifica pe nimeni.

Configurare și suport plătite: efectuarea demersurilor cerute de dvs. înainte de
încheierea unui contract și executarea acestuia (articolul 6 alineatul (1)
litera (b)) și păstrarea facturilor, deoarece legea o impune (articolul 6
alineatul (1) litera (c)).

## Drepturile dvs.

Nu deținem despre dvs. nicio dată personală provenită de pe acest site; nu se
stochează nimic în afara numărătorilor agregate și a ceea ce păstrează
persoanele împuternicite de mai sus în propriile jurnale. Deci nu avem nimic al dvs. de
exportat sau de șters.

Dacă ne-ați scris sau ați fost client, ne puteți cere să vă spunem ce deținem,
să le corectăm sau să le ștergem, să restrângem modul în care le folosim, să le
primiți într-un format utilizabil sau vă puteți opune utilizării lor. Ștergerea
nu se extinde asupra facturilor pe care trebuie să le păstrăm prin lege. Acolo
unde ne bazăm pe consimțământul dvs., îl puteți retrage oricând. Scrieți la
<privacy@drumandbytes.com> și vă răspundem în termen de o lună.

Dacă folosiți instrumentul, datele se află pe computerul dvs., sub controlul
dvs. Ștergeți baza de date și au dispărut.

## Cine este responsabil

Delistd este administrat de Drumandbytes OÜ (cod de registru 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estonia. Scrieți la <privacy@drumandbytes.com> despre orice se
află pe această pagină, inclusiv despre oricare dintre drepturile de mai sus.

Puteți semnala orice și public, ca
[issue pe GitHub](https://github.com/drumandbytes/delistd/issues/new).

Dacă considerați că am greșit, puteți depune o plângere la Inspectoratul
estonian pentru Protecția Datelor (Andmekaitse Inspektsioon, <https://www.aki.ee>)
sau, dacă vă aflați în altă parte din UE sau SEE, la autoritatea națională de
protecție a datelor; vedeți [Autoritățile de confidențialitate](/ro/authorities/).
