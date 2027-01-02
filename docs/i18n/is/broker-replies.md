<!-- description: Hvernig á að bregðast við svörum gagnamiðlara við eyðingarbeiðnum: staðfestingar, auðkenniskönnun, höfnun og það sem Delistd flokkar sjálfkrafa. -->

# Meðhöndlun svara frá gagnamiðlurum

Hvað á að gera þegar gagnamiðlari svarar eyðingarbeiðni. Flest svör krefjast engra breytinga á
gagnasafninu; þau sem gera það eru staðreyndir á vettvangi gagnamiðlarans, skráðar í `data/brokers.yaml`.

## Hvernig svör berast yður

Svör lenda í pósthólfinu sem þér sendið úr. `delistd monitor` sækir póst frá lénum gagnamiðlara
yfir IMAP, flokkar hvern og einn (`internal/inbox/classify.go`) og skrifar
sögu- og ferlisraðirnar; `delistd pipeline` sýnir hvað þarfnast enn manneskju.
Að lesa pósthólfið í höndunum er sama verkið án skrifa í gagnagrunninn.

Staða hverrar beiðni (send, móttaka staðfest, staðfest, komin fram yfir frest) býr í pósthólfinu yðar og
SQLite-ferlinum; ekki í þessu gagnasafni. Aðeins staðreyndir um *gagnamiðlarann sjálfan* fara í
`data/brokers.yaml`. Sjá [EU-NOTES.md](../EU-NOTES.md) um hvers vegna hér er engin
skrá yfir yfirferðarstöðu.

**Óstaðfestir sendendur.** `From`-hausinn má falsa, svo svari sem hljóðar eins og árangur eða „engin gögn geymd“ er aðeins treyst þegar móttökuþjónninn ábyrgðist sendandann (`dmarc=pass`, eða `dkim=pass` fyrir lén sendanda) eða svarið vitnar í `Message-ID` tölvupósts sem Delistd sendi þeim gagnamiðlara. Annars bíður það yfirferðar: það er vistað með „Þarfnast yfirferðar“ og öryggi takmarkað við 0,5, án þess að staða beiðninnar breytist; síðan „Ferli“ sýnir það svo þér getið lesið það. `Authentication-Results`-hausnum er aðeins trúað þegar authserv-id hans samsvarar léni innhólfshýsilsins, þekktri veitu eða `inbox.auth_server_id`, og DKIM verður að vera undirritað af léni sendandans (`header.d`; `header.i` aðeins til vara; slök samræming). Póstur án hauss sem er treyst telst óstaðfestur, ekki falsaður. „Merkja sem yfirfarið“ fjarlægir merkið og beitir stöðunni ef svarið segir árangur eða engin gögn; svar sem hefur verið yfirfarið er ekki merkt aftur við endurskönnun eða `monitor --reclassify`. Tilkynningar um póst sem komst ekki til skila fá sömu athugun, og tilkynning sem vitnar í `Message-ID` sem Delistd sendi telst einnig staðfest; allar aðrar vegna raunverulegs netfangs gagnamiðlara eru tilkynntar sem óstaðfestar og aðeins hreinsaðar með `bounces clear --include-unverified`. Síða svarsins og `delistd pipeline replies` sýna hvers vegna sendandi þess var ekki staðfestur.

**Að ákveða tegund svars sjálf.** Þegar flokkarinn getur ekki sagt hvað svar þýðir („We do not hold any personal data about you“, „The data related to the details you provided has been deleted“) skuluð þér opna það úr „Þarfnast yfirferðar“ og nota „Veljið tegundina“ á yfirferðarsíðunni: lokið, engin gögn geymd, eyðublað nauðsynlegt, staðfesting nauðsynleg eða hafnað. Tegundin er vistuð með fullu öryggi, merkin hverfa, endurskönnun eða `delistd monitor --reclassify` lætur hana í friði og nýjasta beiðnin til gagnamiðlarans færist á samsvarandi stig, eins og svarið hefði borist flokkað þannig (svar sem er eldra en nýjasta sendingin lætur stigið í friði). Skipanalínan gerir það sama með `delistd pipeline replies --needs-review` til að telja þau upp og `delistd pipeline review <id> [--type t]` til að afgreiða eitt.

**Eftirfylgnibréf.** Með `options.followup` á fær gagnamiðlari sem hefur ekkert svar sent eftir að fresturinn er liðinn eftirfylgnibréf (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) í næstu sendingu; það birtist í sögunni og sönnunarskýrslunni undir því sniðmátsheiti. Hvaða svar sem er, einnig tilkynning um póst sem komst ekki til skila eða óflokkað svar, gerir næstu sendingu aftur að venjulegri beiðni, svo flokkið svör fyrir næstu lotu. Gagnamiðlari sem þegir enn eftir eftirfylgnibréfið er ekki spurður aftur fyrr en eftir `resend_after_days`; útbúið frekar kvörtun með `delistd complaint`.

