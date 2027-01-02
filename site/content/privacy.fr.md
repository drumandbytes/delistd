---
title: "Confidentialité"
description: "Ce que ce site collecte (des compteurs de visites agrégés, sans cookies), ce que l'outil Delistd sur votre machine ne collecte pas (rien sur votre usage ne nous parvient) et ce que Drumandbytes OÜ conserve lorsque vous demandez une aide payante à l'installation."
---

Ceci est une traduction fournie par commodité ; la version anglaise fait foi.

Trois choses différentes se trouvent sous ce nom, et les réponses sont très différentes : l'outil et ce site, qui ne collectent presque rien, et le service facultatif d'installation payante, qui conserve en effet certaines de vos informations.

## L'outil

Delistd s'exécute sur votre propre machine. Votre profil, les courtiers que vous avez contactés et
chaque réponse reçue restent dans une base de données locale sur cette machine. Les demandes de suppression
partent directement de votre compte de messagerie vers le courtier.

Rien ne nous est envoyé. Il n'y a ni compte, ni synchronisation, ni télémétrie, ni
serveur à nous sur le trajet. Nous ne pourrions pas vous dire combien de personnes utilisent Delistd, ni
à quels courtiers elles ont écrit, car nous ne recevons rien de tout cela.

Cela découle de la façon dont l'outil
est conçu, et vous pouvez le vérifier dans le code source.

### Ce qui quitte votre machine

Ce sont les seules connexions que Delistd établit. Chacune est visible dans le code source.

| Vers | Ce qu'il reçoit | Quand |
| --- | --- | --- |
| Votre fournisseur de messagerie | Les e-mails de suppression que vous envoyez (SMTP) et une connexion pour lire les réponses (IMAP). Si vous activez les copies (désactivées par défaut), chaque e-mail est aussi envoyé à votre propre adresse | Lorsque vous envoyez ou recherchez des réponses |
| Les courtiers en données | La demande elle-même : votre nom et les informations saisies, par e-mail depuis votre propre boîte aux lettres. Les formulaires de désinscription et les liens de confirmation s'ouvrent sur le site du courtier | Lorsque vous envoyez, remplissez un formulaire ou confirmez un lien |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Un téléchargement de la liste publique des courtiers. Aucune de vos informations ; la requête indique seulement `delistd-update-brokers` | Uniquement lorsque vous lancez `delistd update` ou cliquez sur le bouton dans les Paramètres. Si vous activez l'avis de nouvelles listes (désactivé par défaut), Delistd pose aussi la question une fois par jour. Un assistant IA connecté à Delistd peut aussi poser la question. |
| Microsoft | La connexion, pour les comptes Outlook.com, Hotmail et Live | À la connexion et lors du renouvellement du jeton |
| Votre assistant IA | Ce que renvoient les outils, si vous lancez `delistd mcp` et approuvez un lot | Uniquement tant que `delistd mcp` est en cours d'exécution |

Rien d'autre n'est contacté. Delistd ne vérifie pas les nouvelles versions, ne charge ni polices ni scripts depuis d'autres sites et n'envoie pas de rapports de plantage. Le [modèle de sécurité et de confidentialité](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) indique où chacun de ces points est appliqué dans le code.

### Connexion à Outlook.com

