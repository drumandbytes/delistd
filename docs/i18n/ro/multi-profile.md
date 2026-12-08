<!-- description: Trimiteți și urmăriți cereri de ștergere pentru mai multe persoane dintr-o singură instalare Delistd, cu istoric complet separat pentru fiecare profil. -->

# Profiluri multiple

O singură instalare poate trimite și urmări cereri de ștergere pentru mai multe identități (un soț/o soție, o rudă) folosind aceeași configurație, aceeași listă de brokeri și aceeași căsuță de e-mail, istoricul, starea fluxului și joburile de trimitere ale fiecărui profil fiind păstrate separat. Majoritatea instalărilor au nevoie doar de profilul creat de `delistd init`; tot ce urmează contează abia după ce rulați `delistd profile add`.

O instalare cu un singur profil nu necesită nicio modificare. `config.Load` mută un bloc `profile:` vechi, de la nivelul superior (dinainte de 0.11), în `profiles:` ca `id: default` și păstrează originalul ca `config.yaml.1x.bak`. În istoric, o coloană `profile_id TEXT NOT NULL DEFAULT 'default'` a fost adăugată la `removal_requests`, `broker_responses` și `pending_tasks`, ceea ce completează retroactiv fiecare rând vechi; `TestMigrationBackfillsExistingRowsToDefaultProfile` verifică acest lucru.

## Configurare

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` este lista rezolvată (un `default` gol înainte de configurare); `PrimaryProfile()` este intrarea `default`, altfel prima, și este cea pe care o editează `init`.
- `GetProfile(id)` rezolvă una: un `id` gol cu un singur profil este acel profil, un `id` gol cu mai multe este o eroare care listează ID-urile (de aceea `--profile` este „obligatoriu dacă este ambiguu”), iar un `id` nevid se potrivește fără a ține cont de majuscule sau dă eroare.
- `Validate()` verifică fiecare profil (ID-uri unice, fără a ține cont de majuscule, nume și e-mail obligatorii).

Codul se află în `internal/config/profiles.go` și `mail.go`.

### Conturi de e-mail pe profil

Implicit, fiecare profil partajează blocurile `email:` (SMTP) și `inbox:` (IMAP) de la nivelul superior. Un profil poate seta în schimb propriul bloc `mail:`, astfel încât cererile fiecărei persoane să nu se adune pe o singură adresă, ceea ce scade limitele de trimitere per broker și face răspunsurile mai ușor de atribuit ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Oricare dintre câmpuri este opțional: un profil poate trimite din propriul cont și poate totuși să partajeze căsuța implicită sau invers. Furnizorii doar pentru trimitere (Amazon SES) primesc doar `email`, așa că răspunsurile lor revin la căsuța partajată.

`EmailForProfile(p)` și `InboxForProfile(p)` returnează contul efectiv (suprascrierea, altfel blocul partajat); fiecare cale de trimitere trece prin `EmailForProfile`. `ConfiguredInboxes()` listează fiecare căsuță activată distinctă din toate profilurile, deduplicată după adresă: `delistd monitor` le scanează pe fiecare (concurent doar cu `--watch`; fiecare căsuță are un timp limită de scanare de 5 minute), în timp ce scanarea, rescanarea și reclasificarea din interfața web acoperă doar căsuța profilului activ, deci rulați `monitor` pentru toate. `delistd profile add|edit` și formularele de profil din interfața web (`partials/mail-account.html`, `mailform.go`) setează suprascrierea cu aceleași presetări ca la configurare.

## Delimitarea istoricului

Aproape fiecare metodă `history.Store` primește un `profileID` și filtrează după el. Una este globală în mod deliberat, `GetAllBrokerResponses`, deoarece acționează asupra unicei căsuțe partajate.

**Căsuță partajată.** O căsuță partajată de mai multe profiluri conține împreună toate răspunsurile lor, așa că un răspuns este atribuit profilului care a trimis efectiv e-mail acelui broker, nu profilului activ în sesiunea care face scanarea. `Store.ResolveProfileForReply(brokerID, refs)` caută mai întâi rândul din `removal_requests` al cărui `Message-ID` este citat de răspuns (`In-Reply-To`, apoi `References`, fără a ține cont de majuscule și ignorând parantezele unghiulare). Doar când niciunul nu se potrivește revine la `ResolveProfileForBroker`, cea mai recentă cerere către acel broker din toate profilurile (apoi `default`). `inbox.RecordReply` îl apelează pentru fiecare e-mail înainte de a salva răspunsul clasificat. Două profiluri care au scris aceluiași broker primesc astfel fiecare răspunsul propriu, când acesta citează mesajul lor.

**Limita zilnică comună.** Limita de trimitere a furnizorului aparține contului, așa că `options.daily_send_limit` este numărată per căsuță: `Config.MailboxProfileIDs` listează toate profilurile care trimit prin același host SMTP și același nume de utilizator (fără a ține cont de majuscule), iar `send` numără ultimele 24 de ore de trimiteri ale tuturor. Un profil cu propriul cont `mail.email` se numără doar pe sine. E-mailurile de ștergere a contului intră în același total. Profilurile care împart un cont împart, deci, o singură limită, nu câte una.

## CLI

Opțiunea globală `--profile <id>` trece prin `resolveProfile(cfg)` și se aplică la `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` și `mark-sent`. `profile list|add|edit|remove` gestionează intrările. Rularea din nou a `init` pe o configurație existentă păstrează profilurile adăugate cu `profile add` și ține o intrare `default` sincronizată cu câmpurile pe care tocmai le-ați reintrodus.

## Interfața web

- Profilul activ este un cookie simplu, `delistd_profile`, nu `SessionStore`, care există doar pentru expertul de configurare. `Server.activeProfile(r)` îl validează în raport cu profilurile configurate și revine la primul.
- `POST /api/profile` (`handleAPISwitchProfile`) validează `profile_id`, setează cookie-ul și redirecționează către o valoare `redirect` de aceeași origine.
- Datele șablonului fiecărei pagini conțin `Profiles`, `ActiveProfile` și `CurrentPath`, astfel încât navigarea să poată afișa comutatorul (un `<select>` cu trimitere automată, afișat doar cu mai mult de un profil) fără ca fiecare handler să îl conecteze.
- Joburile de trimitere poartă `ProfileID`, iar `JobManager.GetActive(profileID)` și `CreateIfNoActive(total, profileID)` sunt delimitate pe profil, astfel încât două profiluri pot trimite în același timp fără un conflict de tipul „job already active”.

## Adăugarea unei căi de date pe profil

O metodă nouă `history.Store` sau o cale nouă din web ori din CLI care atinge date specifice utilizatorului primește un `profileID` și filtrează după el, la fel ca cele existente. Dacă datele provin din căsuța partajată, rezolvați proprietarul cu `ResolveProfileForBroker`, în loc să folosiți profilul activ.
