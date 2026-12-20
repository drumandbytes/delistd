---
title: "Keď vás sprostredkovateľ ignoruje"
description: "Keď sprostredkovateľ údajov ignoruje vašu žiadosť: lehoty, dôkazy, ktoré treba uchovať, a ako podať sťažnosť dozornému orgánu, vrátane toho, čo môžete očakávať."
---

Väčšina sprostredkovateľov vyhovie, hneď ako žiadosť dorazí: prácu urobí samotná žiadosť a zodpovednosť, ktorú vytvára. Niektorí nie, a toto je postup eskalácie.

## 1. Poznajte lehotu

- GDPR (EÚ/EHP): jeden mesiac odo dňa, keď prevádzkovateľ žiadosť dostal.
  Predĺžiteľná najviac o ďalšie dva mesiace, len ak vás o tom s uvedením
  dôvodov informoval v rámci prvého mesiaca.
- UK GDPR: rovnako, jeden mesiac, predĺžiteľný o dva.
- CCPA (Kalifornia): 45 dní, jedenkrát predĺžiteľné na celkovo 90 s
  oznámením.
- Zákony ostatných amerických štátov: zvyčajne 45 dní (niekde 30), často s
  jedným predĺžením.

Automatické „dostali sme váš e-mail“ nie je odpoveď. Lehota je zmeškaná, keď
uplynie bez vecnej odpovede, bez potvrdenia vymazania a bez odôvodneného
odmietnutia.

## 2. Uchovajte dôkazy

Spustite `delistd export`. Vytvorí jeden dokument na sprostredkovateľa: čo sa
odoslalo a kedy, kópiu žiadosti, každú odpoveď a jej dátum, aktuálnu fázu
spracovania a výslovný zoznam prevádzkovateľov, ktorí sú **po lehote bez vecnej
odpovede**. Lehota plynie od prvého odoslania po poslednej vecnej odpovedi sprostredkovateľa; automatické opätovné odoslania ju nespúšťajú odznova. `--format html` sa dá čisto vytlačiť do PDF a priložiť k sťažnosti.

Sťažnosť je silnejšia, ak dokážete preukázať:

- pôvodnú žiadosť (dátum, adresáta, úplný text);
- dôkaz o doručení (správa, ktorá sa nevrátila, alebo odpoveď, ktorá ju cituje);
- každé potvrdenie alebo čiastočnú odpoveď s dátumami;
- dátum, kedy lehota uplynula;
- pri odmietnutí: uvedený dôvod, aby ste mohli vysvetliť, prečo neobstojí.

`delistd export` zostaví všetko okrem surového potvrdenia o doručení od vášho
poskytovateľa e-mailu; uchovajte aj to.

## 3. Vyberte správny dozorný orgán

Podľa článku 77 GDPR môžete podať sťažnosť orgánu na ochranu údajov krajiny
EÚ/EHP, kde bývate, kde pracujete alebo kde došlo k porušeniu, podľa vášho
výberu. [Stránka s úradmi](/sk/authorities/) ich uvádza všetky; `delistd export`
tiež uvedie úrad pre vašu krajinu.

- Cezhraniční sprostredkovatelia: stále podávate sťažnosť u svojho *miestneho*
  úradu. Pri spoločnosti pôsobiacej vo viacerých krajinách EÚ sa tento úrad
  koordinuje s „vedúcim“ úradom sprostredkovateľa v rámci mechanizmu
  jednotného kontaktného miesta; nemusíte zisťovať, ktorý to je, ani podávať
  sťažnosť v zahraničí.
- Nemecko: pri sťažnosti na súkromnú spoločnosť sa obráťte na dozorný orgán
  vlastnej spolkovej krajiny (Land), nie na federálny BfDI. Web BfDI odkazuje
  na zoznam 16 úradov spolkových krajín.
- Spojené kráľovstvo: sťažujte sa ICO na
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Podajte sťažnosť

Každý úrad prijíma sťažnosti bezplatne, väčšina cez online formulár. Uveďte:

- svoje identifikačné a kontaktné údaje;
- názov sprostredkovateľa a (ak ju poznáte) jeho adresu;
- čo ste žiadali a kedy a že ste sa odvolávali na článok 17;
- čo urobili alebo neurobili, s dátumami;
- PDF z `delistd export` a svoje e-mailové záznamy ako prílohy;
- čo chcete: príkaz, aby vaše údaje vymazali a potvrdili to.

Právnika nepotrebujete a nemusíte preukázať konkrétnu ujmu.

## 5. Čo očakávať

- Úrad vás musí do troch mesiacov informovať o pokroku a ak mlčí alebo prípad
  zamietne bez dobrého dôvodu, môžete ho napadnúť na súde (článok 78).
- Výsledky siahajú od listu sprostredkovateľovi (často samo osebe stačí) cez
  záväzný príkaz na vymazanie až po pokutu.
- Väčšina úradov je pomalá; prípady môžu trvať jeden až niekoľko rokov. Otvorená
  sťažnosť je však sama o sebe tlakom na spoločnosť a mnohí sprostredkovatelia
  individuálnu žiadosť vybavia hneď, ako úrad nadviaže kontakt.

## 6. Náhrada škody

Článok 82 GDPR dáva právo na náhradu škody za majetkovú *aj* nemajetkovú ujmu
(vrátane duševnej tiesne) spôsobenú porušením. Nároky sa uplatňujú cez bežné
občianske súdy vašej krajiny, často v zjednodušenom konaní. Sumy priznané za
jednu ignorovanú žiadosť o vymazanie sú skromné, no možnosť existuje.

## 7. noyb a kolektívne cesty

[noyb.eu](https://noyb.eu) zverejňuje hotové vzory sťažností a niekedy preberá
strategické prípady priamo. Niektoré krajiny tiež umožňujú spotrebiteľským
organizáciám alebo organizáciám na ochranu súkromia podávať zastupiteľské
žaloby podľa článku 80.

## 8. Spojené štáty

- Kalifornia: nereagujúceho podnikateľa nahláste kalifornskej Agentúre na
  ochranu súkromia (CPPA) alebo generálnemu prokurátorovi štátu.
- Ostatné štáty: sťažnosti idú na úrad generálneho prokurátora štátu; za
  nevymazanie údajov vo všeobecnosti neexistuje súkromné právo na žalobu.
- Kalifornský zákon DELETE Act: obyvatelia môžu poslať jednu žiadosť o
  vymazanie všetkým registrovaným sprostredkovateľom údajov cez štátnu platformu
  DROP ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Sprostredkovatelia
  musia žiadosti spracúvať od 1. augusta 2026 a po zhode majú na vymazanie 45
  dní. Použite ju ako prvú a potom naháňajte jednotlivých sprostredkovateľov,
  ktorí vás ignorujú.

---

*Nič z toho nie je právne poradenstvo. Za to, čo podáte ktorémukoľvek úradu,
zodpovedáte vy.*
