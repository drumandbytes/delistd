---
title: "Când un broker vă ignoră"
description: "Când un broker de date vă ignoră cererea: termene, dovezile de păstrat și cum depuneți o plângere la o autoritate de supraveghere, cu ce să vă așteptați."
---

Majoritatea brokerilor se conformează odată ce o cerere ajunge la ei: cererea în sine și răspunderea pe care o creează fac treaba. Unii nu o fac, iar aceasta este calea de escaladare.

## 1. Cunoașteți termenul

- GDPR (UE/SEE): o lună de la data la care operatorul a primit cererea.
  Prelungibil cu până la două luni suplimentare numai dacă v-au informat despre
  aceasta, cu motive, în prima lună.
- UK GDPR: același, o lună, prelungibilă cu două.
- CCPA (California): 45 de zile, prelungibile o singură dată până la un total
  de 90, cu notificare.
- Alte legi ale statelor americane: de regulă 45 de zile (unele 30), adesea cu
  o prelungire.

Un mesaj automat de tipul „am primit e-mailul dvs.” nu este un răspuns. Termenul este depășit
atunci când perioada trece fără un răspuns pe fond, fără o confirmare a ștergerii
și fără un refuz motivat.

## 2. Păstrați dovezile

Rulați `delistd export`. Produce un singur document pentru fiecare broker: ce a
fost trimis și când, o copie a cererii, fiecare răspuns și data lui, etapa
curentă din flux și o listă explicită a operatorilor care au **depășit termenul
fără un răspuns pe fond**. Termenul curge de la prima trimitere de după ultimul
răspuns pe fond al brokerului; retrimiterile automate nu îl repornesc.
`--format html` se tipărește curat în PDF, pentru a fi atașat la o plângere.

O plângere este mai puternică dacă puteți arăta:

- cererea inițială (data, destinatarul, textul complet);
- dovada că a fost livrată (un mesaj fără respingere sau un răspuns care o
  citează);
- orice confirmare sau răspuns parțial, cu date;
- data la care a expirat termenul;
- în cazul unui refuz: motivul indicat de ei, pentru a putea spune de ce nu
  se susține.

`delistd export` adună toate acestea, mai puțin chitanța brută de livrare de la
furnizorul dvs. de e-mail; păstrați-o și pe aceasta.

## 3. Alegeți autoritatea de supraveghere potrivită

Conform articolului 77 din GDPR, puteți depune o plângere la autoritatea de
protecție a datelor din țara UE/SEE în care locuiți, în care lucrați sau în care
a avut loc încălcarea, la alegerea dvs. [Pagina autorităților](/ro/authorities/)
le listează pe toate; `delistd export` o indică și pe cea din țara dvs.

- Brokeri transfrontalieri: depuneți totuși plângerea la autoritatea dvs.
  *locală*. Pentru o companie care activează în mai multe țări UE, acea
  autoritate cooperează cu autoritatea „principală” a brokerului prin mecanismul
  ghișeului unic; nu trebuie să aflați dvs. care este aceasta și nici să
  depuneți plângerea în străinătate.
- Germania: pentru o plângere împotriva unei companii private, adresați-vă
  autorității de supraveghere din propriul dvs. land, nu BfDI federal. Site-ul
  BfDI trimite la lista celor 16 autorități ale landurilor.
- Regatul Unit: depuneți plângerea la ICO, la
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Depuneți plângerea

Fiecare autoritate primește plângeri gratuit, cele mai multe printr-un formular
online. Includeți:

- datele dvs. de identificare și de contact;
- numele brokerului și (dacă îl știți) adresa lui;
- ce ați cerut și când și că v-ați bazat pe articolul 17;
- ce a făcut sau nu a făcut brokerul, cu date;
- PDF-ul `delistd export` și evidențele dvs. de e-mail ca anexe;
- ce doriți: ca autoritatea să dispună ștergerea datelor dvs. și să vi se confirme.

Nu aveți nevoie de avocat și nu trebuie să fi suferit un prejudiciu anume.

## 5. La ce să vă așteptați

- Autoritatea trebuie să vă informeze despre stadiul cauzei în termen de trei
  luni, iar dacă tace sau respinge cazul fără motiv întemeiat, o puteți contesta
  în instanță (articolul 78).
- Rezultatele variază de la o scrisoare către broker (adesea suficientă în sine),
  la un ordin obligatoriu de ștergere, până la o amendă.
- Cele mai multe autorități sunt lente; cazurile pot dura de la unul la mai mulți
  ani. Dar o plângere deschisă este în sine o presiune asupra companiei, iar
  mulți brokeri rezolvă cererea individuală imediat ce autoritatea îi contactează.

## 6. Despăgubiri

Articolul 82 din GDPR dă dreptul la despăgubiri pentru prejudiciul material *sau*
moral (inclusiv suferința) cauzat de o încălcare. Acțiunile se depun la
instanțele civile obișnuite din țara dvs., adesea pe o procedură pentru cereri de
valoare redusă. Sumele acordate pentru o singură cerere de ștergere ignorată sunt
modeste, dar opțiunea există.

## 7. noyb și căile colective

[noyb.eu](https://noyb.eu) publică șabloane de plângere gata de utilizat și
uneori preia direct cazuri strategice. Unele țări permit și organizațiilor de
consumatori sau de protecție a vieții private să introducă acțiuni
reprezentative conform articolului 80.

## 8. Statele Unite

- California: raportați o companie care nu răspunde la California Privacy
  Protection Agency (CPPA) sau la procurorul general al statului.
- Alte state: plângerile se depun la biroul procurorului general al statului;
  în general nu există un drept de acțiune privată pentru neîndeplinirea unei
  cereri de ștergere.
- California DELETE Act: rezidenții pot trimite o singură cerere de ștergere
  către fiecare broker de date înregistrat prin platforma DROP a statului
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Brokerii au trebuit să
  proceseze cererile începând cu 1 august 2026 și au 45 de zile să șteargă după
  potrivire. Folosiți-o mai întâi, apoi urmăriți individual brokerii care vă
  ignoră.

---

*Nimic din toate acestea nu constituie consultanță juridică. Sunteți responsabil
pentru ceea ce înaintați oricărei autorități.*
