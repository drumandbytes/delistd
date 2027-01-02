---
title: "Modèle de sécurité et de confidentialité"
description: "Ce que Delistd conserve, ce qui quitte votre ordinateur, comment les mots de passe de messagerie sont protégés et les contrôles appliqués aux réponses des courtiers, aux liens et aux mises à jour de la liste."
---

Ceci est une traduction fournie par commodité ; la version anglaise fait foi.

Delistd s'exécute sur votre propre ordinateur. Cette page indique ce qu'il conserve, ce qu'il envoie et comment il traite les données auxquelles il ne peut pas se fier. Les contrôles décrits figurent dans le code.

## Ce qui quitte votre ordinateur

- Les e-mails de demande de suppression partent de votre compte de messagerie vers les courtiers. Delistd lit les réponses avec une connexion à votre propre boîte aux lettres. Si vous activez les copies (désactivées par défaut), chaque e-mail est aussi envoyé à votre propre adresse.
- Les formulaires de désinscription et les liens de confirmation s'ouvrent sur le site du courtier lui-même.
- GitHub reçoit une requête pour la liste publique des courtiers lorsque vous demandez une mise à jour. Aucune de vos informations n'est envoyée. Si vous activez l'avis de nouvelles listes (désactivé par défaut), Delistd pose aussi la question une fois par jour. Un assistant IA connecté à Delistd peut aussi poser la question.
- Les comptes Outlook.com se connectent directement à Microsoft.
- Rien n'est transmis au projet Delistd. Il n'y a ni compte, ni synchronisation, ni télémétrie.

## Ce qui est conservé

Votre profil, vos réglages et votre historique sont des fichiers dans `~/.delistd`. Le fichier de configuration n'est lisible que par vous. Les mots de passe de messagerie sont chiffrés avec une clé liée à votre machine et à votre utilisateur, de sorte qu'un fichier copié ne fonctionne pas ailleurs. Vous pouvez ajouter une phrase secrète : sans elle, les mots de passe ne peuvent plus être déchiffrés, et il n'existe aucune récupération si vous l'oubliez. Vos coches dans la liste de suppression de comptes sont conservées dans la base de données d'historique, jamais dans le fichier de configuration.

## L'interface web

Elle n'écoute que sur localhost et n'a pas d'écran de connexion. Elle rejette les requêtes destinées à d'autres noms d'hôte et celles lancées par d'autres sites web. Si vous l'exécutez dans un conteneur, publiez le port uniquement sur `127.0.0.1`.

## Les réponses ne sont pas fiables

- Une réponse qui indique « c'est fait » ou « nous ne détenons aucune donnée sur vous » ne modifie le statut d'une demande que si le serveur de messagerie destinataire a authentifié l'expéditeur (un résultat DMARC ou DKIM réussi) ou si la réponse cite le message que vous avez envoyé. Sinon, elle est conservée pour que vous la lisiez et signalée pour vérification.
- Un avis de non-remise sans une telle preuve n'est jamais utilisé pour retirer automatiquement l'adresse d'un courtier.
- Lorsque plusieurs profils partagent une boîte aux lettres, une réponse est classée sous le profil dont elle cite le message.
- Les liens de confirmation ne sont ouverts que s'ils utilisent `https`, pointent vers le domaine du courtier expéditeur et y restent à chaque redirection. Les formulaires ne sont remplis que sur les pages `https` du courtier lui-même.

## La liste des courtiers

Les mises à jour sont signées. Delistd refuse les listes qui ne sont pas signées avec sa clé, et cette vérification ne peut pas être désactivée. La liste détermine où vos données sont envoyées par e-mail. Une mise à jour est validée avant de remplacer quoi que ce soit, et Delistd refuse une mise à jour dans laquelle plus de 20 % des courtiers existants ont changé d'adresse e-mail, de lien de désinscription ou de site web (ou ont été ajoutés ou supprimés), sauf si vous passez `--force`. Après une mise à niveau de Delistd, la liste intégrée à la nouvelle version l'emporte sur un téléchargement plus ancien jusqu'à la prochaine mise à jour.

## Limites d'envoi

La limite quotidienne (450 par défaut) est comptée pour toute la boîte aux lettres : les profils qui envoient depuis le même compte la partagent, tout comme les e-mails de suppression de compte. Delistd s'arrête après trois échecs d'authentification consécutifs.

Tous les détails figurent dans la [documentation de sécurité](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Pour signaler un problème, ouvrez un [ticket GitHub](https://github.com/drumandbytes/delistd/issues) ou écrivez à {{< param supportEmail >}}.

## Signaler une vulnérabilité

N'ouvrez pas de ticket public pour une vulnérabilité de sécurité. Utilisez le [signalement privé de vulnérabilités](https://github.com/drumandbytes/delistd/security/advisories/new) de GitHub ou écrivez à contact@drumandbytes.com. Vous recevez un accusé de réception sous 5 jours ouvrés et une première évaluation sous 10 jours ouvrés. Les correctifs sont mentionnés dans les notes de version. La politique complète est dans la [politique de sécurité de Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). N'incluez jamais de mot de passe ni de jeton.
