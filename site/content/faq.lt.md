---
title: "Klausimai ir atsakymai"
description: "Aiškūs atsakymai apie Delistd: ką jis daro, ko iš jūsų reikia, kur keliauja jūsų duomenys, ko tikėtis iš tarpininkų ir kaip pasiruošti mokamai diegimo sesijai."
---

## Pagrindai

### Ką daro Delistd?

Jis iš jūsų pačių el. pašto paskyros siunčia duomenų pašalinimo prašymus savo sąraše esantiems duomenų tarpininkams, suformuluotus pagal jūsų gyvenamąją vietą (ES, JK ir EEE – BDAR 17 straipsnis; Kalifornijai – CCPA). Jis perskaito atsakymus, išrūšiuoja juos ir pasako, kuriems iš jūsų ko nors reikia. Jis saugo įrašą, kas ir kada buvo išsiųsta.

### Ar tikrai nemokamas?

Taip. Įrankis, tarpininkų sąrašas ir dokumentacija licencijuoti pagal MIT licenciją. [Mokama diegimo pagalba](/lt/support/) skirta tiems, kas nenori to daryti vieni, o klientams įrankyje nėra nieko užslėpta.

### Kur keliauja mano duomenys?

Jūsų duomenys lieka jūsų kompiuteryje, kol neišsiunčiate jų tarpininkui. Prašymai iš jūsų pašto paskyros keliauja tarpininkams. Delistd projektui nesiunčiama nieko: jokios paskyros, jokios sinchronizacijos, jokios telemetrijos. Daugiau informacijos rasite [privatumo puslapyje](/lt/privacy/).

### Ar reikia išmanyti techniką?

Ne. [Žingsnis po žingsnio vadovas](/docs/) parašytas žmonėms, kurie niekada nenaudojo komandų eilutės, ir užtrunka apie 15 minučių. Jei norite, kad šalia būtų žmogus, žr. [mokamą diegimą](/lt/support/).

## Ko reikia

### Ko man reikia?

Kompiuterio su macOS, Windows ar Linux (tai nėra telefono programėlė), el. pašto adreso, iš kurio siųsite, ir jūsų vardo bei, geriausia, pašto adreso, nes tarpininkai pagal juos suranda jūsų įrašus.

### Kodėl programos slaptažodis, o ne įprastas slaptažodis?

Programos slaptažodis yra atskiras 16 simbolių slaptažodis, kurį jūsų paslaugų teikėjas sukuria vienai programai. Jis leidžia tik siųsti ir skaityti laiškus, ir jį galite ištrinti bet kada. Tikrasis jūsų slaptažodis Delistd niekada neperduodamas. Taip veikia Gmail, iCloud ir Fastmail; Outlook.com, Hotmail ir Live naudoja Microsoft prisijungimą; Proton Mail reikia jos programos Bridge.

### Ar naudoti savo pagrindinį el. pašto adresą?

Galite, bet atskiras adresas pašalinimo prašymams padeda laikyti atsakymus ir bet kokį naują šlamštą atokiau nuo pagrindinės pašto dėžutės. Rekomenduojame jį turėti ir, jei norite, sukursime jį kartu diegimo sesijos metu.

### Nenoriu jokiam įrankiui suteikti prieigos prie savo pašto.

Tuomet naudokite parinktį „išsiųsti pačiam". Delistd paruošia kiekvieną laišką, o jūs jį išsiunčiate iš savo pašto programos ir pažymite kaip išsiųstą. Taip lėčiau, todėl daugelis žmonių kelis laiškus išsiunčia patys, o likusius palieka Delistd.

## Ko tikėtis

### Ar tarpininkai ištrins viską?

Ne visi, ir niekas negali to pažadėti. Vieni reaguoja greitai, kiti prašo formos ar asmens dokumento, treti niekada neatsako. Delistd užfiksuoja, ką atsakė kiekvienas, ir pagal tvarkaraštį siunčia prašymą iš naujo, nes tarpininkai žmones įtraukia į sąrašus vėl. Jei tarpininkas nepaiso termino, eksporto ataskaita yra jūsų įrodymas skundui duomenų apsaugos institucijai. Žr. [kai tarpininkas jūsų nepaiso](/lt/guides/when-a-broker-ignores-you/).

### Kiek tai užtrunka?

