# Le principe des tâches

Une tâche est un travail qu’un agent mène seul, du début jusqu’au compte rendu, pendant que vous faites autre chose. Vous la demandez avec des mots de tous les jours.

## Demander une tâche

- Dans le chat du projet : dites simplement ce que vous voulez. L’agent en fait une tâche.
- Sur l’écran de toutes les tâches : touchez **Nouvelle tâche**, choisissez le projet et dites ce qu’il faut.
- Dans le [chat général](general-chat-and-topics.md#chat-général) : pour plusieurs projets à la fois.
- [En la programmant](schedules.md) : « chaque jour de semaine à neuf heures, vérifie les liens du site ».

Un seul message peut donner plusieurs tâches. Si elles dépendent les unes des autres, l’agent les met à la suite.

## Ce qui se passe ensuite

![De vos mots au compte rendu](img/task-path.svg)

Quand son tour arrive dans [la file d’attente](queue.md), un agent reçoit le texte de la tâche et les notes du projet, et règle lui-même les questions courantes. S’il ne peut pas continuer sans vous, il vous [pose la question](inbox.md) et attend, pendant que d’autres tâches avancent.

## Regarder une tâche

Touchez sa carte, dans le chat ou dans la liste. La page comporte les mêmes parties dans tous les états :

![La page d’une tâche](img/task-page.webp)

- Ce qui a été demandé, avec les images et les fichiers joints.
- **Avancement** : les étapes franchies jusqu’ici, en mots simples.
- **Résultat** : le compte rendu, une fois la tâche terminée.
- **Ce qui a changé** : les fichiers, ligne par ligne.
- **Chat de la tâche** : tout ce que l’agent a écrit et fait, si vous voulez les détails.

Vous pouvez écrire à l’agent directement sur la page, pendant qu’il travaille ou après.

## Changer d’avis

| Vous voulez | Faites ceci |
| --- | --- |
| Ajouter une précision à une tâche en cours | Écrivez-la sur la page de la tâche |
| Modifier une tâche qui n’a pas commencé | **Modifier** sur sa page, ou dites-le dans le chat |
| Y renoncer | **Annuler la tâche** dans le menu de la page |
| Défaire ce qu’a fait une tâche terminée | **Annuler les modifications** sur sa page. **Rétablir les modifications** fait l’inverse |
| Reprendre une tâche annulée | **Remettre en cours** |

## Retrouver une ancienne tâche

**Rechercher dans toutes les tâches** parcourt les noms, les textes et les comptes rendus. **Historique** garde tout ce qui a été fait, avec des **Statistiques** sur la durée des tâches.

Chaque tâche porte un numéro du type `t-4k2x9p`. Il figure aussi dans les commits : vous pouvez ainsi remonter d’une ligne de code à la discussion qui l’a fait naître. Dans les réponses et les rapports, le titre de la tâche remplace son numéro : touchez-le pour l’ouvrir. Le numéro lui-même se trouve sur la page de la tâche, touchez-le pour le copier.

> **Bon à savoir.** Pour le compte des tâches « terminées aujourd’hui », la journée commence à cinq heures du matin : une soirée qui se prolonge compte ainsi pour un seul jour.
