---
title: "Model de securitate și confidențialitate"
description: "Ce păstrează Delistd, ce părăsește computerul dumneavoastră, cum sunt protejate parolele de e-mail și ce verificări se aplică răspunsurilor brokerilor, linkurilor și actualizărilor listei."
---

Aceasta este o traducere oferită pentru comoditate; versiunea în limba engleză este cea care face autoritate.

Delistd rulează pe propriul dumneavoastră computer. Această pagină explică ce păstrează, ce trimite și cum tratează datele în care nu poate avea încredere. Verificările descrise sunt în cod.

## Ce părăsește computerul dumneavoastră

- Cererile de ștergere pleacă din contul dumneavoastră de e-mail către brokeri. Delistd citește răspunsurile cu o autentificare în propria dumneavoastră căsuță poștală. Dacă activați copiile (dezactivate implicit), fiecare e-mail este trimis și la adresa dumneavoastră.
- Formularele de renunțare și linkurile de confirmare se deschid pe site-ul brokerului însuși.
- GitHub primește o cerere pentru lista publică de brokeri atunci când solicitați o actualizare. Nu se trimite niciun detaliu despre dumneavoastră. Dacă activați notificarea despre liste noi (dezactivată implicit), Delistd întreabă și o dată pe zi. Și un asistent AI conectat la Delistd poate face această interogare.
- Conturile Outlook.com se autentifică direct la Microsoft.
- Nimic nu ajunge la proiectul Delistd. Nu există cont, sincronizare sau telemetrie.

## Ce se păstrează

Profilul, setările și istoricul dumneavoastră sunt fișiere în `~/.delistd`. Fișierul de configurare poate fi citit doar de dumneavoastră. Parolele de e-mail sunt criptate cu o cheie legată de mașina și utilizatorul dumneavoastră, astfel încât un fișier copiat nu funcționează în altă parte. Puteți adăuga o frază de acces; după aceea parolele nu mai pot fi decriptate fără ea și nu există recuperare dacă o uitați. Bifările dumneavoastră din lista de verificare pentru ștergerea conturilor sunt păstrate în baza de date a istoricului și niciodată în fișierul de configurare.

## Interfața web

Ascultă doar pe localhost și nu are autentificare. Respinge cererile către alte nume de gazdă și cererile inițiate de alte site-uri. Dacă o rulați într-un container, publicați portul doar pe `127.0.0.1`.

## Răspunsurile nu sunt de încredere

- Un răspuns care sună a „gata” sau „nu avem date despre dumneavoastră” modifică starea unei cereri doar dacă serverul de e-mail destinatar a garantat pentru expeditor (un rezultat DMARC sau DKIM reușit) sau răspunsul citează mesajul trimis de dumneavoastră. Altfel este păstrat pentru a-l citi și marcat pentru verificare.
- O notificare de nelivrare fără o asemenea dovadă nu este folosită niciodată pentru a elimina automat adresa unui broker.
- Cu mai multe profiluri pe aceeași căsuță, un răspuns este arhivat la profilul al cărui mesaj îl citează.
- Linkurile de confirmare se deschid doar dacă folosesc `https`, indică domeniul brokerului expeditor și rămân pe el la fiecare redirecționare. Formularele se completează doar pe paginile `https` ale brokerului însuși.

## Lista brokerilor

Actualizările sunt semnate. Delistd refuză listele care nu sunt semnate cu cheia sa, iar această verificare nu poate fi dezactivată. Lista stabilește unde sunt trimise datele dumneavoastră. O actualizare este validată înainte să înlocuiască ceva, iar Delistd refuză o actualizare în care mai mult de 20 % dintre brokerii existenți și-au schimbat adresa de e-mail, linkul de renunțare sau site-ul (sau au fost adăugați ori eliminați), dacă nu transmiteți `--force`. După o actualizare a Delistd, lista încorporată în noua versiune are prioritate față de o descărcare mai veche, până când actualizați din nou.

## Limite de trimitere

Limita zilnică (450 implicit) se numără pentru întreaga căsuță: o împart profilurile care trimit din același cont, la fel și e-mailurile de ștergere a conturilor. Delistd se oprește după trei eșecuri de autentificare la rând.

Toate detaliile se găsesc în [documentația de securitate](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Pentru a raporta o problemă, deschideți un [issue pe GitHub](https://github.com/drumandbytes/delistd/issues) sau scrieți la {{< param supportEmail >}}.

## Raportarea unei vulnerabilități

Nu deschideți un issue public pentru o vulnerabilitate de securitate. Folosiți [raportarea privată a vulnerabilităților](https://github.com/drumandbytes/delistd/security/advisories/new) de pe GitHub sau scrieți la contact@drumandbytes.com. Primiți o confirmare de primire în 5 zile lucrătoare și o evaluare inițială în 10. Remedierile sunt menționate în notele de lansare. Politica completă se află în [politica de securitate Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Nu includeți niciodată o parolă sau un token.
