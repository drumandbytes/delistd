<!-- description: Siųskite ir sekite pašalinimo prašymus keliems asmenims iš vieno Delistd diegimo, su visiškai atskira kiekvieno profilio istorija. -->

# Keli profiliai

Vienas diegimas gali siųsti ir sekti pašalinimo prašymus daugiau nei vienai tapatybei (sutuoktiniui, šeimos nariui) naudodamas tą pačią konfigūraciją, tarpininkų sąrašą ir gautuosius, o kiekvieno profilio istorija, proceso būsena ir siuntimo užduotys išlieka atskiros. Daugumai diegimų pakanka profilio, kurį sukuria `delistd init`; viskas, kas aprašyta toliau, svarbu tik tada, kai paleidžiate `delistd profile add`.

Vieno profilio diegimui jokių pakeitimų nereikia. `config.Load` perkelia senąjį viršutinio lygio bloką `profile:` (iki 0.11) į `profiles:` kaip `id: default` ir originalą pasilieka kaip `config.yaml.1x.bak`. Istorijoje lentelėms `removal_requests`, `broker_responses` ir `pending_tasks` pridėtas stulpelis `profile_id TEXT NOT NULL DEFAULT 'default'`, kuris užpildo kiekvieną senąją eilutę; tai tikrina `TestMigrationBackfillsExistingRowsToDefaultProfile`.

## Konfigūracija

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` yra išspręstas sąrašas (vienas tuščias `default` prieš sąranką); `PrimaryProfile()` yra `default` įrašas, kitaip pirmasis, ir būtent jį redaguoja `init`.
- `GetProfile(id)` išsprendžia vieną: tuščias `id` su vienu profiliu yra tas profilis, tuščias `id` su keliais yra klaida, išvardijanti ID (todėl `--profile` yra „privaloma, jei neaišku“), o netuščias `id` atitinka nepaisant raidžių registro arba duoda klaidą.
- `Validate()` tikrina kiekvieną profilį (unikalūs ID nepaisant registro, privalomas vardas ir el. paštas).

Kodas yra `internal/config/profiles.go` ir `mail.go`.

### Atskiros el. pašto paskyros kiekvienam profiliui

Pagal numatytuosius nustatymus visi profiliai dalijasi viršutinio lygio blokais `email:` (SMTP) ir `inbox:` (IMAP). Vietoj to profilis gali nustatyti savo bloką `mail:`, kad kiekvieno asmens prašymai nesikauptų viename adrese, o tai sumažina siuntimo ribas vienam tarpininkui ir palengvina atsakymų priskyrimą ([#75](https://github.com/drumandbytes/delistd/issues/75)):

```yaml
profiles:
  - id: spouse
    first_name: ...
    mail:
      email:               # replaces the shared email: block for this profile's sends
        from: spouse@example.org
        smtp: { host: smtp.fastmail.com, port: 465, username: spouse@example.org, password: app-password }
      inbox:               # replaces the shared inbox: block for this profile's replies
        enabled: true
        provider: fastmail # a preset id fills server and port, or set them directly
        email: spouse@example.org
        password: app-password