Pagal BDAR tarpininkas turi atsakyti per mėnesį, o sudėtingais atvejais šis terminas gali būti pratęstas. Kalifornijos įstatymas numato 45 dienas. Atsakymai ateina kelias savaites, todėl tikėkitės, kad prašymus teks siųsti iš naujo.

### Ar Delistd suranda, kur yra mano duomenys?

Ne. Jis siunčia prašymus tiems sąrašo tarpininkams, kurie atitinka jūsų šalį ir nustatymus. Jis neieško jūsų duomenų internete ir nežino, kurie tarpininkai juos turi. Todėl daugelis atsakys, kad nieko neturi, ir kiekvienas jų jau bus matęs jūsų laiške nurodytus duomenis. Prieš pirmąjį siuntimą jis parodo, kiek tai įmonių, ir leidžia susiaurinti pasirinkimą. Jis negali patikrinti, ar tarpininkas tikrai ką nors ištrynė, tik užfiksuoti jo atsakymą.

## Sąrašas ir laiškai

### Kiek tarpininkų yra sąraše?

Daugiau nei 1 400. Pasirinkus visą sąrašą, „Delistd“ siunčia el. laiškus daugiau nei 800 iš jų ir pateikia nuorodas į dar daugiau nei 200 tarpininkų atsisakymo formas, kurias užpildote patys. Dauguma likusių tvarko tik kitų šalių duomenis arba atpažįsta žmones tik pagal slapuką ar įrenginio ID, todėl prašymas pagal vardą nieko neranda. Mažesnį, rankiniu būdu patikrintą daugiau nei 300 tarpininkų sąrašą galima pasirinkti su `send --list verified`. Visi jie rodomi [tarpininkų kataloge](/lt/brokers/).

### Kuris laiškas siunčiamas?

Tas, kuris skirtas jūsų šaliai: ES, EEE ir JK – BDAR laiškas, kitur – jūsų pasirinktas šablonas. Kalifornija ir Koloradas turi savo laiškus (CCPA ir Colorado Privacy Act), o kiekviena iš 20 šalių, turinčių vietos duomenų apsaugos įstatymą (nuo Brazilijos, Meksikos ir Argentinos iki Japonijos, Turkijos, Saudo Arabijos ir Singapūro), gauna laišką, parašytą pagal jų pačių įstatymą. Žr. [laiškai ir institucijos](/templates/).

### Kokias kalbas jis palaiko?

Sąsaja pateikiama 35 kalbomis. BDAR laiškai siunčiami tarpininko kalba, jei yra vertimas (24 kalbos, įskaitant anglų), o skundų laiškai rašomi 24 kalbomis. Žr. [kalbos](/languages/).

### Kam skųstis, jei tarpininkas manęs nepaiso?

Savo duomenų apsaugos priežiūros institucijai. Delistd sąraše jų yra 61 visame pasaulyje, o `delistd export` ir `delistd complaint` naudoja jūsų šalies instituciją. Žr. [kai tarpininkas jūsų nepaiso](/lt/guides/when-a-broker-ignores-you/).

### Ar galiu pasitikėti atsakymu, kuriame sakoma, kad mano duomenys ištrinti?

Tik tiek, kiek galima patikrinti siuntėją. Atsakymu, kuriame teigiama, kad prašymas įvykdytas arba kad „duomenų neturime“, pasitikima tiek, kad būtų pakeista būsena, tik tada, kai priimantis pašto serveris laidavo už siuntėją arba atsakyme cituojamas jūsų laiškas. Kitu atveju Delistd atsakymą išsaugo, pažymi, kad jį perskaitytumėte, ir būsenos nekeičia. Jis taip pat negali patvirtinti, kad tarpininkas tikrai ką nors ištrynė.

### Ar yra riba, kiek laiškų jis išsiunčia?

Taip. Pagal numatytuosius nustatymus – 450 per slenkančias 24 valandas, skaičiuojant visai pašto dėžutei, todėl du iš vienos paskyros siunčiantys profiliai šia riba dalijasi. Tarpininkai, kurių laukimo laikas dar nepasibaigęs, praleidžiami (31 diena, jei jie neatsakė, 180 dienų, jei patvirtino ištrynimą arba duomenų neturi), o iš naujo paleista komanda `delistd send` tęsia nuo ten, kur sustojo.

