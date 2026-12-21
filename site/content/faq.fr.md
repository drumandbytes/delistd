---
title: "Questions et réponses"
description: "Des réponses claires sur Delistd : ce qu'il fait, ce qu'il demande de votre part, où vont vos données, à quoi s'attendre de la part des courtiers et que préparer pour une séance d'installation payante."
---

## L'essentiel

### Que fait Delistd ?

Il envoie des demandes de suppression de données aux courtiers en données de sa liste, depuis votre propre compte de messagerie, rédigées selon l'endroit où vous vivez (article 17 du RGPD pour l'UE, le Royaume-Uni et l'EEE ; CCPA pour la Californie). Il lit les réponses, les trie et vous indique celles qui demandent quelque chose de votre part. Il conserve une trace de ce qui a été envoyé et quand.

### Est-ce vraiment gratuit ?

Oui. L'outil, la liste des courtiers et la documentation sont sous licence MIT. Une [aide payante à l'installation](/fr/support/) existe pour ceux qui préfèrent ne pas le faire seuls, et rien dans l'outil n'est réservé aux clients.

### Où vont mes données ?

Vos informations restent sur votre ordinateur jusqu’à ce que vous les envoyiez à un courtier. Les demandes partent de votre messagerie vers les courtiers. Rien n'est envoyé au projet Delistd : ni compte, ni synchronisation, ni télémétrie. La [page de confidentialité](/fr/privacy/) donne les détails.

### Faut-il être technicien ?

Non. Le [guide pas à pas](/docs/) est écrit pour des personnes qui n'ont jamais utilisé de ligne de commande, et prend environ 15 minutes. Si vous préférez être accompagné, voir l'[installation payante](/fr/support/).

## Ce qu'il vous faut

### De quoi ai-je besoin ?

D'un ordinateur sous macOS, Windows ou Linux (ce n'est pas une application mobile), d'une adresse e-mail pour envoyer les demandes, et de votre nom et, idéalement, de votre adresse postale, car les courtiers s'en servent pour rapprocher les demandes de leurs fiches.

### Pourquoi un mot de passe d'application et pas mon mot de passe habituel ?

Un mot de passe d'application est un mot de passe distinct de 16 caractères que votre fournisseur génère pour une seule application. Il permet uniquement d'envoyer et de lire des e-mails, et vous pouvez le supprimer à tout moment. Votre vrai mot de passe n'est jamais communiqué à Delistd. Gmail, iCloud et Fastmail fonctionnent ainsi ; Outlook.com, Hotmail et Live utilisent une connexion Microsoft ; Proton Mail nécessite son application Bridge.

### Dois-je utiliser mon adresse e-mail principale ?

Vous le pouvez, mais une adresse dédiée aux demandes de suppression garde les réponses et le nouveau spam éventuel hors de votre boîte principale. Nous en recommandons une, et nous la créons avec vous lors d'une séance d'installation si vous le souhaitez.

### Je ne veux donner à aucun outil l'accès à ma messagerie.

Dans ce cas, utilisez l'option « les envoyer vous-même ». Delistd prépare chaque e-mail, vous l'envoyez depuis votre propre application de messagerie, puis vous le marquez comme envoyé. C'est plus lent, ce qui explique pourquoi beaucoup de personnes en envoient quelques-uns à la main et laissent Delistd envoyer le reste.

## À quoi s'attendre

### Les courtiers vont-ils tout supprimer ?

Pas tous, et personne ne peut le promettre. Certains agissent vite, d'autres demandent un formulaire ou une pièce d'identité, d'autres ne répondent jamais. Delistd enregistre ce que chacun a répondu et renvoie les demandes selon un calendrier, car les courtiers réinscrivent les gens. Si un courtier ignore le délai, le rapport d'export est votre preuve pour une plainte auprès de votre autorité de protection des données. Voir [quand un courtier vous ignore](/fr/guides/when-a-broker-ignores-you/).

### Combien de temps cela prend-il ?

Selon le RGPD, un courtier doit répondre dans un délai d'un mois, qui peut être prolongé dans les cas complexes. La loi californienne prévoit 45 jours. Les réponses arrivent sur plusieurs semaines ; attendez-vous donc à renvoyer des demandes.

### Delistd trouve-t-il où se trouvent mes données ?

Non. Il envoie des demandes aux courtiers de sa liste qui correspondent à votre pays et à vos paramètres. Il ne cherche pas vos informations sur le web et ne sait pas quels courtiers les détiennent. Beaucoup répondront donc qu'ils n'ont rien, et chacun d'eux aura alors vu les informations de votre lettre. Avant votre premier envoi, il indique combien d'entreprises cela représente et vous permet d'en réduire le nombre. Il ne peut pas vérifier qu'un courtier a réellement supprimé quoi que ce soit, seulement consigner sa réponse.

## La liste et les lettres

### Combien de courtiers la liste contient-elle ?

Plus de 1 300 : 1 371 entrées à la version 3.7. 1 093 ont une adresse e-mail à laquelle Delistd envoie les demandes. 278 n'en ont pas : 229 d'entre elles ont un formulaire de désinscription que vous remplissez vous-même, et 49 n'ont aujourd'hui aucune voie qui fonctionne. Environ 260 entrées ne détiennent les données que d'un seul pays et sont ignorées pour les profils d'autres pays. Une liste plus petite de 81 courtiers, vérifiée à la main, est disponible avec `send --list verified`. L'[annuaire des courtiers](/fr/brokers/) les présente tous.

### Quelle lettre est envoyée ?

