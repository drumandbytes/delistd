<!-- description: Installation pas à pas pour les débutants : télécharger Delistd, créer un mot de passe d'application Gmail, lancer l'assistant de configuration et envoyer vos premières demandes de suppression. -->

# Premiers pas, étape par étape

Ce guide s'adresse aux personnes qui n'ont jamais utilisé de ligne de commande ni d'outil auto-hébergé. Il prend environ 15 minutes. Si vous êtes bloqué, passez directement à [Dépannage](#dépannage).

Delistd s'exécute sur votre propre ordinateur et n'a pas de serveur à nous. Voici où vont vos données :

- **Votre fournisseur de messagerie** (Gmail, etc.) : reçoit les e-mails envoyés par Delistd et lui permet de lire les réponses, grâce à votre mot de passe d'application.
- **Les courtiers en données** : reçoivent vos demandes de suppression, qui contiennent votre nom et les informations que vous avez saisies. Les formulaires de désinscription et les liens de confirmation ouvrent aussi les sites web des courtiers. Chaque courtier contacté les reçoit, y compris ceux qui s'avèrent ne rien détenir sur vous.
- **GitHub** : uniquement si vous cliquez sur « update broker list » (ou exécutez `delistd update-brokers`), et dans ce cas Delistd télécharge un fichier public. Aucune de vos informations n'est envoyée.
- **Votre agent IA** : uniquement si vous activez la [fonctionnalité MCP](mcp.md) expérimentale.

Rien n'est envoyé au projet Delistd, et il n'y a ni pistage ni télémétrie.

## Avant de commencer

Il vous faut :

- Un ordinateur sous macOS, Windows ou Linux. Delistd n'est pas une application mobile.
- Une adresse e-mail depuis laquelle vous acceptez d'envoyer (Gmail, iCloud, Fastmail et d'autres conviennent). Delistd envoie chaque demande de suppression depuis cette adresse, de sorte que les réponses des courtiers arrivent dans votre boîte de réception.
- Votre nom et, si vous voulez que les courtiers vous retrouvent de façon fiable, votre adresse postale.

Vous n'avez pas besoin de savoir programmer.

## Étape 1. Choisir comment les e-mails sont envoyés

Delistd peut envoyer les e-mails à votre place ou vous les remettre pour que vous les envoyiez vous-même. Choisissez dès maintenant, car cela détermine ce que vous saisirez plus tard.

| | Delistd les envoie | Vous les envoyez vous-même |
|---|---|---|
| Configuration | Une étape de plus : créer un mot de passe d'application (ci-dessous) | Rien à configurer |
| Mot de passe confié à Delistd | Un mot de passe d'application, pas le vrai | Aucun |
| Effort par courtier | Aucun pour l'envoi ; certaines réponses demandent votre intervention | Ouvrir, relire et envoyer chaque e-mail à la main |
| Convient à | La plupart des gens | Ceux qui ne veulent donner à aucun outil l'accès à leur messagerie |

