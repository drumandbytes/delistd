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

## Identifiants d'appareil / publicitaires

Pour les courtiers marqués **device-id-only**, l'action utile n'est pas un e-mail ; c'est la
réinitialisation de l'identifiant publicitaire de votre téléphone (iOS : Réglages → Confidentialité et sécurité →
Suivi / Publicité Apple ; Android : Paramètres → Confidentialité → Annonces) et la désactivation
de la personnalisation des annonces. Ces pages donnent le détail.
