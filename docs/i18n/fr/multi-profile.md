<!-- description: Envoyez et suivez des demandes de suppression pour plusieurs personnes depuis une seule installation de Delistd, avec un historique entièrement séparé par profil. -->

# Plusieurs profils

Une même installation peut envoyer et suivre des demandes de suppression pour plusieurs identités (un conjoint, un membre de la famille) à partir de la même config, de la même liste de courtiers et de la même boîte de réception, l'historique, l'état du pipeline et les tâches d'envoi de chaque profil restant séparés. La plupart des installations n'ont besoin que du profil créé par `delistd init` ; tout ce qui suit compte dès que vous exécutez `delistd profile add`.

Une installation à un seul profil n'a besoin d'aucun changement. `config.Load` déplace un ancien bloc `profile:` de niveau supérieur (antérieur à 0.11) dans `profiles:` avec `id: default` et conserve l'original sous `config.yaml.1x.bak`. Dans l'historique, une colonne `profile_id TEXT NOT NULL DEFAULT 'default'` a été ajoutée à `removal_requests`, `broker_responses` et `pending_tasks`, ce qui renseigne toutes les anciennes lignes ; `TestMigrationBackfillsExistingRowsToDefaultProfile` le vérifie.

## Config

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` est la liste résolue (un `default` vide avant la configuration) ; `PrimaryProfile()` est l'entrée `default`, sinon la première, et c'est celle que modifie `init`.
- `GetProfile(id)` en résout un : un `id` vide avec un seul profil désigne ce profil, un `id` vide avec plusieurs est une erreur qui liste les identifiants (c'est pourquoi `--profile` est « obligatoire en cas d'ambiguïté »), et un `id` non vide correspond sans tenir compte de la casse ou produit une erreur.
- `Validate()` vérifie chaque profil (identifiants uniques sans tenir compte de la casse, nom et e-mail obligatoires).

Le code se trouve dans `internal/config/profiles.go` et `mail.go`.

### Comptes de messagerie par profil

Par défaut, chaque profil partage les blocs `email:` (SMTP) et `inbox:` (IMAP) de niveau supérieur. Un profil peut définir à la place son propre bloc `mail:`, afin que les demandes de chaque personne ne s'accumulent pas sur une seule adresse, ce qui abaisse les limites d'envoi par courtier et facilite l'attribution des réponses ([#75](https://github.com/drumandbytes/delistd/issues/75)) :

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

Chaque champ est facultatif : un profil peut envoyer depuis son propre compte tout en partageant la boîte de réception par défaut, ou l'inverse. Les fournisseurs d'envoi seul (Amazon SES) n'ont que `email`, de sorte que leurs réponses retombent sur la boîte de réception partagée.

`EmailForProfile(p)` et `InboxForProfile(p)` renvoient le compte effectif (le remplacement, sinon le bloc partagé) ; tous les chemins d'envoi passent par `EmailForProfile`. `ConfiguredInboxes()` liste chaque boîte de réception activée distincte parmi les profils, dédoublonnée par adresse : `delistd monitor` analyse chacune (en parallèle uniquement avec `--watch`), tandis que l'analyse, la réanalyse et la reclassification de l'interface web ne couvrent que la boîte du profil actif ; exécutez donc `monitor` pour toutes. `delistd profile add|edit` et les formulaires de profil web (`partials/mail-account.html`, `mailform.go`) définissent le remplacement avec les mêmes préréglages que la configuration.

## Cloisonnement de l'historique

Presque toutes les méthodes de `history.Store` prennent un `profileID` et filtrent dessus. L'une est volontairement globale, `GetAllBrokerResponses`, car elle agit sur la boîte de réception partagée.

**Boîte de réception partagée.** Une boîte partagée par plusieurs profils contient toutes leurs réponses ensemble, de sorte qu'une réponse est attribuée au profil qui a réellement écrit à ce courtier, et non au profil actif dans la session qui effectue l'analyse. `Store.ResolveProfileForBroker(brokerID)` trouve la ligne `removal_requests` la plus récente pour ce courtier parmi tous les profils (en se rabattant sur `default`), et `inbox.RecordReply` l'appelle pour chaque e-mail avant de stocker la réponse classée.

## CLI

L'option globale `--profile <id>` passe par `resolveProfile(cfg)` et s'applique à `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` et `mark-sent`. `profile list|add|edit|remove` gèrent les entrées. Relancer `init` sur une config existante conserve les profils ajoutés avec `profile add`, et maintient une entrée `default` synchronisée avec les champs que vous venez de ressaisir.

## Interface web

- Le profil actif est un simple cookie, `delistd_profile`, et non le `SessionStore`, qui n'existe que pour l'assistant de configuration. `Server.activeProfile(r)` le valide par rapport aux profils configurés et se rabat sur le premier.
- `POST /api/profile` (`handleAPISwitchProfile`) valide `profile_id`, définit le cookie et redirige vers une valeur `redirect` de même origine.
- Les données de modèle de chaque page contiennent `Profiles`, `ActiveProfile` et `CurrentPath`, de sorte que la navigation peut afficher le sélecteur (un `<select>` à envoi automatique, affiché seulement avec plus d'un profil) sans que chaque gestionnaire ait à le brancher.
- Les tâches d'envoi portent `ProfileID`, et `JobManager.GetActive(profileID)` et `CreateIfNoActive(total, profileID)` sont limités au profil, de sorte que deux profils peuvent envoyer en même temps sans conflit « tâche déjà active ».

## Ajouter un chemin de données par profil

Une nouvelle méthode de `history.Store`, ou un nouveau chemin web ou CLI qui touche des données propres à l'utilisateur, prend un `profileID` et filtre dessus, comme les existants. Si les données proviennent de la boîte de réception partagée, déterminez le propriétaire avec `ResolveProfileForBroker` plutôt que d'utiliser le profil actif.
