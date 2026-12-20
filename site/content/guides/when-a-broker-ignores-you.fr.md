---
title: "Quand un courtier vous ignore"
description: "Quand un courtier en données ignore votre demande : les délais, les preuves à conserver et comment saisir une autorité de contrôle, avec ce à quoi vous attendre."
---

La plupart des courtiers s'exécutent dès qu'une demande leur parvient : la demande elle-même, et la responsabilité qu'elle engage, fait le travail. Certains ne le font pas, et voici la marche à suivre pour passer à l'étape suivante.

## 1. Connaître le délai

- RGPD (UE/EEE) : un mois à compter du jour où le responsable du traitement a reçu la demande.
  Prolongeable de deux mois supplémentaires au plus, uniquement s'il vous en a informé, avec
  les motifs, dans le premier mois.
- RGPD britannique (UK GDPR) : identique, un mois, prolongeable de deux.
- CCPA (Californie) : 45 jours, prolongeables une fois jusqu'à un total de 90 sur notification.
- Autres lois d'États américains : généralement 45 jours (parfois 30), souvent avec une prolongation.

Un « nous avons bien reçu votre e-mail » automatique n'est pas une réponse. Le délai est dépassé lorsque
la période s'écoule sans réponse sur le fond, sans confirmation d'effacement et sans
refus motivé.

## 2. Conserver les preuves

Exécutez `delistd export`. Il produit un document unique par courtier : ce qui a été envoyé
et quand, une copie de la demande, chaque réponse et sa date, l'étape actuelle du
traitement, et une liste explicite des responsables du traitement qui sont **hors délai sans
réponse sur le fond**. Le délai court à partir du premier envoi qui suit la dernière réponse sur le fond du courtier ; les renvois automatiques ne le relancent pas. `--format html` s'imprime proprement en PDF pour le joindre
à une plainte.

Une plainte est plus solide si vous pouvez montrer :

- la demande initiale (date, destinataire, texte intégral) ;
- la preuve de sa remise (absence de rebond, ou une réponse qui la cite) ;
- tout accusé de réception ou réponse partielle, avec les dates ;
- la date à laquelle le délai a expiré ;
- en cas de refus : le motif invoqué, afin de pouvoir expliquer pourquoi il ne tient pas.

`delistd export` rassemble tout cela, sauf l'accusé de remise brut de votre
fournisseur de messagerie ; conservez-le aussi.

## 3. Choisir la bonne autorité de contrôle

Au titre de l'article 77 du RGPD, vous pouvez introduire une réclamation auprès de l'autorité
de protection des données du pays de l'UE/EEE où vous vivez, où vous travaillez ou où
la violation a eu lieu, à votre choix. La [page des autorités](/fr/authorities/)
les liste toutes ; `delistd export` nomme aussi celle de votre pays.

- Courtiers transfrontaliers : vous saisissez toujours votre autorité *locale*. Pour une
  entreprise active dans plusieurs pays de l'UE, cette autorité se coordonne avec l'autorité
  « chef de file » du courtier selon le mécanisme du guichet unique ; vous n'avez
  pas à déterminer laquelle c'est ni à déposer plainte à l'étranger.
- Allemagne : pour une plainte contre une entreprise privée, adressez-vous à l'autorité
  de contrôle de votre propre Land, et non au BfDI fédéral. Le site du BfDI
  renvoie à la liste des 16 autorités des Länder.
- Royaume-Uni : adressez votre plainte à l'ICO sur
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Déposer la plainte

Toutes les autorités reçoivent les plaintes gratuitement, la plupart par un formulaire en ligne. Indiquez :

- vos informations d'identification et de contact ;
- le nom du courtier et (s'il est connu) son adresse ;
- ce que vous avez demandé et quand, et que vous vous êtes fondé sur l'article 17 ;
- ce qu'il a fait ou n'a pas fait, avec les dates ;
- le PDF de `delistd export` et vos échanges de messagerie en pièces jointes ;
- ce que vous voulez : une injonction d'effacer vos données et de le confirmer.

Vous n'avez pas besoin d'avocat, ni d'avoir subi un préjudice particulier.

## 5. À quoi s'attendre

- L'autorité doit vous informer de l'état d'avancement dans un délai de trois mois, et vous pouvez
  former un recours juridictionnel contre elle (article 78) si elle reste silencieuse ou classe l'affaire
  sans motif valable.
- Les issues vont d'un courrier au courtier (souvent suffisant à lui seul), à une
  injonction contraignante d'effacer, jusqu'à une amende.
- La plupart des autorités sont lentes ; les dossiers peuvent durer de un à plusieurs ans. Mais une
  plainte en cours exerce en soi une pression sur l'entreprise, et beaucoup de courtiers règlent
  la demande individuelle dès que l'autorité prend contact.

## 6. Indemnisation

L'article 82 du RGPD donne droit à réparation du dommage matériel *ou* moral
(y compris la détresse) causé par une violation. Les demandes passent par les
tribunaux civils ordinaires de votre pays, souvent par une procédure simplifiée pour petits litiges. Les montants
accordés pour une seule demande d'effacement ignorée sont modestes, mais cette option existe.

## 7. noyb et recours collectifs

[noyb.eu](https://noyb.eu) publie des modèles de plainte prêts à l'emploi, et
prend parfois directement en charge des affaires stratégiques. Certains pays permettent aussi aux organisations de
consommateurs ou de protection de la vie privée d'engager des actions représentatives au titre de l'article 80.

## 8. États-Unis

- Californie : signalez une entreprise qui ne répond pas à la California Privacy
  Protection Agency (CPPA) ou au procureur général de l'État.
- Autres États : les plaintes vont au bureau du procureur général de l'État ; il n'existe
  généralement pas de droit d'action privé en cas de défaut de suppression.
- DELETE Act californien : les résidents peuvent envoyer une demande de suppression unique à l'ensemble
  des courtiers en données enregistrés via la plateforme DROP de l'État
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Les courtiers doivent traiter
  les demandes depuis le 1er août 2026 et disposent de 90 jours pour supprimer après
  rapprochement. Utilisez-la en premier, puis relancez les courtiers qui vous ignorent un par un.

---

*Rien de tout ceci ne constitue un conseil juridique. Vous êtes responsable de ce que vous soumettez à toute
autorité.*