```

Bet kuris laukas neprivalomas: profilis gali siųsti iš savo paskyros ir vis tiek dalytis numatytaisiais gautaisiais arba atvirkščiai. Tik siuntimo teikėjams (Amazon SES) nurodomas tik `email`, todėl jų atsakymai grįžta į bendrus gautuosius.

`EmailForProfile(p)` ir `InboxForProfile(p)` grąžina veiksmingą paskyrą (pakeitimą, kitaip bendrą bloką); kiekvienas siuntimo kelias eina per `EmailForProfile`. `ConfiguredInboxes()` išvardija kiekvieną skirtingą įjungtą gautųjų dėžutę visuose profiliuose, pašalindama dublikatus pagal adresą: `delistd monitor` peržiūri kiekvieną (lygiagrečiai tik su `--watch`; kiekvienai pašto dėžutei taikomas 5 minučių peržiūros laiko limitas), o žiniatinklio sąsajos peržiūra, pakartotinė peržiūra ir perklasifikavimas apima tik aktyvaus profilio gautuosius, todėl paleiskite `monitor` visiems. `delistd profile add|edit` ir žiniatinklio profilio formos (`partials/mail-account.html`, `mailform.go`) nustato pakeitimą su tais pačiais šablonais kaip sąrankoje.

## Istorijos atskyrimas

Beveik kiekvienas `history.Store` metodas priima `profileID` ir pagal jį filtruoja. Vienas sąmoningai globalus – `GetAllBrokerResponses`, nes jis veikia vienus bendrus gautuosius.

**Bendri gautieji.** Keleto profilių bendrai naudojama pašto dėžutė gauna visų jų atsakymus kartu, todėl atsakymas priskiriamas profiliui, kuris tikrai rašė tam tarpininkui, o ne profiliui, kuris yra aktyvus peržiūrą atliekančioje sesijoje. `Store.ResolveProfileForReply(brokerID, refs)` pirmiausia ieško `removal_requests` eilutės, kurios `Message-ID` cituoja atsakymas (`In-Reply-To`, paskui `References`, neatsižvelgiant į raidžių dydį, kampiniai skliaustai ignoruojami). Tik kai nė viena neatitinka, grįžtama prie `ResolveProfileForBroker`, t. y. naujausio prašymo tam tarpininkui visuose profiliuose (paskui `default`). `inbox.RecordReply` kviečia ją kiekvienam laiškui prieš išsaugodama suklasifikuotą atsakymą. Todėl du profiliai, rašę tam pačiam tarpininkui, kiekvienas gauna savo atsakymą, kai šis cituoja jų laišką.

**Bendra dienos riba.** Teikėjo siuntimo riba priklauso paskyrai, todėl `options.daily_send_limit` skaičiuojama pagal pašto dėžutę: `Config.MailboxProfileIDs` išvardija kiekvieną profilį, siunčiantį per tą patį SMTP hostą ir naudotojo vardą (neatsižvelgiant į raidžių dydį), o `send` skaičiuoja per paskutines 24 valandas visų jų išsiųstus laiškus. Profilis su savo `mail.email` paskyra skaičiuoja tik save. Paskyros ištrynimo laiškai įskaičiuojami į tą pačią sumą. Todėl profiliai, naudojantys vieną paskyrą, dalijasi viena riba, o ne turi po vieną.

## CLI

Globali vėliavėlė `--profile <id>` eina per `resolveProfile(cfg)` ir taikoma komandoms `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` ir `mark-sent`. `profile list|add|edit|remove` valdo įrašus. Pakartotinis `init` paleidimas esamoje konfigūracijoje išsaugo profilius, pridėtus su `profile add`, ir palaiko `default` įrašą sinchronizuotą su ką tik iš naujo įvestais laukais.

## Žiniatinklio sąsaja

- Aktyvus profilis yra paprastas slapukas `delistd_profile`, o ne `SessionStore`, kuris egzistuoja tik sąrankos vedliui. `Server.activeProfile(r)` patikrina jį pagal sukonfigūruotus profilius ir grįžta prie pirmojo.
- `POST /api/profile` (`handleAPISwitchProfile`) patikrina `profile_id`, nustato slapuką ir nukreipia į tos pačios kilmės `redirect` reikšmę.
- Kiekvieno puslapio šablono duomenyse yra `Profiles`, `ActiveProfile` ir `CurrentPath`, kad naršymas galėtų atvaizduoti perjungiklį (automatiškai pateikiamas `<select>`, rodomas tik esant daugiau nei vienam profiliui) be to, kad tai turėtų prijungti kiekvienas apdorojimo kodas.
- Siuntimo užduotys turi `ProfileID`, o `JobManager.GetActive(profileID)` ir `CreateIfNoActive(total, profileID)` yra apriboti profiliu, todėl du profiliai gali siųsti vienu metu be „užduotis jau aktyvi“ konflikto.

## Profilio duomenų kelio pridėjimas

Naujas `history.Store` metodas arba žiniatinklio ar CLI kelias, liečiantis konkrečiam naudotojui skirtus duomenis, priima `profileID` ir pagal jį filtruoja, kaip ir esami. Jei duomenys gaunami iš bendrų gautųjų, savininką nustatykite su `ResolveProfileForBroker`, o ne naudokite aktyvų profilį.
