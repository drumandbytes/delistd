---
title: "Gdy broker ignoruje wniosek"
description: "Gdy broker danych ignoruje wniosek o usunięcie danych: terminy, dowody do zachowania i jak złożyć skargę do organu nadzorczego, wraz z tym, czego się spodziewać."
---

Większość brokerów stosuje się do wniosku, gdy tylko do nich dotrze: wystarcza sam wniosek i odpowiedzialność prawna, którą on rodzi. Niektórzy tego nie robią; poniżej opisano ścieżkę eskalacji.

## 1. Poznanie terminu

- RODO (UE/EOG): miesiąc od dnia otrzymania wniosku przez administratora.
  Można go przedłużyć o maksymalnie dwa kolejne miesiące, tylko jeśli
  administrator poinformował o tym wnioskodawcę, wraz z uzasadnieniem, w ciągu
  pierwszego miesiąca.
- UK GDPR: tak samo, miesiąc, z możliwością przedłużenia o dwa.
- CCPA (Kalifornia): 45 dni, z możliwością jednokrotnego przedłużenia do
  łącznie 90 po powiadomieniu.
- Inne przepisy stanowe USA: zazwyczaj 45 dni (czasem 30), często z jednym
  przedłużeniem.

Automatyczne „otrzymaliśmy Państwa e-mail” nie jest odpowiedzią. Termin zostaje
przekroczony, gdy okres upłynie bez merytorycznej odpowiedzi, bez potwierdzenia
usunięcia i bez uzasadnionej odmowy.

## 2. Zachowanie dowodów

Należy uruchomić `delistd export`. Tworzy on jeden dokument na brokera: co i kiedy
wysłano, kopię wniosku, każdą odpowiedź wraz z datą, bieżący etap procesu oraz
jawną listę administratorów, którzy **przekroczyli termin i nie udzielili
merytorycznej odpowiedzi**. Termin biegnie od pierwszej wysyłki po ostatniej merytorycznej odpowiedzi brokera; automatyczne ponowne wysłania nie rozpoczynają go od nowa. `--format html` drukuje się czysto do PDF, który
można dołączyć do skargi.

Skarga jest mocniejsza, jeśli można wykazać:

- pierwotny wniosek (data, adresat, pełna treść);
- dowód doręczenia (brak zwrotu lub odpowiedź cytująca wniosek);
- każde potwierdzenie lub częściową odpowiedź, z datami;
- datę, w której upłynął termin;
- w przypadku odmowy: podany przez nich powód, aby można było wskazać, dlaczego jest
  nieuzasadniony.

`delistd export` zbiera to wszystko poza surowym potwierdzeniem doręczenia od
dostawcy poczty; należy zachować również je.

## 3. Wybór właściwego organu nadzorczego

Na podstawie art. 77 RODO można wnieść skargę do organu ochrony danych kraju
UE/EOG, w którym się mieszka, pracuje lub w którym doszło do naruszenia, według
własnego wyboru. [Strona o organach](/pl/authorities/) wymienia je wszystkie;
`delistd export` wskazuje też organ dla kraju profilu.

- Brokerzy transgraniczni: skargę nadal składa się do swojego *lokalnego* organu.
  W przypadku firmy działającej w kilku krajach UE ten organ współpracuje
  z „wiodącym” organem nadzorczym brokera w ramach mechanizmu kompleksowej
  współpracy; nie trzeba ustalać, który to jest, ani składać skargi za granicą.
- Niemcy: w przypadku skargi na prywatną firmę należy zwrócić się do organu
  nadzorczego własnego kraju związkowego (Land), a nie do federalnego BfDI.
  Strona BfDI zawiera odnośnik do listy 16 organów krajów związkowych.
- Wielka Brytania: skargę do ICO składa się pod adresem
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Złożenie skargi

Każdy organ przyjmuje skargi bezpłatnie, większość przez formularz online.
Należy podać:

- własne dane identyfikacyjne i kontaktowe;
- nazwę brokera i (jeśli znany) adres;
- o co wnioskowano i kiedy oraz że powołano się na art. 17;
- co zrobili lub czego nie zrobili, wraz z datami;
- plik PDF z `delistd export` i własne zapisy pocztowe jako załączniki;
- czego się żąda: nakazu usunięcia danych i potwierdzenia tego.

Nie potrzeba prawnika ani wykazywania konkretnej szkody.

## 5. Czego się spodziewać

- Organ musi poinformować o postępach w ciągu trzech miesięcy, a jeśli
  zamilknie lub oddali sprawę bez dobrego powodu, można zaskarżyć to do sądu
  (art. 78).
- Skutki sięgają od pisma do brokera (często samo w sobie wystarcza), przez
  wiążący nakaz usunięcia, po karę finansową.
- Większość organów działa wolno; sprawy mogą trwać od roku do kilku lat. Ale
  otwarta skarga sama w sobie wywiera presję na firmę, a wielu brokerów
  załatwia indywidualny wniosek, gdy tylko organ się z nimi skontaktuje.

## 6. Odszkodowanie

Art. 82 RODO daje prawo do odszkodowania za szkodę majątkową *lub*
niemajątkową (w tym cierpienie) wyrządzoną naruszeniem. Roszczenia dochodzi się
przed zwykłymi sądami cywilnymi kraju poszkodowanego, często w uproszczonym
postępowaniu. Kwoty przyznawane za pojedynczy zignorowany wniosek o usunięcie
danych są skromne, ale taka możliwość istnieje.

## 7. noyb i drogi zbiorowe

[noyb.eu](https://noyb.eu) publikuje gotowe do użycia wzory skarg, a czasem
bezpośrednio podejmuje sprawy strategiczne. Niektóre kraje pozwalają też
organizacjom konsumenckim lub zajmującym się prywatnością wnosić skargi
i dochodzić praw w imieniu osób, których dane dotyczą, na podstawie art. 80.

## 8. Stany Zjednoczone

- Kalifornia: niereagującą firmę można zgłosić do California Privacy Protection Agency
  (CPPA) lub prokuratora generalnego stanu.
- Inne stany: skargi trafiają do biura prokuratora generalnego stanu; zazwyczaj
  nie istnieje prywatne prawo do dochodzenia roszczeń z tytułu niewykonania
  usunięcia danych.
- Kalifornijska ustawa DELETE Act: mieszkańcy mogą wysłać jeden wniosek
  o usunięcie danych do każdego zarejestrowanego brokera danych za pośrednictwem
  stanowej platformy DROP ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)).
  Brokerzy muszą przetwarzać wnioski od 1 sierpnia 2026 r. i mają 45 dni na
  usunięcie danych po ich dopasowaniu. Warto skorzystać z niej najpierw, a potem
  ścigać pojedynczych brokerów, którzy ignorują wniosek.

---

*Nic z powyższego nie jest poradą prawną. Za to, co składa się do jakiegokolwiek
organu, odpowiada składający.*
