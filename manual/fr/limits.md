# Utilisation et limites

Un abonnement donne droit à une certaine quantité de travail par tranche de cinq heures et par semaine. Lunokod montre ce qui est utilisé, dit si le reste suffira et arrête les tâches à temps.

![L’écran des limites et de l’utilisation](img/usage.webp)

## Lire les anneaux

Sur l’écran principal, chaque agent a un anneau avec le pourcentage utilisé de ses cinq heures. Quand la semaine est presque épuisée, c’est elle que l’anneau montre, avec la mention « sem. ».

Touchez **Utilisation** pour tout voir. Le pourcentage vient de l’entreprise qui édite l’agent : il compte donc tout ce qui passe par cet abonnement, y compris en dehors de Lunokod.

Ou demandez dans le chat d'un projet combien il reste. Il voit les mêmes chiffres pour tous vos agents.

## Est-ce que ça suffira ?

La prévision se fonde sur la vitesse à laquelle la limite s’est épuisée depuis la dernière réinitialisation :

- **Les limites suffiront** : continuez comme ça.
- **Tout juste** : cela devrait passer de peu.
- **Ne suffira pas** : à ce rythme, la limite sera épuisée avant la réinitialisation. L’écran dit quand.

## Quand la limite est presque épuisée

![Les tâches se mettent en pause à 95 %, le reste est pour les chats, elles reprennent après la réinitialisation](img/limit.svg)

Les tâches se mettent en pause un peu avant la fin, à 95 % des cinq heures ou à 98 % de la semaine. Le reste est pour vous : vous pouvez ainsi continuer à parler dans les chats.

Vous n’avez rien à faire. Après la réinitialisation, les tâches en pause reprennent à la même étape, et d’autres démarrent.

Vous ne pouvez pas attendre ?

- **Reprendre maintenant**, sur la page de la tâche, utilise ce qui reste.
- **Qui la fait** permet de confier la tâche à un autre agent.

Une réponse interrompue par la limite dans un chat reprend elle aussi toute seule, peu après la réinitialisation.

## Tenir toute la semaine

Si les tâches consomment ce dont vous avez besoin pour autre chose, ouvrez la page de l’agent depuis **Agents et utilisation**. Sous **La limite pour les tâches**, il y a deux réglages :

| Réglage | Ce qu’il fait |
| --- | --- |
| **Quand les commencer** : **Sans attendre** | Les tâches s’enchaînent sans attendre, jusqu’à ce que la limite soit presque épuisée |
| **Quand les commencer** : **Régulièrement** | Le travail est réparti sur la semaine. Si la limite s’épuise trop vite, les nouvelles tâches attendent, et celles qui ont commencé vont jusqu’au bout |
| **Plafond pour les tâches** | À ce pourcentage de la semaine, les tâches s’arrêtent. Le reste est pour les chats et tous vos autres usages |

Ils valent pour les tâches de tous les projets réunis. Les chats n’attendent jamais. Une tâche que vous démarrez vous-même avec **Commencer maintenant** ignore ces deux réglages.

## Où part la limite

Sous les limites, vous voyez où sont passés les tokens : par projet, par tâche ou par modèle, sur la période de votre choix. Seuls les tokens passés par Lunokod sont comptés, leur total ne correspond donc pas au pourcentage de l’entreprise.

## Consommer moins

- Gardez des chats légers. Dans un long chat, chaque étape coûte plus cher : **Résumer** ou **Repartir de zéro** dans le menu du chat.
- Confiez les petits travaux à un modèle plus petit, ou baissez le niveau d’**Effort**.
- Lancez moins de [tâches en parallèle](parallel.md).
