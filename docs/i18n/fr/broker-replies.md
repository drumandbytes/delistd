<!-- description: Comment traiter les réponses des courtiers en données à vos demandes de suppression : confirmations, vérifications d'identité, refus, et ce que Delistd classe automatiquement. -->

# Traiter les réponses des courtiers

Que faire lorsqu'un courtier en données répond à une demande de suppression. La plupart des réponses n'exigent aucun
changement dans le dépôt ; celles qui en exigent sont des faits propres au courtier, consignés dans `data/brokers.yaml`.

## Comment les réponses vous parviennent

Les réponses arrivent dans la boîte aux lettres depuis laquelle vous avez envoyé. `delistd monitor` récupère par IMAP les
e-mails provenant des domaines de courtiers, classe chacun d'eux (`internal/inbox/classify.go`) et écrit les
lignes de l'historique et du pipeline ; `delistd pipeline` montre ce qui demande encore une intervention humaine.
Lire la boîte de réception à la main revient au même travail, sans les écritures en base.

**Expéditeurs non vérifiés.** L'en-tête `From` peut être falsifié ; une réponse qui se lit comme un succès ou « aucune donnée détenue » n'est donc crue que lorsque le serveur de réception s'est porté garant de l'expéditeur (`dmarc=pass`, ou `dkim=pass` pour le domaine de l'expéditeur) ou lorsque la réponse cite le `Message-ID` d'un e-mail que Delistd a envoyé à ce courtier. Sinon, elle est enregistrée, marquée « needs review » avec une confiance plafonnée à 0,5, et ne fait pas avancer l'étape du pipeline ; la page Pipeline l'affiche pour que vous la lisiez. Un courrier sans en-tête `Authentication-Results` compte comme non vérifié, pas comme falsifié. Les avis de rebond subissent la même vérification : celui d'une vraie adresse de courtier sans résultat DMARC ou DKIM valide est signalé comme non vérifié et n'est jamais effacé automatiquement.

**Quel profil reçoit une réponse.** Lorsque plusieurs profils partagent une boîte aux lettres, une réponse est classée sous le profil dont l'e-mail portait le `Message-ID` qu'elle cite (`In-Reply-To` ou `References`). Une réponse qui n'en cite aucun va au profil qui a écrit le plus récemment à ce courtier.

**Limites de connexion.** `monitor` laisse à chaque boîte de réception 30 secondes pour se connecter, 60 secondes par commande IMAP et 5 minutes au total, afin qu'un serveur bloqué ne puisse pas figer une analyse.

L'état de chaque demande (envoyée, accusée de réception, confirmée, en retard) se trouve dans votre boîte aux lettres et dans l'historique
SQLite ; pas dans ce dépôt. Seuls les faits concernant le *courtier lui-même* vont dans
`data/brokers.yaml`. Voir [EU-NOTES.md](../EU-NOTES.md) pour comprendre pourquoi il n'y a pas de
fichier d'état de revue ici.

Une fois une réponse traitée, sortez-la de la boîte de réception (la corbeille convient : c'est
réversible, et rien ici ne vide la corbeille).

## Réponse → action

Les classifications correspondent à `ResponseType` dans `internal/inbox/response.go`.

| La réponse dit | Type | Action |
|---|---|---|
| Suppression effectuée / données supprimées / « nous ne détenons plus vos données » | `success` | aucune : archivez le message |
| « Aucune fiche / aucune correspondance pour vous » d'un courtier authentique | `no_data_held` (No data held) | aucune : c'est toujours un vrai courtier, une future collecte peut vous inscrire de nouveau |
| « Nous ne sommes pas un courtier en données » / « B2B uniquement, hors périmètre » | `rejected` | supprimez l'entrée de `data/brokers.yaml`, puis vérifiez le plancher de comptage (ci-dessous) |
| « Nous ne traiterons pas cela par e-mail - utilisez notre formulaire web / portail » | `form_required` | mettez `email: ""`, définissez/actualisez `opt_out_url` avec le formulaire indiqué, ajoutez une ligne `notes:` datée |
| « Nous ne détenons des données que pour le pays X ; cessez de nous envoyer des demandes d'ailleurs » | - | définissez `countries: [XX]` (code ISO) et ajoutez une ligne `notes:` datée ; supprimez plutôt l'entrée s'ils demandent le retrait |
| N'agira pas sans pièce d'identité officielle | - | définissez `category: requires-id`, ajoutez une ligne `notes:` datée (les utilisateurs excluent cette catégorie en bloc) |
| Lien de confirmation / d'identité sur lequel cliquer | `confirmation_required` | cliquez dessus (ou exécutez `delistd confirm`) : aucune modification de données. `confirm` n'ouvre que des liens `https` sur le domaine du courtier lui-même |
| Rebond / adresse morte | `bounced` | `delistd mark-bounced <id>`, ou mettez `email: ""` + note datée à la main. Ne supprimez jamais un vrai courtier à cause d'un rebond : `MarkEmailUnreachable` dans `internal/broker/broker.go` existe pour que la fiche survive jusqu'à une adresse fonctionnelle ultérieure |
| Refus fondé sur une véritable exemption légale (FCRA / GLBA / DPPA), impasse réelle | `rejected` | mettez `email: ""`, ajoutez une ligne `notes:` datée citant le fondement ; conservez la ligne (voir l'entrée `goodhire`) |

Une réponse `no_data_held` n'exige aucune action, mais vérifiez-la d'abord : la demande ne passe à « No data held » que lorsque la réponse est sûre (au moins 0,7) et non signalée pour revue. Les objets de message comme « not found » ou « no record » ne comptent pas à eux seuls comme des refus ; c'est le corps du message qui décide. Utilisez l'action de reclassification (`monitor --reclassify`) sur une réponse plus ancienne qui apparaît encore comme `rejected` et se lit comme une absence de fiche. Les réponses conditionnelles et les demandes de vérification d'identité nécessitent toujours une revue.

La reclassification travaille à partir du texte enregistré, sans récupérer de courrier. Elle ne clôt la demande en cours et les tâches en attente devenues obsolètes que lorsque la dernière réponse est sûre, et conserve les demandes et tâches plus récentes, le travail terminé ou ignoré, la progression manuelle du pipeline, les messages d'origine et les notes de tâche.

« Supprimer l'entrée » ou « vider l'e-mail » relève du jugement : supprimez lorsque
l'entreprise n'est réellement pas un courtier et qu'il n'y a rien à retrouver ; videz l'e-mail et
ajoutez une note lorsque c'est un courtier que vous ne pouvez simplement pas joindre par e-mail, ou une impasse qui mérite d'être
gardée en mémoire.

## Modifier `data/brokers.yaml`

- **Notes datées** : `notes: '<résumé> (YYYY-MM-DD): <détail, citant la réponse si utile>'`. Ajoutez à une note existante plutôt que de remplacer son historique.
- **Commits** : autant que possible, le changement d'une seule entrée par commit, avec le scope `fix(brokers):` ou `chore(brokers):`. Conventional Commits ; release-please les lit.
- **Fichiers générés** : `site/data/brokers.json` et `site/data/guides.json` sont produits par `delistd guides` et ignorés par git ; Hugo construit les pages de guides à partir d'eux (`site/content/brokers/_content.gotmpl`). Ne les régénérez pas pour une modification de données.
- **Plancher de comptage** : après tout ajout/suppression, exécutez `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, le site web et la page de configuration web affirment tous « 1,300+ » : gardez le nombre réel à 1 300 ou plus, ou corrigez-les tous ([auditing.md](auditing.md#the-public-count-claim)). La CI de `internal/broker` échoue aussi en dessous de `MinSaneBrokerCount` (200).
