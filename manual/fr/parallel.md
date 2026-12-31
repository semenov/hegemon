# Plusieurs tâches en parallèle

Par défaut, un projet fait une tâche à la fois. Autorisez-en davantage, et chacune travaille dans sa copie du projet, sans gêner les autres.

## Autoriser plusieurs tâches

Ouvrez les tâches du projet, touchez **En parallèle** et choisissez un nombre, jusqu’à 12. Ou dites-le au chat : « fais trois tâches à la fois ».

Deux ou trois, c’est bien pour commencer. Avec plus de tâches, vos [limites](limits.md) s’épuisent plus vite et l’ordinateur est plus sollicité : les compilations prennent de la mémoire.

## Comment elles évitent les conflits

![Trois tâches travaillent dans des copies, fusionnées une par une](img/copies.svg)

1. Chaque tâche qui modifie des fichiers reçoit sa propre copie du projet et sa propre branche git.
2. C’est là qu’elle travaille et fait ses commits. Votre dossier n’est pas touché.
3. Une fois finie, elle récupère ce que les autres ont fait entre-temps et se vérifie de nouveau.
4. Son travail est ensuite fusionné dans votre branche principale, une tâche à la fois. Celles qui attendent leur tour affichent {violet|À fusionner}.

Si vous avez vous-même modifié quelque chose dans le dossier du projet sans faire de commit, cela reste à vous. Les tâches ne l’écrasent pas.

> **Il faut git.** Le dossier du projet doit être lui-même un dépôt git. C’est le cas des nouveaux projets créés dans Lunokod. Sans git, les tâches se font l’une après l’autre, directement dans le dossier.

## Deux cas particuliers

- **Ne modifie aucun fichier** : la tâche se contente d’examiner quelque chose. Elle n’attend pas les autres.
- **Avance seule** : la tâche gênerait toutes les autres, par exemple un grand renommage. Elle démarre quand les autres sont terminées, et celles qui modifient des fichiers l’attendent.

L’agent fait ce choix lui-même. Vous pouvez le changer sur la page de la tâche, sous **Comment la faire**.

## Des règles pour toutes les tâches

Une ressource qu’une seule tâche peut utiliser à la fois, une vérification à faire systématiquement ? Dites-le au chat du projet. Il tient à jour **Les règles du projet pour les tâches**, et chaque tâche les reçoit.
