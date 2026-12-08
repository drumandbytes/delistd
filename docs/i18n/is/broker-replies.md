<!-- description: Hvernig á að bregðast við svörum gagnamiðlara við eyðingarbeiðnum: staðfestingar, auðkenniskönnun, höfnun og það sem Delistd flokkar sjálfkrafa. -->

# Meðhöndlun svara frá gagnamiðlurum

Hvað á að gera þegar gagnamiðlari svarar eyðingarbeiðni. Flest svör krefjast engra breytinga á
gagnasafninu; þau sem gera það eru staðreyndir á vettvangi gagnamiðlarans, skráðar í `data/brokers.yaml`.

## Hvernig svör berast þér

Svör lenda í pósthólfinu sem þú sendir úr. `delistd monitor` sækir póst frá lénum gagnamiðlara
yfir IMAP, flokkar hvern og einn (`internal/inbox/classify.go`) og skrifar
ferils- og pipeline-raðirnar; `delistd pipeline` sýnir hvað þarfnast enn manneskju.
Að lesa pósthólfið í höndunum er sama verkið án skrifa í gagnagrunninn.

Staða hverrar beiðni (send, móttaka staðfest, staðfest, komin fram yfir frest) býr í pósthólfinu þínu og
SQLite-ferlinum; ekki í þessu gagnasafni. Aðeins staðreyndir um *gagnamiðlarann sjálfan* fara í
`data/brokers.yaml`. Sjá [EU-NOTES.md](../EU-NOTES.md) um hvers vegna hér er engin
skrá yfir yfirferðarstöðu.

**Óstaðfestir sendendur.** `From` hausinn má falsa, svo svari sem les sem árangur eða „engin gögn í vörslu“ er aðeins treyst þegar móttökuþjónninn ábyrgðist sendandann (`dmarc=pass`, eða `dkim=pass` fyrir lén sendanda) eða svarið vitnar í `Message-ID` tölvupósts sem Delistd sendi þeim gagnamiðlara. Annars er það vistað, merkt „needs review“ með öryggi takmarkað við 0,5, og færir ekki stig ferlisins áfram; Pipeline síðan sýnir það svo þú getir lesið það. Póstur án `Authentication-Results` hauss telst óstaðfestur, ekki falsaður. Tilkynningar um endursendingu fá sömu athugun: ein vegna raunverulegs netfangs gagnamiðlara án DMARC- eða DKIM-staðfestingar er tilkynnt sem óstaðfest og aldrei hreinsuð sjálfkrafa.

**Hvaða prófíll fær svar.** Þegar margir prófílar deila pósthólfi er svar skráð undir þeim prófíl sem tölvupóstur bar `Message-ID` sem það vitnar í (`In-Reply-To` eða `References`). Svar sem vitnar í ekkert fer til þess prófíls sem síðast sendi þeim gagnamiðlara tölvupóst.

**Tengimörk.** `monitor` gefur hverju pósthólfi 30 sekúndur til að tengjast, 60 sekúndur á hverja IMAP-skipun og 5 mínútur í heild, svo fastur þjónn getur ekki stöðvað skönnun.

Þegar þú hefur brugðist við svari skaltu færa það úr pósthólfinu (ruslið dugar: það er
afturkræft og ekkert hér tæmir ruslið).

## Svar → aðgerð

Flokkanir samsvara `ResponseType` í `internal/inbox/response.go`.

