---
title: "Plan de dezvoltare"
description: "La ce lucrează Delistd în continuare, ce se ia în calcul și ce a apărut deja. Teme, fără termene."
---

Aceasta este o listă de intenții fără termene, iar nimic din ea nu este o promisiune. Acoperă ce intenționează proiectul să facă și ce nu, în următorul an, aproximativ. Ce a apărut deja se găsește în [jurnalul de modificări](/changelog/). Ideile și voturile sunt binevenite în [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Urmează: versiunea 4.0

O versiune majoră, deoarece ambele puncte de mai jos devin parte din [contractul de stabilitate](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Lista de brokeri ca lansare de date.** Astăzi lista este un fișier YAML descărcat din ramura principală. Planul:

- Lista de brokeri, lista pentru ștergerea conturilor și lista autorităților de protecție a datelor vor fi publicate ca lansări datate, versionate și semnate. YAML rămâne sursa pe care o editează contribuitorii; CI o compilează într-un pachet compact.
- Actualizarea devine „descarcă noua lansare”, cu o notă despre ce s-a schimbat, și nu mai cere o nouă versiune a aplicației.
- O notificare opțională că a apărut o listă nouă. Este dezactivată implicit și întreabă o singură dată. Activarea înseamnă că aplicația descarcă un fișier mic cel mult o dată pe zi, iar [pagina de confidențialitate](/ro/privacy/) va spune asta. Fără ea, nu se contactează nimic decât dacă apăsați butonul de actualizare.

**Serverul MCP nu mai este experimental.** `delistd mcp` devine stabil după ce este blocat de un test și a rezistat unei versiuni: un test de suprafață și un test de portabilitate a schemelor fixează numele instrumentelor, argumentele și schemele, iar un job CI îl verifică cu un al doilea client. Până atunci rămâne în afara contractului.

## Nu este planificat

- **O versiune găzduită.** Nu există cont, sincronizare sau telemetrie, iar proiectul nu primește niciodată datele dvs. Un serviciu care v-ar păstra datele ar încălca acest principiu, așa că Delistd rămâne ceva ce rulați dvs. înșivă.
- **Orice contactează proiectul de la sine.** Singura verificare opțională spre exterior din planul de dezvoltare este notificarea despre lista de brokeri de mai sus, și este dezactivată implicit.

## În analiză

- **Un sistem de design.** Un set documentat de componente și tokenuri, o pagină de ghid de stil care le arată pe fiecare în toate stările și o verificare de accesibilitate în CI. Interfața are deja piesele; asta le-ar scrie și le-ar ține coerente.
- **Preferințe de interfață.** Mai multe alegeri despre cum arată și se comportă interfața. Care anume, rămâne de stabilit; spuneți-ne în Discussions.
- **Mac App Store, iPhone și iPad.** În explorare. O aplicație Mac în sandbox în jurul interfeței web ar putea limita automatizarea browserului și rulările programate. iPhone și iPad sunt mai grele: iOS nu lasă o aplicație să ruleze în fundal așa cum Delistd vă urmărește căsuța, deci ar fi altă aplicație, nu un port. Deocamdată este cercetare. Mai întâi vin descărcările semnate și notarizate în afara magazinului; magazinul în sine rămâne cercetare.

## Apărut recent

- Scrisori pentru Regatul Unit și Hong Kong, astfel încât fiecare dintre cele 19 țări cu o lege locală de protecție a datelor primește o scrisoare pentru propria lege (3.7).
- O scrisoare de revenire când un broker nu a răspuns până la termen, inclusiv o versiune turcă pentru KVKK, și o opțiune de a trimite doar numele, e-mailul și țara dumneavoastră.
- Răspunsurile de la un alt domeniu sau de la un subdomeniu al brokerului însuși sunt asociate cererii potrivite. Răspunsurile care nu se potrivesc cu nimic sunt listate, ca să puteți atașa unul manual unui broker, în aplicație și prin MCP.
- Mai mulți brokeri britanici, încă trei autorități (Indonezia, Taiwan, Hong Kong) și avertismente despre plângeri, cum sunt regulile turcești și japoneze de depunere, în limba dumneavoastră.
- O verificare a aspectului în CI care încarcă site-ul și aplicația în toate cele 35 de limbi și eșuează la text tăiat sau care depășește marginea.
- Răspunsurile care cer un ID publicitar mobil sunt semnalate, iar dvs. puteți răspunde fără să îl trimiteți altcuiva (3.5).
- Lista pentru ștergerea conturilor, cu un link către pagina de ștergere a fiecărui serviciu.
- O [demonstrație interactivă](/try/ro/) cu date fictive, în 35 de limbi.
