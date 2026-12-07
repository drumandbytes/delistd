<!-- description: Chaque commande, option et clé de config.yaml de Delistd : envoi des demandes de suppression, surveillance de votre boîte de réception et exécution de l'interface web locale. -->

# Commandes et configuration

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Commandes

Toutes les commandes, sauf `profile`, `add-broker` et `list-brokers`, acceptent un `--profile <id>` global ; omettez-le avec un seul profil, il devient obligatoire dès qu'il y en a plusieurs ([multi-profile.md](multi-profile.md)). `--config <path>` et `--brokers <path>` sont aussi globaux.

| Commande | Ce qu'elle fait |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | L'interface web (ce que lance un double-clic sur le binaire). `--listen` et `--allowed-hosts` servent aux conteneurs et aux réseaux locaux ([docker.md](docker.md)) |
| `init` | Configuration interactive |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Envoie les demandes de suppression ; `--manual` parcourt la liste pour que vous envoyiez chacune vous-même |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Génère les e-mails, sur la sortie standard ou un `.eml` par courtier |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Enregistre une demande envoyée à la main |
| `monitor [--days 7] [--watch] [--reclassify]` | Analyse la boîte de réception à la recherche de réponses ; `--reclassify` relance le classificateur sur toutes les réponses enregistrées |
| `status [--limit 50]` / `pipeline` | Historique et statistiques ; quels courtiers nécessitent un suivi |
| `confirm` / `fill` | Clique sur les liens de confirmation des e-mails des courtiers ; remplit les formulaires de désinscription avec un navigateur. `DELISTD_CHROME_URL=http://host:9222` se connecte à un Chrome existant ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Rapport de preuves pour une plainte auprès d'une autorité de protection des données ou de noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Rédige une plainte au titre de l'article 77 du RGPD par responsable du traitement hors délai (ou ceux que vous nommez), dans la langue de l'autorité (24 langues ; `--lang en` force l'anglais). Fichiers texte, mode 0600 ; autorités RGPD/RGPD britannique uniquement |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | La liste des courtiers, sans ceux qui ne traitent que d'autres pays que celui de votre profil |
| `add-broker` | Ajoute un courtier de votre choix |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Corrige l'historique lorsqu'un e-mail a rebondi ; repère et efface les adresses qui rebondissent |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Vérification MX et de disponibilité du site web ; `--fix` efface les domaines d'e-mail morts |
| `validate-brokers [file]` | Contrôle structurel (identifiants, noms, régions, e-mails, URL ; code de sortie non nul en cas de problème) ; sans argument, vérifie les deux listes intégrées |
| `update-brokers [--check]` | Récupère la dernière liste (conditionnel ; écrit `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Cycle sans surveillance : envoie ce qui est dû pour chaque profil, puis analyse les boîtes de réception |
| `schedule install\|remove\|status` | Fait exécuter `auto --once` toutes les 6 heures par launchd ou systemd |
| `passphrase set\|clear` | Verrou supplémentaire sur les mots de passe de messagerie stockés ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Profils nommés |
| `oauth login [--client-id ID] [--email ADDRESS]` | Se connecte à Outlook.com avec un code d'appareil et l'enregistre comme compte d'envoi et de boîte de réception ([outlook.md](outlook.md)) ; nécessite une config existante. Utilise l'application Microsoft partagée de Delistd, sauf indication contraire de `--client-id`, d'un `client_id` de la config ou de `DELISTD_OAUTH_CLIENT_ID` |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Serveur MCP local sur stdio (expérimental) ; approuve ou liste les lots de l'agent ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Mainteneur : écrit les données à partir desquelles le site web construit ses pages de guides |

**Liste des courtiers.** Elle est intégrée au binaire. Pour `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` et `serve`, l'ordre est : `--brokers <path>`, puis `options.broker_file`, puis `options.broker_list: verified` (la liste plus petite issue de registres, `data/brokers-verified.yaml`), puis `~/.delistd/brokers.yaml` (issu de `update-brokers`), puis la liste complète intégrée. `send --list full|verified` remplace `options.broker_list` pour une exécution. Les autres commandes (`audit-brokers`, `guides`, `list-brokers`) utilisent toujours la liste complète. `add-broker` et `cleanup-bounces` modifient `./data/brokers.yaml` dans une copie des sources (ou le fichier `--brokers`) ; une copie installée écrit vos propres entrées dans `~/.delistd/brokers.local.yaml`, fusionné par-dessus la liste utilisée (même id : la vôtre l'emporte) et jamais touché par `update-brokers`. Un `cleanup-bounces --remove` installé (et le Clear de l'interface web) n'enregistre que l'adresse qui a rebondi, dans `~/.delistd/dead-emails.yaml` : tout courtier dont l'e-mail actuel y figure est chargé avec l'e-mail effacé et une note datée, et le reste de l'entrée continue de suivre les mises à jour de la liste ; si une liste ultérieure donne à ce courtier une nouvelle adresse, la nouvelle est utilisée. Les anciennes versions copiaient l'entrée effacée entière dans `brokers.local.yaml` ; le chargement de la liste transforme ces copies non modifiées en entrées de `dead-emails.yaml` et laisse intact tout ce que vous avez modifié.

**Options de sélection.** `--region` et `--category` se répètent ou acceptent des virgules sur `send`, `draft`, `mark-sent`, `list-brokers` et `audit-brokers` (les valeurs sont combinées par OU au sein d'une option, par ET entre options) ; `send` accepte aussi `--broker` et `--exclude`. `--status eligible` (la valeur par défaut) signifie jamais envoyé, en échec, ou dernier succès il y a au moins 25 jours.

**Automatisation.** `auto --once` exécute un cycle ; sans lui, `auto` boucle toutes les `--every` (minimum 1 h) au premier plan et refuse de démarrer tant que la tâche du système est installée. `schedule install` écrit un agent launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, sortie dans `auto.log` à côté de la config) ou un minuteur utilisateur systemd (`delistd-auto.timer`, sortie dans le journal) qui exécute `auto --once --config <abs path>` à 00:07, 06:07, 12:07 et 18:07 ; les créneaux manqués s'exécutent au réveil. C'est toutes les 6 heures, et non une fois par jour, car `daily_send_limit` est une fenêtre glissante de 24 h : une exécution exactement 24 h plus tard trouverait le plafond encore atteint. Tous les modes partagent `auto.lock` dans le dossier de config, de sorte que les cycles ne se chevauchent jamais, et écrivent le dernier résultat dans `auto-state.json` (affiché par `schedule status`).

La carte Settings → Automation de l'interface web fait la même chose sans terminal : installer ou supprimer la tâche du système, activer le planificateur intégré (`schedule.enabled` : tant que `serve` est ouvert, il exécute `auto --once` comme processus enfant toutes les 6 heures), ou lancer un cycle immédiatement. Elle couvre tous les profils. « Send all » refuse tant qu'un cycle détient le verrou, et une tâche mise en pause par le plafond quotidien puis reprise au démarrage ignore les courtiers auxquels un envoi a été fait depuis sa pause.

**Équivalents dans l'interface web.** `export` correspond à History → Export evidence ; `complaint` à History → Complaint letters (un .zip, mêmes règles de langue) ; `mark-bounced` au lien « bounced? » à côté d'un statut Sent sur Brokers ; `update-brokers` à Settings → Broker List (il recharge aussi la liste du serveur en cours d'exécution) ; `add-broker` à Brokers → + Add broker. La maintenance de la liste partagée (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) et l'automatisation du navigateur (`fill`, `confirm`) restent réservées à la CLI. La correspondance complète : [ui-cli-parity.md](ui-cli-parity.md).

## Configuration

`delistd mcp` partage la configuration, la liste des courtiers, les profils et l'historique de l'interface web ; les lots ne démarrent qu'après votre approbation ([mcp.md](mcp.md)). Il est expérimental et hors du contrat de stabilité ([stability.md](stability.md)).

La configuration utilisateur est stockée dans `~/.delistd/config.yaml` (voir `config.example.yaml` pour le schéma complet). Sections principales :

- `profiles` : une entrée par personne : `id` (stable, stocké dans l'historique, `default` pour celui que crée `delistd init`) + nom/adresse/e-mail + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` pour retrouver les fiches indexées sous d'anciennes identités (modifiables dans `delistd init` / `delistd profile edit` et dans le formulaire de profil web, un par ligne). Chaque entrée peut définir ses propres `mail.email`/`mail.inbox` pour envoyer/surveiller via un compte dédié plutôt que les blocs partagés ci-dessous ; voir [multi-profile.md](multi-profile.md). `passphrase_protected` (au niveau supérieur) est défini par `delistd passphrase set` et marque les mots de passe de messagerie comme protégés par phrase secrète. `country` est un code ISO 3166-1 alpha-2 (`init` et le formulaire web acceptent un nom et enregistrent le code). Une config 1.x (bloc `profile:` de niveau supérieur, pays en texte libre, `email.provider`) est migrée au premier chargement et l'original est sauvegardé avec les mots de passe effacés
- `email` : `from` + `smtp` (`host`, `port`, `username`, `password`). TLS est activé par défaut : port 465 = TLS implicite, tout autre port = STARTTLS obligatoire ; `use_tls: false` n'est accepté que sans `username` (un relais local). Les hôtes de bouclage (Proton Mail Bridge) ignorent la vérification du certificat. `provider:` est facultatif (seul `smtp` est accepté). Les préréglages de configuration se trouvent dans `internal/config/providers.go`
- `options` : `template` (`gdpr`/`ccpa`/`generic`, ou `custom` pour utiliser votre propre texte `custom_template` : modèle Go avec les champs intégrés, première ligne facultative `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (chemin vers votre propre liste), `regions`, `excluded_brokers`, `excluded_categories` (ignore tous les courtiers d'une catégorie, par exemple `requires-id`), `send_mode` (`manual` = Delistd n'envoie jamais ; génération avec `draft` / `send --manual`, enregistrement avec `mark-sent` ; aucun bloc `email:` nécessaire)
- `email.smtp` / `inbox` acceptent aussi `auth: oauth2` et `client_id` pour Outlook.com, écrits par `delistd oauth login` (le jeton d'actualisation est conservé, chiffré, dans `password`). Voir [outlook.md](outlook.md)
- `inbox` : paramètres IMAP (`provider` = un identifiant de préréglage qui remplit `server`/`port`, ou définissez-les directement ; 993 = TLS, autres ports = STARTTLS), pour `monitor`/`pipeline`/l'analyse de boîte de réception de l'interface web. Partagé par défaut entre tous les profils qui ne définissent pas leur propre `mail.inbox` (voir [multi-profile.md](multi-profile.md#shared-inbox)) ; `monitor` analyse chaque boîte distincte en une exécution, l'analyse/réanalyse de l'interface web uniquement la boîte propre au profil actif
- `pipeline` : paramètres d'automatisation du navigateur pour `fill`
- `schedule` : `enabled: true` fait exécuter un cycle automatisé toutes les 6 heures par un `delistd serve` en cours (le recours intégré lorsque la tâche du système créée par `schedule install` n'est pas configurée ; ignoré tant qu'elle l'est). Se règle aussi depuis la carte Settings → Automation de l'interface web