| Svarið segir | Tegund | Aðgerð |
|---|---|---|
| Eyðingu lokið / bælt / „við höfum ekki lengur gögnin þín“ | `success` | engin: geymdu póstinn í skjalasafni |
| „Engin færsla / engin samsvörun fyrir þig“ frá raunverulegum gagnamiðlara | `no_data_held` (engin gögn geymd) | engin: þeir eru enn raunverulegur gagnamiðlari, ný skröpun síðar gæti skráð þig aftur |
| „Við erum ekki gagnamiðlari“ / „aðeins B2B, utan gildissviðs“ | `rejected` | fjarlægðu færsluna úr `data/brokers.yaml` og athugaðu svo fjöldamörkin (hér að neðan) |
| „Við afgreiðum þetta ekki með tölvupósti - notaðu vefeyðublaðið / gáttina okkar“ | `form_required` | stilltu `email: ""`, stilltu/endurnýjaðu `opt_out_url` á eyðublaðið sem þeir nefna, bættu við dagsettri `notes:`-línu |
| „Við geymum aðeins gögn fyrir landið X; hættið að senda okkur beiðnir annars staðar frá“ | - | stilltu `countries: [XX]` (ISO-kóði) og bættu við dagsettri `notes:`-línu; fjarlægðu frekar færsluna ef þeir biðja um að vera fjarlægðir |
| Vilja ekki bregðast við án opinberra skilríkja | - | stilltu `category: requires-id`, bættu við dagsettri `notes:`-línu (notendur útiloka þennan flokk í lotu) |
| Staðfestingar- / auðkennistengill til að smella á | `confirmation_required` | smelltu á hann (eða keyrðu `delistd confirm`): engin gagnabreyting. `confirm` opnar aðeins `https` tengla á léni gagnamiðlarans sjálfs |
| Skilaði sér ekki / dautt netfang | `bounced` | `delistd mark-bounced <id>`, eða stilltu `email: ""` + dagsetta athugasemd í höndunum. Eyddu aldrei raunverulegum gagnamiðlara vegna þess að póstur skilaði sér ekki: `MarkEmailUnreachable` í `internal/broker/broker.go` er til svo færslan lifi af þar til virkt netfang fæst síðar |
| Neitar á grundvelli raunverulegrar lögbundinnar undanþágu (FCRA / GLBA / DPPA), raunverulegt öngstræti | `rejected` | stilltu `email: ""`, bættu við dagsettri `notes:`-línu með tilvísun í grundvöllinn; haltu röðinni (sjá `goodhire`-færsluna) |

`no_data_held`-svar krefst engrar aðgerðar, en athugaðu það fyrst: beiðnin færist í „No data held“ aðeins þegar svarið er öruggt (minnst 0,7) og ekki merkt til yfirferðar. Efnislínur eins og „not found“ eða „no record“ teljast ekki hafnanir einar og sér; meginmálið ræður. Notaðu endurflokkunaraðgerðina (`monitor --reclassify`) á eldra svar sem sýnir enn `rejected` en les sem engin færsla. Skilyrt svör og beiðnir um auðkennisstaðfestingu þarfnast enn yfirferðar.

Endurflokkun vinnur úr vistaða textanum, án þess að sækja póst. Hún afgreiðir núverandi beiðni og úreld biðverk aðeins þegar nýjasta svarið er öruggt, og heldur nýrri beiðnum og verkum, kláruðum eða slepptum verkum, handvirkum framvindu í pipeline, upprunalegu skeytunum og athugasemdum við verk.

„Fjarlægja færsluna“ eða „hreinsa netfangið“ er dómgreindaratriði: eyddu þegar
fyrirtækið er í raun ekki gagnamiðlari og ekkert er til að snúa aftur til; hreinsaðu netfang + bættu við
athugasemd þegar þeir eru gagnamiðlari sem þú nærð einfaldlega ekki með tölvupósti, eða öngstræti sem vert er að muna.

## Að breyta `data/brokers.yaml`

- **Dagsettar athugasemdir**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Bættu við núverandi athugasemd frekar en að skipta út sögu hennar.
- **Commit**: eitt færslu-virði af breytingu í hverju commit þar sem það er raunhæft, með umfangið `fix(brokers):` eða `chore(brokers):`. Conventional Commits; release-please les þau.
- **Búnar til skrár**: `site/data/brokers.json` og `site/data/guides.json` eru framleiddar af `delistd guides` og git-hunsaðar; Hugo byggir leiðbeiningasíðurnar úr þeim (`site/content/brokers/_content.gotmpl`). Ekki endurbúa þær fyrir gagnabreytingu.
- **Fjöldamörk**: eftir hverja viðbót/fjarlægingu skaltu keyra `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, vefsíðan og uppsetningarsíða vefviðmótsins segja öll „1,300+“: haltu raunfjöldanum í eða yfir 1.300 eða lagfærðu þau öll ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI fellur einnig undir `MinSaneBrokerCount` (200).