Microsoft n'accepte qu'OAuth pour les comptes Outlook.com, Hotmail et Live. Si vous utilisez cette connexion, vous autorisez Delistd sur la page de Microsoft elle-même et votre ordinateur communique directement avec Microsoft. La connexion (un jeton d'actualisation) est stockée sur votre ordinateur, chiffrée comme un mot de passe, et utilisée uniquement pour envoyer vos demandes et lire les réponses. Drumandbytes a enregistré l'application « Delistd » auprès de Microsoft mais ne reçoit ni jetons, ni e-mails, ni liste des personnes connectées. Microsoft, en tant que fournisseur de votre compte, traite la connexion selon ses propres conditions de confidentialité. Microsoft affiche l'application sur sa page d'autorisation comme provenant d'un éditeur vérifié (Drumandbytes OÜ). Vous pouvez révoquer Delistd à tout moment dans les autorisations d'applications de votre compte Microsoft.

## Ce site web

Le site est constitué de pages statiques servies par Cloudflare Pages. Cloudflare se place devant
celui-ci et tient deux sortes de compteurs agrégés :

- Pages vues (Cloudflare Web Analytics) : quelles pages sont consultées, à peu près
  combien de fois, et les sites référents.
- Références : quel site ou quel lien a amené une visite : le nom du site référent (ou
  une courte balise que nous ajoutons à nos propres liens) et le chemin de la page, sans la chaîne
  de requête. Conservées pendant trois mois.

Aucun ne dépose de cookies, n'utilise d'identifiant inter-sites ni ne stocke votre adresse
IP. Nous n'avons aucun moyen de vous isoler dans ces données, ce qui explique aussi
l'absence de bandeau de cookies à valider.

Un seul sous-traitant intervient pour vous servir cette page :

| Qui | Ce qu'il voit | Pourquoi |
| --- | --- | --- |
| Cloudflare | Votre adresse IP et les en-têtes de requête, comme tout serveur web | Servir le site, compteurs de visiteurs agrégés |

## Installation payante et assistance

L'outil et ce site ne voient jamais vos identifiants ni les réponses des courtiers. Si vous demandez un devis à [Drumandbytes OÜ](/fr/support/) ou payez pour une aide à l'installation, il s'agit d'une relation distincte, et Drumandbytes OÜ (Estonie, coordonnées ci-dessous) est le responsable du traitement de ce qu'elle implique.

Ce que nous collectons auprès de vous : votre nom et votre adresse e-mail, ce que vous nous dites de votre configuration (système d'exploitation, pays, fournisseur de messagerie), le créneau choisi et les informations de facturation figurant sur une facture. Vous devez nous les fournir pour que nous puissions établir un devis et effectuer le travail.

| Quoi | Pourquoi | Durée |
| --- | --- | --- |
| Nom, adresse e-mail et ce que vous nous avez écrit | Vous répondre, établir un devis et effectuer le travail | Tant que la demande ou le travail est en cours ; si vous ne devenez pas client, suppression |
| Correspondance avec les clients | Vous assister et traiter toute réclamation | Jusqu'à trois ans après le travail, puis suppression |
| Informations de facturation sur une facture | Vous facturer et respecter nos obligations comptables | Sept ans, comme l'exige la loi estonienne sur la comptabilité |

Les séances d'installation en direct ne sont pas enregistrées. Pendant une séance, nous pouvons voir votre écran, qui peut afficher votre profil ou des réponses de courtiers, mais nous n'en conservons rien. Vous saisissez le mot de passe de votre messagerie sur votre propre ordinateur ; nous ne le recevons jamais, ne le notons pas et ne conservons aucun accès à votre machine par la suite.

Qui d'autre intervient : nous faisons appel à quelques prestataires pour fournir ce service, et ils agissent selon nos instructions :

| Qui | Ce qu'il traite | Pourquoi |
| --- | --- | --- |
| Stripe | Vos données de paiement et la facture | Encaissement, reçus et éventuelle taxe |
| Notre fournisseur de messagerie | Vos messages à destination et en provenance de chez nous | Vous répondre |

Certains de ces prestataires peuvent traiter des données en dehors de l'EEE. Dans ce cas, ils s'appuient sur des garanties reconnues par la loi, comme une décision d'adéquation ou des clauses contractuelles types. Nous ne vendons pas vos informations ni ne les utilisons à des fins de prospection, et nous ne prenons aucune décision automatisée vous concernant.

Les [conditions de l'installation payante](/support/terms/) couvrent le reste.

## Base juridique

Statistiques agrégées sans cookies sur un site public : intérêt légitime,
article 6, paragraphe 1, point f), du RGPD. Savoir approximativement combien de personnes trouvent le projet est
proportionné, et cela ne permet d'identifier personne.

Installation payante et assistance : mesures précontractuelles prises à votre demande et
exécution du contrat (article 6, paragraphe 1, point b)), et conservation des factures parce que la loi l'exige
(article 6, paragraphe 1, point c)).

## Vos droits

Nous ne détenons aucune donnée personnelle vous concernant provenant de ce site ; rien n'est stocké en dehors
des compteurs agrégés et de ce que les sous-traitants ci-dessus conservent dans leurs propres journaux.
Il n'y a donc rien de vous à exporter ou à supprimer de notre côté.

Si vous nous avez écrit ou avez été client, vous pouvez nous demander ce que nous détenons, le faire
rectifier ou supprimer, demander la limitation de son utilisation, le recevoir dans un format
exploitable, ou vous opposer à son utilisation. La suppression ne s'applique pas aux factures que nous devons conserver
en vertu de la loi. Lorsque nous nous appuyons sur votre consentement, vous pouvez le retirer à tout moment. Écrivez à
<privacy@drumandbytes.com> et nous répondons dans un délai d'un mois.

Si vous utilisez l'outil, les données sont sur votre ordinateur, sous votre contrôle. Supprimez
la base de données et elles disparaissent.

## Qui est responsable

Delistd est exploité par Drumandbytes OÜ (numéro d'immatriculation 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estonie. Écrivez à <privacy@drumandbytes.com> pour tout ce qui figure sur
cette page, y compris l'un des droits ci-dessus.

Vous pouvez aussi soulever tout sujet publiquement par une
[issue GitHub](https://github.com/drumandbytes/delistd/issues/new).

Si vous pensez que nous avons tort, vous pouvez déposer plainte auprès de l'Inspection estonienne de la protection des données
(Andmekaitse Inspektsioon, <https://www.aki.ee>) ou, si
vous êtes ailleurs dans l'UE ou l'EEE, auprès de votre autorité nationale de protection des données ; voir [Autorités de protection de la vie privée](/fr/authorities/).