**Lágmarksbréf.** Með `options.minimal_details` á bera bréfin aðeins nafn, netfang og land, svo búast má við fleiri svörum á borð við „við þurfum frekari upplýsingar til að finna yður“. Svarið þeim handvirkt með þeim viðbótarupplýsingum sem gagnamiðlarinn biður um; það er málamiðlunin sem valin var, ekki galli hjá gagnamiðlaranum.

**Svör frá öðru léni.** Svar er fyrst tengt gagnamiðlara eftir léni sendandans, síðan eftir undirléni þess (`mg.mailer.intelius.com` fyrir `intelius.com`). Næsta skráða yfirlén ræður og sameiginlegir verkvangar eins og `hubspot.com` eiga engin undirlén.

Persónuverndarkerfi eða þjónustuborð (OneTrust, Zendesk, Jira) sem svarar frá eigin léni er tengt í gegnum `Message-ID` sem það vitnar í í `In-Reply-To` eða `References`: gagnamiðlarinn er sá sem fékk beiðnina með því auðkenni. Tilvitnaða auðkennið er það sem svarið fannst eftir, svo árangur eða „engin gögn geymd“ frá slíkum sendanda þarf samt `dmarc`- eða `dkim`-niðurstöðu sem stenst, annars bíður það yfirferðar.

Þegar ekkert af þessu passar telur `delistd monitor --unmatched` upp nýlegan póst sem lítur út eins og svar (lén persónuverndarkerfis eða efnislína sem snýr að persónuvernd) og `delistd monitor --attach <message-id> --broker <id>` skráir einn slíkan undir gagnamiðlarann sem þér nefnið. Á síðunni „Ferli“ er það sama undir „Ótengd svör“ og síðan Skrá undir þennan gagnamiðlara. Þér lesið póstinn, svo hann telst ábyrgst, og hans eigið `Message-ID` er geymt svo næsta svar kerfisins í þeim þræði tengist sjálfkrafa. Ekkert er vistað fyrr en þér tengið.

Enn ótengt: svar frá öðru léni sem vitnar ekki í neitt frá okkur (mörg miðakerfi senda fyrstu móttökustaðfestingu sína sem nýjan þráð) og svar við beiðni án vistaðs `Message-ID`, til dæmis beiðni sem var merkt send handvirkt.

**Hvaða prófíll fær svar.** Þegar margir prófílar deila pósthólfi er svar skráð undir þeim prófíl sem tölvupóstur bar `Message-ID` sem það vitnar í (`In-Reply-To` eða `References`). Svar sem vitnar í ekkert fer til þess prófíls sem síðast sendi þeim gagnamiðlara tölvupóst.

**Tengimörk.** `monitor` gefur hverju pósthólfi 30 sekúndur til að tengjast, 60 sekúndur á hverja IMAP-skipun og 5 mínútur í heild, svo fastur þjónn getur ekki stöðvað skönnun.

Þegar þér hafið brugðist við svari skuluð þér færa það úr pósthólfinu (ruslið dugar: það er
afturkræft og ekkert hér tæmir ruslið).

## Svar → aðgerð

Flokkanir samsvara `ResponseType` í `internal/inbox/response.go`.