### Kodėl sąrašo atnaujinimas buvo atmestas?

Tarpininkų sąrašo atnaujinimas, kuriame daugiau nei 20 % įrašų pakeitė el. pašto adresą, atsisakymo nuorodą ar svetainę arba buvo pridėti ar pašalinti, atmetamas, nes sąrašas lemia, kur siunčiami jūsų asmens duomenys. Jei to tikėjotės (taip būna ir po didelio teisėto atnaujinimo), paleiskite `delistd update --force`; žiniatinklio sąsajos mygtukas atnaujinimo niekada nepriverčia.

## Paskyros, kurias ištrinate patys

### Ar Delistd ištrina mano „Facebook“, „Amazon“ ar „Spotify“ paskyrą?

Ne. Šios paslaugos nepriima pašalinimo prašymų el. paštu. [Paskyrų kontroliniame sąraše](/accounts/) yra 1 589 paslaugos su puslapiu, kuriame ištrinate paskyrą arba paprašote ištrinti savo duomenis, suskirstytos pagal kategoriją ir šalį. Kiekvieną nuorodą atidarote patys.

### Ar jis gali parašyti paslaugai už mane?

Dešimčiai paslaugų, kurių pačių puslapyje nurodyta prašymą siųsti el. paštu, – taip, bet tik jei tai įjungiate (Settings, Account Checklist), tik dėl paskyrų, kurias pažymėjote kaip savo, ir tik po to, kai perskaitote ir išsiunčiate juodraštį. Adresas imamas iš kontrolinio sąrašo ir nekeičiamas, viena paslauga gauna ne daugiau kaip vieną laišką per 25 dienas, o automatizavimas šių laiškų niekada nesiunčia. Atsakymai susiejami su paskyra ir rodomi prie jos.

### Kas nutinka tiems atsakymams mano pašto dėžutėje?

Pasirenkate patys: perkelti juos į aplanką „Delistd“ (numatytoji parinktis), pažymėti kaip perskaitytus, „Gmail“ pažymėti etikete ir palikti gautuosiuose arba nieko nedaryti.

## Saugumas

### Ar saugu palikti veikiančią žiniatinklio sąsają?

Ji klausosi tik „localhost“ adresu ir neturi prisijungimo, todėl taip ir palikite. Pašto slaptažodžiai šifruojami raktu, susietu su jūsų kompiuteriu, ir juos galima papildomai užrakinti slaptafraze. [Saugumo puslapyje](/lt/security/) paaiškinta, kas saugoma ir ką daro kiekviena patikra.

## Mokamos diegimo sesijos

### Ką turiu paruošti sesijai?

- Kompiuterį, kuriame galite įdiegti programinę įrangą (macOS, Linux ar Windows).
- El. pašto paskyrą, kurią norite skirti pašalinimo prašymams, arba sukursime ją kartu.
- Savo telefoną, jei el. pašto paslaugų teikėjas prisijungiant siunčia kodą.
- Savo vardą ir pašto adresą, kurį norite, kad tarpininkai naudotų.

Asmens dokumento ar techninių žinių nereikia.

### Ką matote ir ką saugote?

Sesijos metu galime matyti jūsų ekraną. Nieko neįrašoma. Pašto dėžutės slaptažodį įvedate patys savo kompiuteryje, mes jo niekada negauname ir vėliau nepasiliekame jokios prieigos.

### Kaip užsisakyti, sumokėti ir pakeisti užsakymą?

Gaunate pasiūlymą su galutine kaina, tada el. paštu susitariame dėl laiko, o jūs sumokate kortele. Laikai siūlomi bent 24 valandas iš anksto. Anksčiau – tik susitarus, už papildomus 10 €. Sesiją galite perkelti nemokamai, apie tai pranešę likus 24 valandoms. Visa formuluotė pateikta [sąlygose](/support/terms/).

### Ar siūlote talpinamą versiją?

Ne. Talpinama kopija reikštų, kad turėtume saugoti jūsų pašto dėžutės prisijungimo duomenis ir asmens duomenis, todėl įrankis veikia jūsų pačių kompiuteryje.

Ko nors trūksta šiame puslapyje arba norite keliais žodžiais papasakoti, kaip jums sekėsi su Delistd? Naudokite [atsiliepimų formą GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) arba tiesiog parašykite adresu [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}), jei GitHub nenaudojate.
