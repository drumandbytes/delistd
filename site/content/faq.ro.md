---
title: "Întrebări și răspunsuri"
description: "Răspunsuri clare despre Delistd: ce face, ce are nevoie de la dvs., unde ajung datele, la ce să vă așteptați de la brokeri și ce să pregătiți pentru o sesiune de configurare plătită."
---

## Noțiuni de bază

### Ce face Delistd?

Trimite cereri de ștergere a datelor către brokerii de date din lista sa, din propriul dvs. cont de e-mail, formulate în funcție de locul în care locuiți (articolul 17 din GDPR pentru UE, Regatul Unit și SEE; CCPA pentru California). Citește răspunsurile, le sortează și vă spune care dintre ele au nevoie de ceva din partea dvs. Păstrează o evidență a ceea ce a fost trimis și când.

### Este cu adevărat gratuit?

Da. Instrumentul, lista de brokeri și documentația au licență MIT. [Ajutorul plătit la configurare](/ro/support/) există pentru cei care preferă să nu o facă singuri, iar nimic din instrument nu este rezervat clienților.

### Unde ajung datele mele?

Datele dvs. rămân pe computerul dvs. până când le trimiteți unui broker. rămân pe computerul dvs. Cererile pleacă din contul dvs. de e-mail către brokeri. Nimic nu ajunge la proiectul Delistd: fără cont, fără sincronizare, fără telemetrie. [Pagina de confidențialitate](/ro/privacy/) conține detaliile.

### Trebuie să fiu specialist în informatică?

Nu. [Ghidul pas cu pas](/docs/) este scris pentru persoane care nu au folosit niciodată linia de comandă și durează în jur de 15 minute. Dacă preferați să aveți pe cineva alături, vedeți [configurarea plătită](/ro/support/).

## De ce are nevoie

### De ce am nevoie?

De un computer cu macOS, Windows sau Linux (nu este o aplicație pentru telefon), de o adresă de e-mail de la care să trimiteți și de numele dvs. și, de preferat, adresa poștală, pentru că brokerii potrivesc cererile cu înregistrările folosind aceste date.

### De ce o parolă de aplicație și nu parola mea obișnuită?

O parolă de aplicație este o parolă separată, de 16 caractere, pe care furnizorul dvs. o creează pentru o singură aplicație. Poate doar să trimită și să citească mesaje, iar o puteți șterge oricând. Parola dvs. reală nu este dată niciodată către Delistd. Gmail, iCloud și Fastmail funcționează așa; Outlook.com, Hotmail și Live folosesc o autentificare Microsoft; Proton Mail necesită aplicația sa Bridge.

### Ar trebui să folosesc adresa mea de e-mail principală?

Puteți, dar o adresă dedicată cererilor de ștergere ține răspunsurile și eventualul spam nou departe de căsuța dvs. principală. Vă recomandăm una și o creăm împreună cu dvs. într-o sesiune de configurare, dacă doriți.

### Nu vreau să dau niciunui instrument acces la e-mailul meu.

Atunci folosiți opțiunea „trimiteți-le singur”. Delistd pregătește fiecare e-mail, iar dvs. îl trimiteți din propria aplicație de e-mail, apoi îl marcați ca trimis. Este mai lent, motiv pentru care mulți oameni trimit câteva manual și lasă restul în seama Delistd.

## La ce să vă așteptați

### Vor șterge brokerii totul?

Nu toți și nimeni nu poate promite că o vor face. Unii acționează repede, unii cer un formular sau o copie după un act de identitate, unii nu răspund niciodată. Delistd înregistrează ce a răspuns fiecare și retrimite cererile periodic, pentru că brokerii înscriu persoanele din nou. Dacă un broker ignoră termenul, raportul exportat este dovada dvs. pentru o plângere către autoritatea de protecție a datelor. Vedeți [când un broker vă ignoră](/ro/guides/when-a-broker-ignores-you/).

### Cât durează?

Conform GDPR, un broker trebuie să răspundă în termen de o lună, termen care poate fi prelungit în cazuri complexe. Legea din California permite 45 de zile. Răspunsurile vin de-a lungul unor săptămâni, așa că așteptați-vă să retrimiteți.

### Găsește Delistd unde se află datele mele?

Nu. Trimite cereri brokerilor din listă care corespund țării și setărilor dvs. Nu caută datele dvs. pe web și nu știe ce brokeri le dețin, așa că mulți vor răspunde că nu au nimic, iar fiecare dintre ei va fi văzut datele din scrisoarea dvs. Înainte de prima trimitere arată câte companii sunt și vă permite să restrângeți selecția. Nu poate verifica dacă un broker a șters cu adevărat ceva, ci doar consemnează răspunsul lui.

## Lista și scrisorile

### Câți brokeri sunt în listă?

Peste 1.400. Cu toată lista selectată, Delistd trimite e-mail către peste 750 dintre ei și oferă linkuri către formularele de renunțare pentru alți peste 200, pe care le completați dvs. Majoritatea celorlalți se ocupă doar de alte țări sau cunosc persoanele doar după un cookie sau ID-ul dispozitivului, așa că o cerere cu numele nu găsește nimic. O listă mai mică, verificată manual, de peste 300 de brokeri este disponibilă prin `send --list verified`. [Directorul de brokeri](/ro/brokers/) îi arată pe toți.

### Ce scrisoare se trimite?

Cea pentru țara dvs.: scrisoarea GDPR pentru UE, SEE și Regatul Unit, iar în rest șablonul ales de dvs. California și Colorado au scrisori proprii (CCPA și Colorado Privacy Act), iar fiecare dintre cele 20 de țări cu o lege locală privind protecția datelor, de la Brazilia, Mexic și Argentina până la Japonia, Turcia, Arabia Saudită și Singapore, primește o scrisoare redactată conform propriei legi. Vedeți [scrisori și autorități](/templates/).

