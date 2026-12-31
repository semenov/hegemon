# Les états d’une tâche

La couleur d’une carte dit si l’on attend quelque chose de vous. Seul le rose veut dire oui.

![Les états d’une tâche et le passage de l’un à l’autre](img/states.svg)

| État | Ce qu’il veut dire | Ce que vous faites |
| --- | --- | --- |
| {pink|À vous de jouer} | L’agent a posé une question, ou le travail a échoué | Répondez, ou touchez **Continuer** |
| {mint|En cours} | Un agent y travaille en ce moment | Rien |
| {violet|En attente} | Elle a commencé et attend quelque chose | Rien, elle reprend toute seule |
| {blue|Non commencée} | Elle est dans la file | Rien, ou démarrez-la vous-même |
| {mint|Terminé} | Finie, avec un compte rendu | Lisez-le quand vous voulez |

## {pink|À vous de jouer}

Le plus souvent, il s’agit d’une question ou d’une autorisation. La page dit ce qui s’est passé, ce qu’il faut et ce que l’agent choisirait. Un geste suffit souvent : voir [Boîte de réception](inbox.md).

Parfois, le travail n’a pas abouti. La page affiche alors **Ce qui a échoué** et le bouton **Continuer**, qui reprend au même endroit. En cas d’incident passager, comme une coupure de connexion, de nouveaux essais se font tout seuls avant qu’on ne vous en parle.

## {mint|En cours}

Vous pouvez voir à côté :

- **En pause jusqu’à** et une heure : la [limite](limits.md#quand-la-limite-est-presque-épuisée) de l’agent est presque épuisée. La tâche reprend toute seule après la réinitialisation. Ça presse ? **Reprendre maintenant**.
- **Reprend plus tard** : la limite est entièrement épuisée. La tâche reprend toute seule après la réinitialisation.
- Une ligne avec l’étape en cours, pour que vous sachiez que ça avance.

## {violet|En attente}

La tâche a commencé et continuera sans vous. La carte dit ce qu’elle attend :

| Sur la carte | Pourquoi |
| --- | --- |
| **Long processus en cours** | Une compilation, des tests ou une mesure se déroulent tout seuls |
| **À fusionner** | Le travail est fini, mais une autre tâche est en train d’intégrer ses modifications |
| **En attend d’autres** | Elle a demandé quelque chose à une autre tâche ou à un autre projet |
| **Attend de la place sur l’ordinateur** | La mémoire ou le disque manque, elle démarre dès qu’il y en a assez |
| **Arrêtée** | Vous ou le chat du projet l’avez arrêtée, et elle peut reprendre |

## {blue|Non commencée}

Elle est dans la file d’attente. Le texte discret à côté de l’étiquette dit ce qu’elle attend : son tour, une tâche dont elle est la suite, ou que vous touchiez **Démarrer**. Pour en savoir plus : [La file d’attente](queue.md).

## {mint|Terminé} et annulée

Une tâche terminée reste pour toujours dans **Historique**. Une tâche annulée aussi, et **Remettre en cours** la replace dans la file.