Celle de votre pays : la lettre RGPD pour l'UE, l'EEE et le Royaume-Uni, et sinon le modèle que vous avez choisi. La Californie et le Colorado ont la leur (CCPA et Colorado Privacy Act), et chacun des 20 pays dotés d'une loi locale sur la protection des données, du Brésil, du Mexique et de l'Argentine au Japon, à la Turquie, à l'Arabie saoudite et à Singapour, reçoit une lettre fondée sur sa propre loi. Voir [lettres et autorités](/templates/).

### Quelles langues sont prises en charge ?

L'interface existe en 35 langues. Les lettres RGPD partent dans la langue du courtier lorsqu'une traduction existe (24 langues, anglais compris), et les lettres de réclamation sont rédigées en 24 langues. Voir [langues](/languages/).

### Auprès de qui introduire une réclamation si un courtier m'ignore ?

Auprès de votre autorité de protection des données. Delistd en répertorie 61 dans le monde, et `delistd export` et `delistd complaint` utilisent celle de votre pays. Voir [quand un courtier vous ignore](/fr/guides/when-a-broker-ignores-you/).

### Puis-je me fier à une réponse indiquant que mes données ont été supprimées ?

Seulement dans la mesure où l'expéditeur peut être vérifié. Une réponse qui annonce un succès ou « aucune donnée détenue » ne modifie votre statut que si le serveur de messagerie destinataire s'est porté garant de l'expéditeur ou si la réponse cite votre message. Sinon, Delistd la conserve, la signale pour que vous la lisiez et laisse le statut inchangé. Il ne peut pas non plus confirmer qu'un courtier a réellement supprimé quoi que ce soit.

### Le nombre d'e-mails envoyés est-il limité ?

Oui. 450 par période glissante de 24 heures par défaut, comptés pour toute la boîte aux lettres : deux profils qui envoient depuis un même compte se partagent donc cette limite. Les courtiers dont le délai d'attente n'est pas écoulé sont ignorés (31 jours s'ils n'ont pas répondu, 180 s'ils ont confirmé la suppression ou ne détiennent aucune donnée), et relancer `delistd send` reprend là où il s'était arrêté.

### Pourquoi une mise à jour de la liste a-t-elle été refusée ?

Une mise à jour de la liste des courtiers dans laquelle plus de 20 % des entrées ont changé d'adresse e-mail, de lien de désinscription ou de site web, ou ont été ajoutées ou supprimées, est refusée, car la liste détermine où vos données personnelles sont envoyées. Si vous vous y attendez (une mise à jour légitime de grande ampleur compte aussi), exécutez `delistd update-brokers --force` ; le bouton de l'interface web ne force jamais.

## Les comptes que vous supprimez vous-même

### Delistd supprime-t-il mon compte Facebook, Amazon ou Spotify ?

Non. Ces services n'acceptent pas les demandes de suppression par e-mail. La [liste de suppression de comptes](/accounts/) recense 1 589 services avec la page où vous supprimez le compte ou demandez l'effacement de vos données, par catégorie et par pays. Vous ouvrez chaque lien vous-même.

### Peut-il écrire à un service à ma place ?

Pour dix services dont la propre page indique d'envoyer la demande par e-mail, oui, mais seulement si vous l'activez (Paramètres, Liste des comptes), seulement pour les comptes que vous avez marqués comme les vôtres, et seulement après avoir lu et envoyé le brouillon. L'adresse est fixée par la liste, un service reçoit au plus un e-mail tous les 25 jours, et l'automatisation ne les envoie jamais. Les réponses sont rattachées au compte et affichées à cet endroit.

### Que deviennent ces réponses dans ma boîte de réception ?

C'est vous qui choisissez : les déplacer vers le dossier Delistd (par défaut), les marquer comme lues, leur ajouter un libellé dans Gmail et les laisser dans la boîte de réception, ou ne pas y toucher.

## Sécurité

### Peut-on laisser l'interface web tourner sans risque ?

Elle n'écoute que sur localhost et n'a pas d'écran de connexion ; laissez-la donc ainsi. Les mots de passe de messagerie sont chiffrés avec une clé liée à votre machine et peuvent être verrouillés par une phrase secrète. La [page sur la sécurité](/fr/security/) explique ce qui est conservé et ce que fait chaque contrôle.

## Séances d'installation payantes

### Que dois-je avoir prêt pour une séance ?

- Un ordinateur sur lequel vous pouvez installer des logiciels (macOS, Linux ou Windows).
- Un compte de messagerie que vous acceptez de dédier aux demandes de suppression, ou que nous créons ensemble.
- Votre téléphone, si votre fournisseur de messagerie envoie un code à la connexion.
- Votre nom et l'adresse postale que les courtiers doivent utiliser.

Vous n'avez besoin ni d'une pièce d'identité ni de connaissances techniques.

### Que voyez-vous et que conservez-vous ?

Pendant la séance, nous pouvons voir votre écran. Rien n'est enregistré. Vous saisissez vous-même le mot de passe de votre messagerie sur votre propre machine, et nous ne le recevons jamais ni ne conservons aucun accès par la suite.

### Comment réserver, payer et modifier une réservation ?

Vous recevez un devis avec le prix final, puis nous convenons d'un créneau par e-mail et vous payez par carte. Les créneaux sont proposés au moins 24 heures à l'avance. Tout délai plus court n'est possible que d'un commun accord, moyennant 10 € de plus. Vous pouvez déplacer une séance gratuitement avec un préavis de 24 heures. Le texte complet figure dans les [conditions](/support/terms/).

### Proposez-vous une version hébergée ?

Non. Une copie hébergée supposerait de conserver les identifiants de votre messagerie et vos informations personnelles ; l'outil s'exécute donc sur votre propre machine.

Il manque quelque chose sur cette page, ou vous souhaitez dire en quelques mots comment Delistd a fonctionné pour vous ? Utilisez le [formulaire de retour sur GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), ou écrivez simplement à [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) si vous n'utilisez pas GitHub.
