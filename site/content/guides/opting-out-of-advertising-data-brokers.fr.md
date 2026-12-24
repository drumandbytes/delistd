---
title: "Se désinscrire des courtiers en données publicitaires"
description: "La longue traîne des courtiers en adtech et en enrichissement de données qui achètent et vendent vos identifiants d'appareil et vos coordonnées, et pourquoi un seul e-mail bien rédigé suffit pour la plupart d'entre eux."
---

La plupart des entreprises de l'[annuaire des courtiers](/fr/brokers/) ne sont pas des sites
de recherche de personnes ; ce sont des **courtiers en données publicitaires et d'enrichissement** : ils achètent, enrichissent et
revendent des profils marketing (centres d'intérêt, intention d'achat, localisation approximative,
caractéristiques du foyer) à des annonceurs et à d'autres entreprises de données.

Ils ont rarement une page « supprimez-moi » bien faite. Mais les mêmes lois s'appliquent, et le même
e-mail fonctionne pour presque tous.

## La démarche

Envoyez à chacun une demande d'effacement au titre du RGPD (UE/EEE) ou une demande de suppression au titre du CCPA
(Californie). Delistd le fait en masse : c'est le but de `delistd send`, ou
vous pouvez les envoyer à la main avec `delistd draft` / `delistd send --manual`.

Pour un courtier pour lequel Delistd n'a aucune adresse e-mail fonctionnelle, consultez le site
de l'entreprise à la recherche d'une page de confidentialité ou de « vos choix en matière de confidentialité » ; les entreprises d'adtech concernées par
les lois des États américains en ont de plus en plus.

## À quoi s'attendre

- Beaucoup ne répondront pas du tout, mais sont tout de même tenus d'agir.
- Certains diront qu'ils ne vous « reconnaissent pas » car ils se fondent sur les cookies ou les
  identifiants d'appareil, pas sur votre nom. Si vous ne portez pas leurs identifiants de pistage
  (par exemple parce que vous bloquez les cookies tiers), il se peut réellement qu'il n'y ait rien de lié à
  votre nom, mais la demande les oblige tout de même à vérifier.
- Quelques-uns vous demanderont d'utiliser un formulaire précis. Suivez-le.

## Identifiants d'appareil et publicitaires {#device-ids}

Certaines régies publicitaires connaissent votre téléphone, votre téléviseur ou votre navigateur principalement par un numéro d'identification. Elles n'indiquent pas conserver votre nom ni votre adresse e-mail, c'est pourquoi Delistd ne leur envoie pas d'e-mail. Vous devez agir depuis l'appareil lui-même, dans cet ordre.

1. Pour faire effacer des données, ouvrez d'abord le lien de l'entreprise ci-dessous sur l'appareil ou le navigateur concerné. Son formulaire y lit l'identifiant ou vous demande de saisir votre identifiant publicitaire.
2. Bloquez ensuite tout suivi ultérieur. iPhone : Réglages → Confidentialité et sécurité → Suivi, désactivez « Autoriser les demandes de suivi des apps ». Android : Paramètres → Confidentialité → Annonces, supprimez l'identifiant publicitaire.
3. Sur un téléviseur connecté, désactivez la personnalisation des publicités et la collecte des données de visionnage. Dans le navigateur, bloquez les cookies tiers et effacez ceux existants.

Si vous supprimez d'abord l'identifiant ou les cookies, l'entreprise ne pourra peut-être plus retrouver les anciennes données. Certaines ne proposent qu'une opposition, pas l'effacement.

### Entreprises

{{< device-id-vendors >}}