Si vous choisissez « les envoyer vous-même », passez directement à l'[Étape 5](#étape-5-lancez-la-configuration-guidée) et choisissez l'option **Passer** sur la page de messagerie. Voir [Envoi manuel](#envoi-manuel) pour son fonctionnement.

## Étape 2. Obtenir un mot de passe d'application (Gmail)

Delistd ne demande pas votre mot de passe Google. Il demande un **mot de passe d'application**, un mot de passe distinct de 16 caractères que Google génère pour une seule application. Il permet uniquement d'envoyer et de lire des e-mails, vous pouvez le supprimer à tout moment, et votre vrai mot de passe Google reste privé.

Delistd n'utilise pas « Se connecter avec Google » (OAuth). Google exige pour cela un examen de l'application, qu'un outil open source auto-hébergé ne peut raisonnablement pas passer. Le mot de passe d'application est l'alternative prise en charge.

1. Allez sur [myaccount.google.com/security](https://myaccount.google.com/security) et connectez-vous.
2. Trouvez **Validation en deux étapes**. Si elle indique **Désactivée**, activez-la et suivez les instructions (un numéro de téléphone ou une application d'authentification conviennent). Les mots de passe d'application ne sont pas disponibles sans elle.
3. Ouvrez [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Si la page indique que le paramètre « n'est pas disponible pour votre compte », voir [Dépannage](#dépannage).
4. Saisissez un nom tel que `Delistd` et cliquez sur **Créer**.
5. Google affiche un mot de passe de 16 caractères dans un encadré jaune, par exemple `abcd efgh ijkl mnop`. Copiez-le maintenant. Google ne l'affichera plus. Les espaces n'ont pas d'importance lorsque vous le collez dans Delistd.

Gardez cette fenêtre ouverte ou collez le mot de passe quelque part temporairement jusqu'à l'étape 5.

Vous utilisez un autre fournisseur ? Le [tableau des fournisseurs](email-providers.md) indique ce dont chacun a besoin (iCloud et Fastmail utilisent aussi des mots de passe d'application ; Proton Mail nécessite son application Bridge).

## Étape 3. Télécharger Delistd

Choisissez la ligne qui correspond à votre ordinateur.

**macOS ou Linux avec Homebrew** (ouvrez l'application Terminal et collez ces deux lignes) :

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, ou macOS/Linux sans Homebrew :**

1. Ouvrez la [page des versions (Releases)](https://github.com/drumandbytes/delistd/releases/latest).
2. Sous **Assets**, téléchargez le fichier correspondant à votre système :
   - Windows : le fichier se terminant par `_windows_amd64.exe` (par exemple `delistd_<version>_windows_amd64.exe`)
   - Mac avec puce Apple (M1 ou plus récent) : `_darwin_arm64.tar.gz`
   - Mac avec puce Intel : `_darwin_amd64.tar.gz`
   - Linux : `_linux_amd64.tar.gz` (ou `_arm64` sur ARM)
3. Placez-le à un endroit facile à retrouver, comme votre dossier Téléchargements. Sur Mac ou Linux, double-cliquez sur le `.tar.gz` pour le décompresser.

Vous ne savez pas quel Mac vous avez ? Menu Pomme > **À propos de ce Mac** : « Puce : Apple M… » signifie puce Apple, « Processeur : Intel » signifie Intel.

Windows peut afficher un écran bleu « Windows a protégé votre ordinateur » la première fois, car le fichier n'est pas signé. Cliquez sur **Informations complémentaires**, puis sur **Exécuter quand même**. Sur Mac, s'il indique que l'application ne peut pas être ouverte, voir [Dépannage](#dépannage).

## Étape 4. Démarrer Delistd

**Windows :** double-cliquez sur le `.exe` que vous avez téléchargé. Une fenêtre noire s'ouvre et votre navigateur ouvre Delistd. Laissez la fenêtre noire ouverte : la fermer arrête Delistd.

**macOS (fichier téléchargé) :** double-cliquez sur le fichier `delistd` décompressé. Terminal s'ouvre et votre navigateur ouvre Delistd. Si macOS refuse, voir [Dépannage](#dépannage).

**macOS ou Linux avec Homebrew :** ouvrez l'application **Terminal** (appuyez sur Cmd+Espace, saisissez `Terminal`, appuyez sur Entrée), saisissez `delistd` et appuyez sur Entrée.

**Linux (fichier téléchargé) :** ouvrez un terminal dans le dossier contenant le fichier et exécutez `./delistd`.

Si votre navigateur ne s'ouvre pas tout seul, ouvrez **<http://localhost:8080>**. Cette adresse ne fonctionne que sur votre propre ordinateur. Pour utiliser un autre port, exécutez plutôt `delistd serve -p 3000`.

## Étape 5. Lancez la configuration guidée

La page vous guide à travers trois écrans.

**1. Bienvenue.** Cliquez sur **Commencer**. Si vous préférez une autre langue, le sélecteur en pied de page change toute l'interface (35 langues, voir [languages.md](languages.md)) ; le choix est mémorisé dans votre navigateur.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-fr-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-fr-light.webp" alt="Écran « Vos informations »" width="420">
</picture>

**2. Vos informations.** Saisissez votre nom, votre adresse e-mail et, idéalement, votre adresse et votre pays. Les courtiers s'en servent pour rapprocher les demandes de leurs fiches : plus ces informations sont exactes, plus de fiches sont retrouvées. Elles restent sur votre ordinateur. Les champs facultatifs (téléphone, date de naissance, anciens noms) aident mais ne sont pas obligatoires. Chaque entreprise contactée reçoit les champs que vous remplissez : les champs facultatifs sont donc un compromis.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-fr-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-fr-light.webp" alt="Écran « Connectez votre messagerie », Gmail sélectionné" width="420">
</picture>

**3. Connectez votre messagerie.**

- **Fournisseur de messagerie :** choisissez **Gmail** (ou le vôtre). Les paramètres du serveur se remplissent automatiquement. Ignorez la liste déroulante **Paramètres du serveur**.
- **Adresse e-mail :** votre adresse Gmail.
- **Mot de passe d'application :** collez le code de 16 caractères de l'étape 2.
- Cliquez sur **Continuer**.

Pour envoyer à la main à la place, cliquez sur **Passer - j'enverrai les e-mails moi-même** sous le bouton Continuer et laissez les champs vides.

Delistd propose ensuite de vous envoyer un **e-mail de test**. Cliquez dessus, vérifiez votre boîte de réception (et le dossier spam), puis continuez. Si le test échoue, voir [Dépannage](#dépannage).

## Étape 6. Envoyer vos premières demandes

1. Ouvrez **Courtiers** dans le menu du haut. Lisez **Avant votre premier envoi** : vous y verrez combien d'entreprises recevraient un e-mail et lesquelles de vos informations figurent dans chaque lettre. Delistd ne sait pas lesquelles détiennent vos données : beaucoup répondront qu'elles n'ont rien, et un e-mail envoyé ne peut pas être repris.
2. Choisissez qui doit recevoir vos demandes, cochez au besoin « N'envoyer que les informations nécessaires pour retrouver mes données », puis cliquez sur **Enregistrer et autoriser l'envoi**. Pour vérifier d'abord, ouvrez **Filtres d'envoi avancés** et cliquez sur **Aperçu de Envoyer à tous**.
3. Cliquez sur **Envoyer à tous**. Il vous est d'abord demandé de confirmer combien d'entreprises recevront un e-mail maintenant. Delistd envoie jusqu'à 450 e-mails par jour (juste sous la limite de Gmail) et continue à la prochaine exécution jusqu'à ce que chaque courtier ait été contacté.
4. Laissez faire quelques jours. Le **Tableau de bord** indique qui a répondu et ce qui demande votre attention.

Envoyer à tous envoie des e-mails aux courtiers qui acceptent les demandes par e-mail (plus de 1 000 des plus de 1 400 de la liste). Les autres n'acceptent qu'un formulaire de désinscription sur leur propre site ; la page Courtiers les signale et renvoie vers le formulaire, que vous remplissez vous-même.

Certains courtiers répondent par un lien sur lequel cliquer ou un formulaire à remplir. Delistd les liste sur la page **Pipeline**, afin que vous voyiez ce qui requiert votre action. [Réponses des courtiers](broker-replies.md) explique ce que signifie chaque type de réponse.

Votre pays détermine la lettre. Les profils UE et EEE envoient la lettre RGPD, dans la langue du courtier lorsqu'une traduction existe. Les 20 pays dotés d'une lettre de droit local, du Royaume-Uni, du Brésil et du Mexique à la Turquie, à l'Arabie saoudite et à Singapour, reçoivent une lettre rédigée pour leur propre loi (la lettre UK GDPR est en anglais), et les résidents du Colorado peuvent choisir la lettre du Colorado Privacy Act sous **Paramètres**. [templates.md](templates.md) en donne la liste.

Les courtiers réinscrivent les gens avec le temps, alors recommencez toutes les quelques semaines. Pour que Delistd le fasse automatiquement, ouvrez **Paramètres → Automatisation** et installez la planification.

## Envoi manuel

Avec l'option Passer choisie, Delistd n'envoie jamais rien. Sur la page **Courtiers**, chaque courtier a un lien **E-mail** qui affiche le message prêt à envoyer avec un bouton **Ouvrir dans l'application de messagerie**. Envoyez-le depuis votre application de messagerie habituelle, puis appuyez sur **Marquer comme envoyé** pour que Delistd en garde la trace. C'est plus lent pour plus de 1 400 courtiers, c'est pourquoi beaucoup de personnes l'utilisent pour une poignée de courtiers importants et laissent Delistd envoyer le reste.

## Dépannage

**La page « Mots de passe d'application » indique qu'elle n'est pas disponible.** Google la masque lorsque la validation en deux étapes est désactivée, pour les comptes en protection avancée, et pour de nombreux comptes professionnels ou scolaires (Google Workspace) dont l'administrateur l'a désactivée. Solution : activez la validation en deux étapes, ou utilisez une adresse Gmail personnelle, ou utilisez l'option Skip et envoyez à la main.

**L'e-mail de test échoue avec « authentication failed » ou « username and password not accepted ».** Le mot de passe d'application a été mal saisi ou révoqué. Créez-en un nouveau à l'étape 2 et collez-le de nouveau sous **Paramètres**. Utilisez le mot de passe d'application, pas votre mot de passe Google.

**L'envoi s'arrête avec « says the sending limit was reached ».** Votre fournisseur de messagerie vous a plafonné pour l'instant (une limite quotidienne, ou trop de tentatives de connexion d'affilée). Les paramètres sont corrects : ne recréez pas le mot de passe d'application. Les plafonds se réinitialisent généralement en 24 heures, et Delistd reprend là où il s'est arrêté à sa prochaine exécution. Si cela se reproduit, abaissez `daily_send_limit` sous le plafond de votre fournisseur.

**L'e-mail de test n'arrive jamais.** Vérifiez les spams. Vérifiez ensuite le dossier **Envoyés** de Gmail : s'il y est, l'envoi a fonctionné.

**macOS : « ne peut pas être ouvert car Apple ne peut pas vérifier qu'il ne contient pas de logiciel malveillant ».** Le fichier n'est pas signé. Faites un clic droit dessus, choisissez **Ouvrir**, puis **Ouvrir** de nouveau, ou exécutez ceci une fois dans Terminal depuis le dossier contenant le fichier :

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` ne se charge pas.** Assurez-vous que la fenêtre noire ou Terminal de l'étape 4 est toujours ouverte. Si un autre programme utilise le port 8080, exécutez `delistd serve -p 3000` et rendez-vous sur `http://localhost:3000`.

**J'ai fermé la fenêtre et Delistd s'est arrêté.** Redémarrez-le comme à l'étape 4. Vos paramètres et votre historique sont enregistrés et reviennent.

**Je préfère ne pas laisser de fenêtre ouverte.** Utilisez **Paramètres → Automatisation** pour que votre ordinateur exécute Delistd selon une planification, en arrière-plan.

Toujours bloqué ? [Ouvrez une issue](https://github.com/drumandbytes/delistd/issues/new) en indiquant quelle étape a échoué et ce que l'écran affichait. Ne collez jamais votre mot de passe d'application dans une issue.

## Et ensuite

- L'onglet **Comptes** indique où supprimer votre compte sur les réseaux sociaux, les boutiques, les sites de rencontre et les autres services qui n'acceptent pas les e-mails de suppression : [account-checklist.md](account-checklist.md)
- [security.md](security.md) : où sont conservés vos données et vos mots de passe, et ce que Delistd fera ou ne fera pas avec
- [broker-replies.md](broker-replies.md) : que faire avec chaque type de réponse
- [multi-profile.md](multi-profile.md) : envoyer aussi pour un partenaire ou un proche
- [commands.md](commands.md) : la référence complète des commandes et des paramètres, pour quand vous voulez plus de contrôle