### Ce limbi sunt acceptate?

Interfața este disponibilă în 35 de limbi. Scrisorile GDPR pleacă în limba brokerului acolo unde există o traducere (24 de limbi, inclusiv engleza), iar scrisorile de plângere sunt redactate în 24. Vedeți [limbi](/languages/).

### Cui mă plâng dacă un broker mă ignoră?

Autorității dvs. de protecție a datelor. Delistd listează 61 din întreaga lume, iar `delistd export` și `delistd complaint` o folosesc pe cea din țara dvs. Vedeți [când un broker vă ignoră](/ro/guides/when-a-broker-ignores-you/).

### Pot avea încredere într-un răspuns care spune că datele mele au fost șterse?

Doar în măsura în care expeditorul poate fi verificat. Un răspuns care anunță reușita sau „nu deținem date” schimbă starea cererii numai dacă serverul de e-mail care l-a primit a garantat pentru expeditor sau dacă răspunsul citează mesajul dvs. Altfel, Delistd îl păstrează, îl marchează ca să îl citiți și lasă starea neschimbată. De asemenea, nu poate confirma că un broker a șters cu adevărat ceva.

### Există o limită a numărului de e-mailuri trimise?

Da. Implicit, 450 într-o fereastră mobilă de 24 de ore, numărate pentru întreaga căsuță poștală, astfel că două profiluri care trimit din același cont o împart. Brokerii aflați încă în perioada de așteptare sunt omiși (31 de zile dacă nu au răspuns, 180 dacă au confirmat ștergerea sau nu dețin date), iar o nouă rulare a `delistd send` continuă de unde s-a oprit.

### De ce a fost refuzată o actualizare a listei?

O actualizare a listei de brokeri în care peste 20 % dintre intrări și-au schimbat adresa de e-mail, linkul de renunțare sau site-ul, ori au fost adăugate sau eliminate, este refuzată, deoarece lista stabilește unde sunt trimise datele dvs. personale. Dacă vă așteptați la aceasta (o actualizare legitimă de mari dimensiuni intră aici), rulați `delistd update --force`; butonul din interfața web nu forțează niciodată.

## Conturi pe care le ștergeți dvs.

### Îmi șterge Delistd contul de Facebook, Amazon sau Spotify?

Nu. Aceste servicii nu acceptă e-mailuri de ștergere. [Lista pentru ștergerea conturilor](/accounts/) cuprinde 1.589 de servicii, cu pagina pe care vă ștergeți contul sau cereți ștergerea datelor, pe categorii și țări. Fiecare link îl deschideți dvs.

### Poate trimite un e-mail unui serviciu în locul meu?

Pentru zece servicii a căror pagină spune să trimiteți cererea prin e-mail, da, dar numai dacă activați opțiunea (Setări, Lista de conturi), numai pentru conturile pe care le-ați marcat ca fiind ale dvs. și numai după ce citiți și trimiteți ciorna. Adresa este fixată din listă, un serviciu primește cel mult un e-mail la 25 de zile, iar automatizarea nu le trimite niciodată. Răspunsurile sunt asociate contului și afișate acolo.

### Ce se întâmplă cu acele răspunsuri în căsuța mea?

Alegeți dvs.: sunt mutate în dosarul Delistd (implicit), marcate ca citite, etichetate în Gmail și lăsate în inbox sau lăsate neatinse.

## Securitate

### Este sigur să las interfața web pornită?

Ascultă doar pe localhost și nu are autentificare, așa că păstrați-o astfel. Parolele de e-mail sunt criptate cu o cheie legată de computerul dvs. și pot fi blocate cu o frază de acces. [Pagina de securitate](/ro/security/) explică ce se stochează și ce face fiecare verificare.

## Sesiuni de configurare plătite

### Ce trebuie să am pregătit pentru o sesiune?

- Un computer pe care puteți instala programe (macOS, Linux sau Windows).
- Un cont de e-mail pe care sunteți dispus să îl dedicați cererilor de ștergere sau pe care îl creăm împreună.
- Telefonul dvs., dacă furnizorul de e-mail trimite un cod la autentificare.
- Numele dvs. și adresa poștală pe care doriți să o folosească brokerii.

Nu aveți nevoie de un act de identitate și nici de cunoștințe tehnice.

### Ce vedeți și ce păstrați?

În timpul sesiunii vă putem vedea ecranul. Nu se înregistrează nimic. Parola căsuței poștale o tastați dvs. înșivă, pe propriul computer, iar noi nu o primim și nu păstrăm niciun acces după aceea.

### Cum rezerv, plătesc și modific o rezervare?

Primiți o ofertă cu prețul final, apoi stabilim un interval prin e-mail, iar dvs. plătiți cu cardul. Intervalele se oferă cu cel puțin 24 de ore în avans. Orice mai devreme se face doar prin înțelegere, contra unui supliment de 10 €. Puteți muta o sesiune gratuit, cu un preaviz de 24 de ore. Formularea completă se află în [termeni](/support/terms/).

### Oferiți o versiune găzduită?

Nu. O copie găzduită ar presupune păstrarea datelor de acces la căsuța dvs. poștală și a datelor dvs. personale, așa că rulează pe propriul dvs. computer.

Lipsește ceva de pe această pagină sau doriți să ne spuneți în câteva cuvinte cum a funcționat Delistd pentru dvs.? Folosiți [formularul de feedback de pe GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) sau scrieți la [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) dacă nu folosiți GitHub.
