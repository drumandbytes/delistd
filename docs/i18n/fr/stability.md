<!-- description: Ce que la gestion sémantique des versions de Delistd garantit en 1.x : la config, la CLI, les données et la surface d'API qui ne casseront pas entre versions mineures. -->

# Stabilité et gestion des versions

Delistd suit le [versionnage sémantique](https://semver.org/). Un changement susceptible de casser une installation fonctionnelle exige une nouvelle version majeure ; les nouvelles fonctionnalités arrivent dans les versions mineures, et les corrections et mises à jour de la liste des courtiers dans les versions de correctif.

Cette page définit ce qu'est une « installation fonctionnelle ».

## Stable : ne cassera pas au sein d'une version majeure

- **`config.yaml`** : chaque clé du schéma décrit dans [configuration.md](configuration.md#every-key) et [commands.md](commands.md#configuration), y compris `social.*`, `inbox.account_replies` et `options.no_local_law`. Une config qui fonctionne en 3.0 continue de se charger et de se comporter de la même façon sur toutes les 3.x. Les nouvelles clés sont facultatives et prennent par défaut l'ancien comportement ; `inbox.auth_server_id` est l'une de ces clés additives. Les anciens formats se chargent toujours et sont réécrits sous la forme actuelle à la prochaine sauvegarde :
  - les formats 1.x sont migrés au premier chargement (l'original est conservé sous `config.yaml.1x.bak`) : le bloc `profile:` de niveau supérieur antérieur à 0.11 devient `profiles: [{id: default}]`, et un `country` en texte libre devient un code ISO
  - `email.provider` n'est plus lu ; il disparaît à la prochaine sauvegarde
  - `smtp.use_tls` peut être défini explicitement
  - les clés supprimées comme `pipeline.auto_confirm` sont ignorées
- **Commandes et options de la CLI** affichées par `delistd --help` et `delistd <command> --help` :
  - Les noms, les arguments et la signification restent les mêmes.
  - Codes de sortie : 0 signifie succès et non nul signifie échec. Deux options s'en servent délibérément : `delistd update --check` sort avec 1 lorsqu'une mise à jour est disponible, et `audit-brokers --fail-on-dead` sort avec un code non nul lorsqu'un courtier est mort. `fill` et `confirm` sortent avec un code non nul lorsque tous les éléments d'une exécution ont échoué, et `delistd update` sort avec un code non nul lorsqu'il refuse une liste dans laquelle plus de 20 % des entrées ont changé d'e-mail, d'`opt_out_url`, de domaine de site web ou d'id (`--force` l'applique).
  - Une option retirée continue de fonctionner, avec un avertissement d'obsolescence, jusqu'à la prochaine version majeure. (`monitor --once` a été retirée en 1.x et supprimée en 2.0 ; `auto --once` est une option différente et actuelle.)
- **`history.db`** : les mises à niveau migrent automatiquement au premier lancement, sans étape manuelle. Les colonnes sont uniquement ajoutées ; `broker_responses.reviewed`, `broker_responses.unverified` et `removal_requests.minimal` (0 pour les lignes antérieures à son existence) sont de tels ajouts. Revenir à une version plus ancienne après une mise à niveau n'est pas pris en charge.
- **Format de `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes`, et les champs facultatifs `countries`, `language` et `search_url`) : `delistd update` sur toute version 3.x récupère la liste actuelle depuis `main`, de sorte que le format ne peut que gagner des champs facultatifs. Un `id` correspond à `[A-Za-z0-9][A-Za-z0-9._-]*` (ceux qui sont livrés sont en minuscules) ; le nom du fichier de brouillon et de capture d'écran d'un id comportant des majuscules est l'id en minuscules suivi d'un court hachage. Vos propres listes `options.broker_file` restent valides.
- **Noms des champs de `delistd export --format json`** : des champs peuvent être ajoutés, jamais renommés ni supprimés. Les outils qui traitent le rapport de preuves peuvent s'y fier. La 1.3 a ajouté `pipeline_set_by` ainsi que la réponse et la valeur de pipeline `no_data_held` ; chaque demande porte `minimal` (indique si la lettre a été envoyée avec `minimal_details` ; false pour les anciennes lignes) ; les consommateurs doivent ignorer les valeurs qu'ils ne connaissent pas.

## Non couvert : peut changer dans n'importe quelle version

- L'interface web : ses pages, ses routes, ses points d'accès HTMX et sa mise en page. C'est une interface locale, pas une API.
- La sortie de la CLI destinée aux humains : tableaux, émojis et formulations. Utilisez `export --format json` pour tout ce qui est lu par une machine.
- La formulation des lettres de demande de suppression et de plainte et de leurs traductions, ainsi que les textes traduits de l'interface web. Elle est améliorée à mesure que les réponses des courtiers nous apprennent ce qui fonctionne.
- `delistd mcp` (le serveur MCP, les noms et arguments de ses outils, et ses sous-commandes `approve`/`pending`). Il est expérimental et hors du contrat de stabilité tant qu'il n'y est pas intégré.
- Le contenu des listes de courtiers, de `data/social.yaml` (la liste de contrôle de suppression de comptes), de `data/authorities.yaml` et des préréglages de fournisseurs de messagerie dans la configuration. Les préréglages ne font que pré-remplir des champs, de sorte qu'un préréglage modifié ne change jamais une config enregistrée.
- Les commandes cachées, comme `guides`, le générateur de pages du site web du projet.
- Les paquets Go sous `internal/`. Delistd est un programme, pas une bibliothèque.

## Ce qui disparaît dans Delistd 4.0

Ces éléments fonctionnent encore en 3.x. Delistd affiche une note pour chacun, et seulement lorsqu'il concerne votre installation (la page Paramètres affiche aussi le premier et le troisième). Une installation déjà à jour ne voit rien.

- **`global` à côté d'autres régions** dans `options.regions` ou `--region`, par exemple `[eu, global]`. Aujourd'hui, `global` fait correspondre la liste à tous les courtiers. En 4.0, ce n'est plus le cas : `[eu, global]` se comporte comme `[eu]`. `[global]` seul ne sélectionne que les courtiers globaux. Retirez `global` si vous ne visiez que l'UE ; les courtiers globaux sont déjà inclus pour n'importe quel ensemble de régions, et une liste vide signifie toujours tout le monde.
- **Les fichiers de config 1.x et l'ancien nom Eraser.** 4.0 cesse de convertir un `config.yaml` 1.x (tout chargement en 3.x le fait déjà et conserve `config.yaml.1x.bak`), cesse de lire un mot de passe de messagerie scellé sous l'ancienne clé `eraser/config-secret/v1` et cesse de détecter une planification du système installée sous le nom Eraser. Un chargement en 3.x réenregistre seul un tel mot de passe sous la clé actuelle ; s'il n'y parvient pas (config en lecture seule ou protégée par phrase secrète), saisissez de nouveau le mot de passe dans les Paramètres ou avec `delistd init`. Remplacez une ancienne planification avec `delistd schedule install`.
- **Le répertoire de données `~/.eraser`.** 4.0 ne cherche que dans `~/.delistd`. Si la note indique que vos données se trouvent dans `~/.eraser`, exécutez `mv ~/.eraser ~/.delistd`.
- **Les anciens noms de commandes.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. Les anciens noms font la même chose jusqu'à ce que la 4.0 les supprime ; modifiez-les dans vos scripts. `audit-brokers` et `validate-brokers` ne disparaissent pas : elles ne figurent simplement plus dans `--help`.

## Le renommage Eraser → Delistd

Le projet a été renommé d'Eraser en Delistd en 2.3. Tous les anciens noms ont continué de fonctionner tout au long de la 2.x. La 3.0 a supprimé la commande `eraser`, les variables d'environnement `ERASER_*` et l'étiquette d'image `ghcr.io/drumandbytes/eraser` ; [upgrading-to-3.0.md](upgrading-to-3.0.md) liste ce qu'il faut changer. Deux redirections subsistent : `eraser.drumandbytes.dev` vers `delistd.dev` (chemin conservé) et le cask Homebrew `eraser`, que le tap renomme en `delistd`.

L'ancien chemin de module Go `github.com/drumandbytes/eraser/cmd/eraser@latest` n'a jamais fonctionné pour la 2.x (Go ignore les étiquettes v2+ sans suffixe de module `/v2`) et, sous l'ancien chemin, il installait discrètement la v1.8.0. Utilisez `@main`, Homebrew, Docker ou un téléchargement de version. Il n'existe aucune redirection pour les chemins de modules Go.

Ce qui a changé de nom et la façon dont les installations existantes migrent figurent dans [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
