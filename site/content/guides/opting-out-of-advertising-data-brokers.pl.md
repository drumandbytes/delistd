---
title: "Rezygnacja z usług reklamowych brokerów danych"
description: "Długi ogon brokerów adtechu i uzupełniania danych, którzy kupują i sprzedają identyfikatory urządzeń oraz dane kontaktowe, i dlaczego jeden dobrze napisany e-mail wystarcza w większości przypadków."
---

Większość firm w [katalogu brokerów](/pl/brokers/) to nie wyszukiwarki osób, lecz
**brokerzy reklamowi i brokerzy uzupełniania danych**: kupują, wzbogacają
i odsprzedają profile marketingowe (zainteresowania, intencje zakupowe,
przybliżoną lokalizację, cechy gospodarstwa domowego) reklamodawcom i innym
firmom przetwarzającym dane.

Rzadko mają wygodną stronę „usuń mnie”. Obowiązują ich jednak te same przepisy,
a ten sam e-mail działa w przypadku niemal wszystkich.

## Sposób postępowania

Do każdego z nich należy wysłać wniosek o usunięcie danych na podstawie RODO (UE/EOG) lub
wniosek o usunięcie danych na podstawie CCPA (Kalifornia). Delistd robi to
hurtowo: do tego służy `delistd send`. Wnioski można też wysyłać ręcznie za
pomocą `delistd draft` / `delistd send --manual`.

Jeśli Delistd nie ma dla danego brokera działającego adresu e-mail, należy poszukać na
stronie firmy podstrony o prywatności lub „wyborach dotyczących
prywatności”. Firmy adtechowe objęte stanowymi przepisami USA coraz częściej
ją mają.

## Czego się spodziewać

- Wielu w ogóle nie odpowie, ale nadal ma obowiązek podjąć działania.
- Niektórzy odpowiedzą, że danej osoby „nie rozpoznają”, ponieważ opierają się na
  plikach cookie lub identyfikatorach urządzeń, a nie na nazwisku. Jeśli na
  urządzeniach danej osoby nie ma ich identyfikatorów śledzących (np. blokuje
  ona pliki cookie stron trzecich), faktycznie może nie być nic powiązanego z jej nazwiskiem, ale
  wniosek i tak zmusza ich do sprawdzenia.
- Nieliczni poproszą o skorzystanie z konkretnego formularza. Należy to zrobić.

## Identyfikatory urządzeń i reklamowe

W przypadku brokerów oznaczonych jako **device-id-only** najbardziej przydatnym
działaniem nie jest e-mail, lecz zresetowanie identyfikatora reklamowego na
telefonie (iOS: Ustawienia → Prywatność i ochrona → Śledzenie / Reklamy Apple; Android:
Ustawienia → Prywatność → Reklamy) oraz rezygnacja z personalizacji reklam.
Szczegóły znajdują się na tych stronach.
