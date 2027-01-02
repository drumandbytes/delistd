<!-- description: Comment traiter les réponses des courtiers en données à vos demandes de suppression : confirmations, vérifications d'identité, refus, et ce que Delistd classe automatiquement. -->

# Traiter les réponses des courtiers

Que faire lorsqu'un courtier en données répond à une demande de suppression. La plupart des réponses n'exigent aucun
changement dans le dépôt ; celles qui en exigent sont des faits propres au courtier, consignés dans `data/brokers.yaml`.

## Comment les réponses vous parviennent

Les réponses arrivent dans la boîte aux lettres depuis laquelle vous avez envoyé. `delistd monitor` récupère par IMAP les
e-mails provenant des domaines de courtiers, classe chacun d'eux (`internal/inbox/classify.go`) et écrit les
lignes de l'historique et du pipeline ; `delistd pipeline` montre ce qui demande encore une intervention humaine.
Lire la boîte de réception à la main revient au même travail, sans les écritures en base.

L'état de chaque demande (envoyée, accusée de réception, confirmée, en retard) se trouve dans votre boîte aux lettres et dans l'historique
SQLite ; pas dans ce dépôt. Seuls les faits concernant le *courtier lui-même* vont dans
`data/brokers.yaml`. Voir [EU-NOTES.md](../EU-NOTES.md) pour comprendre pourquoi il n'y a pas de
fichier d'état de revue ici.