| Svarið segir | Tegund | Aðgerð |
|---|---|---|
| Eyðingu lokið / bælt / „við höfum ekki lengur gögnin yðar“ | `success` | engin: geymdu póstinn í skjalasafni |
| „Engin færsla / engin samsvörun fyrir yður“ frá raunverulegum gagnamiðlara | `no_data_held` (engin gögn geymd) | engin: þeir eru enn raunverulegur gagnamiðlari, ný skröpun síðar gæti skráð yður aftur |
| „Við erum ekki gagnamiðlari“ / „aðeins B2B, utan gildissviðs“ | `rejected` | skoðið persónuverndarstefnu fyrirtækisins. Ef það geymir engin gögn um fólk umfram eigin viðskiptavini: fjarlægið færsluna úr `data/brokers.yaml` og athugið svo fjöldamörkin (hér að neðan). Ef það geymir fólk aðeins í starfshlutverki þess: setjið `b2b: true` og bætið við dagsettri athugasemd. Ef B2B-fyrirtæki biður um að fara af listanum: fjarlægið það og skráið það í [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| „Við afgreiðum þetta ekki með tölvupósti - notið vefeyðublaðið / gáttina okkar“ | `form_required` | stillið `email: ""`, stillið/endurnýið `opt_out_url` á eyðublaðið sem þeir nefna, bætið við dagsettri `notes:`-línu |
| „Við geymum aðeins gögn fyrir landið X; hættið að senda okkur beiðnir annars staðar frá“ | - | stillið `countries: [XX]` (ISO-kóði) og bætið við dagsettri `notes:`-línu; fjarlægið frekar færsluna ef þeir biðja um að vera fjarlægðir |
| Vilja ekki bregðast við án opinberra skilríkja | - | hafnið fyrst með `delistd pipeline refuse-id <id> --send` (beiðnir samkvæmt GDPR og UK GDPR). Ef þeir halda fast við kröfuna: stillið `category: requires-id`, bætið við dagsettri `notes:`-línu (notendur útiloka þennan flokk í lotu) |
| Staðfestingar- / auðkennistengill til að smella á | `confirmation_required` | smellið á hann (eða keyrið `delistd confirm`): engin gagnabreyting. `confirm` opnar aðeins `https` tengla á léni gagnamiðlarans sjálfs |
| „Við geymum aðeins auglýsingaauðkenni farsíma; sendið okkur MAID / IDFA / AAID“ | hvaða sem er (merki, ekki tegund) | Merkt „Biður um auglýsingaauðkenni“. Svarið með `delistd pipeline reply-adid <id> [--label phone] --send` eða reitnum „Svara með auglýsingaauðkenni“ á yfirferðarsíðunni. Auðkennið kemur úr `advertising_ids` prófílsins og fer einu sinni, á netfang gagnamiðlarans sjálfs. Setjið það aldrei í beiðnisniðmát eða `notes:`. Svör sem voru vistuð áður fá merkið eftir `delistd monitor --reclassify` |
| Skilaði sér ekki / dautt netfang | `bounced` | `delistd bounces mark <id>`, eða stillið `email: ""` + dagsetta athugasemd í höndunum. Eyðið aldrei raunverulegum gagnamiðlara vegna þess að póstur skilaði sér ekki: `MarkEmailUnreachable` í `internal/broker/broker.go` er til svo færslan lifi af þar til virkt netfang fæst síðar |
| Neitar á grundvelli raunverulegrar lögbundinnar undanþágu (FCRA / GLBA / DPPA), raunverulegt öngstræti | `rejected` | stillið `email: ""`, bætið við dagsettri `notes:`-línu með tilvísun í grundvöllinn; haldið röðinni (sjá `goodhire`-færsluna) |

`no_data_held`-svar krefst engrar aðgerðar, en athugið það fyrst: beiðnin færist í „Engin gögn geymd“ aðeins þegar svarið er öruggt (minnst 0,7) og ekki merkt til yfirferðar. Efnislínur eins og „not found“ eða „no record“ teljast ekki hafnanir einar og sér; meginmálið ræður. Notið endurflokkunaraðgerðina (`monitor --reclassify`) á eldra svar sem sýnir enn `rejected` en hljóðar eins og engin færsla. Skilyrt svör og beiðnir um auðkennisstaðfestingu þarfnast enn yfirferðar.

Endurflokkun vinnur úr vistaða textanum, án þess að sækja póst. Hún afgreiðir núverandi beiðni og úreld biðverk aðeins þegar nýjasta svarið er öruggt, og heldur nýrri beiðnum og verkum, kláruðum eða slepptum verkum, handvirkri framvindu í ferlinu, upprunalegu skeytunum og athugasemdum við verk.

„Fjarlægja færsluna“ eða „hreinsa netfangið“ er dómgreindaratriði: eyðið þegar
fyrirtækið er í raun ekki gagnamiðlari og ekkert er til að snúa aftur til; hreinsið netfang + bætið við
athugasemd þegar þeir eru gagnamiðlari sem þér náið einfaldlega ekki með tölvupósti, eða öngstræti sem vert er að muna.

## Að breyta `data/brokers.yaml`

- **Dagsettar athugasemdir**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Bætið við núverandi athugasemd frekar en að skipta út sögu hennar.
- **Commit**: breyting á einni færslu í hverju commit þar sem það er raunhæft, með umfangið `fix(brokers):` eða `chore(brokers):`. Conventional Commits; release-please les þau.
- **Skrár sem eru búnar til sjálfkrafa**: `site/data/brokers.json` og `site/data/guides.json` eru framleiddar af `delistd guides` og git-hunsaðar; Hugo byggir leiðbeiningasíðurnar úr þeim (`site/content/brokers/_content.gotmpl`). Ekki búa þær til aftur fyrir gagnabreytingu.
- **Fjöldamörk**: eftir hverja viðbót/fjarlægingu skuluð þér keyra `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, vefsíðan og uppsetningarsíða vefviðmótsins segja öll „1,400+“: haldið raunfjöldanum í eða yfir 1.400 eða lagfærið þau öll ([auditing.md](auditing.md#the-public-count-claim)). CI fyrir `internal/broker` fellur einnig ef fjöldinn fer undir `MinSaneBrokerCount` (200).
