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

Vos informations restent sur votre ordinateur. Les demandes partent de votre messagerie vers les courtiers, ce qui est le but de l'outil. Rien n'est envoyé au projet Delistd : ni compte, ni synchronisation, ni télémétrie. La [page de confidentialité](/fr/privacy/) donne les détails.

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

Selon le RGPD, un courtier doit répondre dans un délai d'un mois, qui peut être prolongé dans les cas complexes. La loi californienne prévoit 45 jours. Les réponses arrivent sur plusieurs semaines : le premier envoi est un début, pas une fin.

### Delistd trouve-t-il où se trouvent mes données ?

Non. Il envoie des demandes aux courtiers de sa liste. Il ne cherche pas vos informations sur le web et ne peut pas vérifier qu'un courtier a réellement tout supprimé, seulement consigner ce qu'il a répondu.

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

Non, et c'est volontaire. Une copie hébergée supposerait de conserver les identifiants de votre messagerie et vos informations personnelles. Le faire sur votre propre machine garde les deux chez vous.

Il manque quelque chose sur cette page, ou vous souhaitez dire en quelques mots comment Delistd a fonctionné pour vous ? Utilisez le [formulaire de retour sur GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), ou écrivez simplement à [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) si vous n'utilisez pas GitHub. Si Delistd vous a été utile, une étoile sur [GitHub](https://github.com/drumandbytes/delistd) ou un partage l'aide à toucher plus de monde.