**Expéditeurs non vérifiés.** L'en-tête `From` peut être falsifié ; une réponse qui se lit comme un succès ou « aucune donnée détenue » n'est donc crue que lorsque le serveur de réception s'est porté garant de l'expéditeur (`dmarc=pass`, ou `dkim=pass` pour le domaine de l'expéditeur) ou lorsque la réponse cite le `Message-ID` d'un e-mail que Delistd a envoyé à ce courtier. Sinon, elle est retenue : enregistrée avec la mention « À vérifier » et une confiance plafonnée à 0,5, sans modification du statut de la demande ; la page Pipeline l'affiche pour que vous la lisiez. L'en-tête `Authentication-Results` n'est cru que lorsque son authserv-id correspond au domaine de l'hôte de la boîte de réception, à un fournisseur connu ou à `inbox.auth_server_id`, et DKIM doit être signé par le domaine de l'expéditeur (`header.d` ; `header.i` seulement en repli ; alignement relâché). Un courrier sans en-tête fiable compte comme non vérifié, pas comme falsifié. « Marquer comme examiné » retire le signalement et, pour une réponse de succès ou d'absence de données, applique le statut ; une réponse examinée n'est plus signalée par une réanalyse ni par `monitor --reclassify`. Les avis de rebond subissent la même vérification, et un rebond qui cite un `Message-ID` envoyé par Delistd compte aussi comme vérifié ; tout autre rebond pour une vraie adresse de courtier est signalé comme non vérifié et n'est effacé qu'avec `bounces clear --include-unverified`. La page de la réponse et `delistd pipeline replies` indiquent pourquoi son expéditeur n'a pas été vérifié.

**Définir vous-même le type d'une réponse.** Lorsque le classificateur ne parvient pas à déterminer ce que signifie une réponse (« We do not hold any personal data about you », « The data related to the details you provided has been deleted »), ouvrez-la depuis À vérifier et utilisez « Définir vous-même le type » sur la page d'examen : terminé, aucune donnée détenue, formulaire requis, confirmation requise ou refusé. Le type est enregistré avec une confiance totale, les signalements disparaissent, une réanalyse ou `delistd monitor --reclassify` n'y touche plus, et la dernière demande adressée au courtier passe à l'étape correspondante, comme si la réponse était arrivée classée ainsi (une réponse plus ancienne que le dernier envoi ne change pas l'étape). La CLI fait de même avec `delistd pipeline replies --needs-review` pour les lister et `delistd pipeline review <id> [--type t]` pour en régler une.

**Lettres de relance.** Lorsque `options.followup` est activé, un courtier qui n'a envoyé aucune réponse après l'échéance reçoit une lettre de relance (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) au prochain envoi ; elle apparaît dans l'historique et dans le rapport de preuves sous ce nom de modèle. Toute réponse, y compris un rebond ou une réponse non classée, fait du prochain envoi une demande ordinaire ; classez donc les réponses avant le cycle suivant. Un courtier toujours silencieux après sa relance n'est pas sollicité de nouveau avant `resend_after_days` ; rédigez plutôt une réclamation avec `delistd complaint`.

**Lettres minimales.** Lorsque `options.minimal_details` est activé, les lettres ne contiennent que le nom, l'e-mail et le pays ; attendez-vous donc à davantage de réponses du type « nous avons besoin de plus d'informations pour vous retrouver ». Répondez-y à la main en fournissant le complément que le courtier demande ; c'est le compromis voulu, pas une faute du courtier.

**Réponses provenant d'un autre domaine.** Une réponse est rattachée à un courtier d'abord par le domaine de son expéditeur, puis par un sous-domaine de celui-ci (`mg.mailer.intelius.com` pour `intelius.com`). Le parent indexé le plus proche l'emporte, et les plateformes partagées comme `hubspot.com` ne possèdent aucun sous-domaine.

Une plateforme de confidentialité ou un service d'assistance (OneTrust, Zendesk, Jira) qui répond depuis son propre domaine est rattaché grâce au `Message-ID` qu'il cite dans `In-Reply-To` ou `References` : le courtier est celui dont la demande portait cet identifiant. L'identifiant cité est ce qui a permis de retrouver la réponse ; un succès ou un « aucune donnée détenue » venant d'un tel expéditeur exige donc toujours un résultat `dmarc` ou `dkim` valide, faute de quoi il est retenu pour revue.

Lorsque rien de tout cela ne correspond, `delistd monitor --unmatched` liste les messages récents qui ressemblent à une réponse (le domaine d'une plateforme de confidentialité ou un objet évoquant la protection des données), et `delistd monitor --attach <message-id> --broker <id>` en classe un sous le courtier que vous nommez. Vous l'avez lu, il compte donc comme garanti, et son propre `Message-ID` est conservé pour que la prochaine réponse de la plateforme dans ce fil soit rattachée d'elle-même. Rien n'est enregistré tant que vous n'avez pas rattaché le message.

Restent non rattachées : une réponse provenant d'un autre domaine qui ne cite rien de nos messages (de nombreux systèmes de tickets envoient leur premier accusé de réception dans un nouveau fil), et une réponse à une demande sans `Message-ID` enregistré, par exemple une demande marquée comme envoyée à la main.

**Quel profil reçoit une réponse.** Lorsque plusieurs profils partagent une boîte aux lettres, une réponse est classée sous le profil dont l'e-mail portait le `Message-ID` qu'elle cite (`In-Reply-To` ou `References`). Une réponse qui n'en cite aucun va au profil qui a écrit le plus récemment à ce courtier.

**Limites de connexion.** `monitor` laisse à chaque boîte de réception 30 secondes pour se connecter, 60 secondes par commande IMAP et 5 minutes au total, afin qu'un serveur bloqué ne puisse pas figer une analyse.

Une fois une réponse traitée, sortez-la de la boîte de réception (la corbeille convient : c'est
réversible, et rien ici ne vide la corbeille).

## Réponse → action

Les classifications correspondent à `ResponseType` dans `internal/inbox/response.go`.

| La réponse dit | Type | Action |
|---|---|---|
| Suppression effectuée / données supprimées / « nous ne détenons plus vos données » | `success` | aucune : archivez le message |
| « Aucune fiche / aucune correspondance pour vous » d'un courtier authentique | `no_data_held` (Aucune donnée détenue) | aucune : c'est toujours un vrai courtier, une future collecte peut vous inscrire de nouveau |
| « Nous ne sommes pas un courtier en données » / « B2B uniquement, hors périmètre » | `rejected` | vérifiez sa politique de confidentialité. Si l'entreprise ne détient aucune donnée sur des personnes autres que ses propres clients : supprimez l'entrée de `data/brokers.yaml`, puis vérifiez le plancher de comptage (ci-dessous). Si elle ne détient des personnes que dans leur rôle professionnel : mettez `b2b: true` et ajoutez une note datée. Si une entreprise B2B demande à être retirée de la liste : supprimez-la et consignez-la dans [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| « Nous ne traiterons pas cela par e-mail - utilisez notre formulaire web / portail » | `form_required` | mettez `email: ""`, définissez/actualisez `opt_out_url` avec le formulaire indiqué, ajoutez une ligne `notes:` datée |
| « Nous ne détenons des données que pour le pays X ; cessez de nous envoyer des demandes d'ailleurs » | - | définissez `countries: [XX]` (code ISO) et ajoutez une ligne `notes:` datée ; supprimez plutôt l'entrée s'ils demandent le retrait |
| N'agira pas sans pièce d'identité officielle | - | refusez d'abord avec `delistd pipeline refuse-id <id> --send` (demandes au titre du RGPD et du UK GDPR). Si l'entreprise insiste : définissez `category: requires-id`, ajoutez une ligne `notes:` datée (les utilisateurs excluent cette catégorie en bloc) |
| Lien de confirmation / d'identité sur lequel cliquer | `confirmation_required` | cliquez dessus (ou exécutez `delistd confirm`) : aucune modification de données. `confirm` n'ouvre que des liens `https` sur le domaine du courtier lui-même |
| « Nous ne détenons que des identifiants publicitaires mobiles ; envoyez votre MAID / IDFA / AAID » | tous (un signalement, pas un type) | Signalée « Demande un identifiant publicitaire ». Répondez avec `delistd pipeline reply-adid <id> [--label phone] --send` ou avec l'encadré « Répondre avec l’identifiant publicitaire » de la page d'examen. L'identifiant provient des `advertising_ids` du profil et part une seule fois, à l'adresse du courtier lui-même. Ne le mettez jamais dans un modèle de demande ni dans `notes:`. Les réponses enregistrées auparavant reçoivent le signalement après `delistd monitor --reclassify` |
| Rebond / adresse morte | `bounced` | `delistd bounces mark <id>`, ou mettez `email: ""` + note datée à la main. Ne supprimez jamais un vrai courtier à cause d'un rebond : `MarkEmailUnreachable` dans `internal/broker/broker.go` existe pour que la fiche survive jusqu'à une adresse fonctionnelle ultérieure |
| Refus fondé sur une véritable exemption légale (FCRA / GLBA / DPPA), impasse réelle | `rejected` | mettez `email: ""`, ajoutez une ligne `notes:` datée citant le fondement ; conservez la ligne (voir l'entrée `goodhire`) |

Une réponse `no_data_held` n'exige aucune action, mais vérifiez-la d'abord : la demande ne passe à « Aucune donnée détenue » que lorsque la réponse est sûre (au moins 0,7) et non signalée pour revue. Les objets de message comme « not found » ou « no record » ne comptent pas à eux seuls comme des refus ; c'est le corps du message qui décide. Utilisez l'action de reclassification (`monitor --reclassify`) sur une réponse plus ancienne qui apparaît encore comme `rejected` et se lit comme une absence de fiche. Les réponses conditionnelles et les demandes de vérification d'identité nécessitent toujours une revue.

La reclassification travaille à partir du texte enregistré, sans récupérer de courrier. Elle ne clôt la demande en cours et les tâches en attente devenues obsolètes que lorsque la dernière réponse est sûre, et conserve les demandes et tâches plus récentes, le travail terminé ou ignoré, la progression manuelle du pipeline, les messages d'origine et les notes de tâche.

« Supprimer l'entrée » ou « vider l'e-mail » relève du jugement : supprimez lorsque
l'entreprise n'est réellement pas un courtier et qu'il n'y a rien à retrouver ; videz l'e-mail et
ajoutez une note lorsque c'est un courtier que vous ne pouvez simplement pas joindre par e-mail, ou une impasse qui mérite d'être
gardée en mémoire.

## Modifier `data/brokers.yaml`

- **Notes datées** : `notes: '<résumé> (YYYY-MM-DD): <détail, citant la réponse si utile>'`. Ajoutez à une note existante plutôt que de remplacer son historique.
- **Commits** : autant que possible, le changement d'une seule entrée par commit, avec le scope `fix(brokers):` ou `chore(brokers):`. Conventional Commits ; release-please les lit.
- **Fichiers générés** : `site/data/brokers.json` et `site/data/guides.json` sont produits par `delistd guides` et ignorés par git ; Hugo construit les pages de guides à partir d'eux (`site/content/brokers/_content.gotmpl`). Ne les régénérez pas pour une modification de données.
- **Plancher de comptage** : après tout ajout/suppression, exécutez `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, le site web et la page de configuration web affirment tous « 1,400+ » : gardez le nombre réel à 1 400 ou plus, ou corrigez-les tous ([auditing.md](auditing.md#the-public-count-claim)). La CI de `internal/broker` échoue aussi en dessous de `MinSaneBrokerCount` (200).
