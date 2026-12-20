---
title: "Feuille de route"
description: "Ce sur quoi Delistd travaille ensuite, ce qui est envisagé et ce qui est déjà sorti. Des thèmes, sans dates."
---

Voici une liste d'intentions sans dates, et rien n'y est une promesse. Elle couvre ce que le projet compte faire, et ne pas faire, sur environ l'année à venir. Ce qui est déjà sorti se trouve dans le [journal des modifications](/changelog/). Les idées et les votes sont les bienvenus dans les [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Prochaine étape : la version 4.0

Une version majeure, car les deux points ci-dessous entrent dans le [contrat de stabilité](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**La liste des courtiers comme publication de données.** Aujourd'hui, la liste est un fichier YAML récupéré sur la branche principale. Le plan :

- La liste des courtiers, la liste de suppression de comptes et la liste des autorités de protection des données sont publiées en versions datées, numérotées et signées. Le YAML reste la source que les contributeurs modifient ; la CI en tire un lot compact.
- La mise à jour devient « récupérer la nouvelle version », avec un résumé de ce qui a changé, sans nouvelle version de l'application.
- Une notification facultative quand une nouvelle liste est publiée. Elle est désactivée par défaut et ne demande qu'une fois. L'activer signifie que l'application récupère un petit fichier au plus une fois par jour, et la [page de confidentialité](/fr/privacy/) le dira. Sans elle, rien n'est contacté tant que vous n'appuyez pas sur le bouton de mise à jour.

**Le serveur MCP sort du statut expérimental.** `delistd mcp` devient stable quand il est verrouillé par un test et a tenu une version : un test de surface et un test de portabilité des schémas figent les noms des outils, les arguments et les schémas, et une tâche CI le vérifie avec un second client. D'ici là, il reste hors du contrat.

## Non prévu

- **Une version hébergée.** Il n'y a ni compte, ni synchronisation, ni télémétrie, et le projet ne reçoit jamais vos données. Un service qui conserverait vos informations irait à l'encontre de cela, donc Delistd reste quelque chose que vous exécutez vous-même.
- **Tout ce qui contacte le projet de lui-même.** La seule vérification sortante facultative de la feuille de route est la notification de la liste des courtiers ci-dessus, et elle est désactivée par défaut.

## À l'étude

- **Un système de design.** Un ensemble documenté de composants et de jetons, une page de guide de style qui montre chacun dans tous ses états, et un contrôle d'accessibilité dans la CI. L'interface a déjà les pièces ; il s'agirait de les écrire et de les garder cohérentes.
- **Préférences d'interface.** Plus de choix sur l'apparence et le comportement de l'interface. Lesquels reste ouvert ; dites-le-nous dans les Discussions.
- **Mac App Store, iPhone et iPad.** En exploration. Une app Mac en bac à sable autour de l'interface web pourrait limiter l'automatisation du navigateur et les exécutions planifiées. L'iPhone et l'iPad sont plus difficiles : iOS ne laisse pas une app tourner en arrière-plan comme Delistd surveille votre boîte, ce serait donc une autre app, pas un portage. Pour l'instant, c'est de la recherche. Les téléchargements signés et notarisés hors du Store passent en premier ; le Store lui-même reste de la recherche.

## Sorti récemment

- Des lettres pour le Royaume-Uni et Hong Kong : chacun des 19 pays dotés d'une loi locale de protection des données reçoit ainsi une lettre pour sa propre loi (3.7).
- Une lettre de relance quand un courtier n'a pas répondu à l'échéance, y compris une version turque pour la KVKK, et une option pour n'envoyer que votre nom, votre e-mail et votre pays.
- Les réponses venant d'un autre domaine, ou d'un sous-domaine de celui du courtier, sont rattachées à la bonne demande. Les réponses qui ne correspondent à rien sont listées, pour que vous puissiez en classer une sous un courtier à la main, dans l'app et via MCP.
- Plus de courtiers britanniques, trois autorités de plus (Indonésie, Taïwan, Hong Kong) et des avertissements de plainte, comme les règles de dépôt turques et japonaises, dans votre langue.
- Un contrôle de mise en page dans la CI qui charge le site et l'app dans les 35 langues et échoue si un texte est coupé ou déborde.
- Les réponses qui demandent un identifiant publicitaire mobile sont signalées, et vous pouvez répondre sans l'envoyer à qui que ce soit d'autre (3.5).
- La liste de suppression de comptes, avec un lien vers la page de suppression de chaque service.
- Une [démo interactive](/try/fr/) avec des données fictives, en 35 langues.
