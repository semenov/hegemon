# Agents et modèles

Lunokod fonctionne avec quatre agents de code. Prenez celui pour lequel vous avez un abonnement, ou plusieurs, chacun là où il est le meilleur.

## Les quatre agents

| Agent | Éditeur | Ce qu’il vous faut |
| --- | --- | --- |
| Claude Code | Anthropic | Un abonnement Claude |
| Codex | OpenAI | Un abonnement ChatGPT qui inclut Codex |
| OpenCode | OpenCode, avec des modèles de nombreuses entreprises | Un abonnement OpenCode Go |
| Antigravity | Google | Un compte Google |

Un agent connecté avec une clé API fonctionne aussi. Vous payez alors à cette entreprise ce que vous consommez, et il n’y a pas de limites à afficher.

Chats, tâches, questions, fichiers, dictée : tout marche de la même façon avec chacun. Les différences sont minimes :

- Les skills, les hooks et les serveurs MCP de Claude Code ne fonctionnent qu’avec Claude Code.
- Avec Claude Code et OpenCode, vous pouvez récupérer un message qui n’a pas encore été lu.
- Avec Antigravity, Google conserve les conversations et peut s’en servir pour améliorer ses produits. Cela se désactive dans les réglages d’Antigravity même. L’app vous le rappelle quand vous le choisissez.

## Choisir un modèle

Le nom du modèle figure à côté du champ de saisie. Touchez-le pour voir les modèles de tous vos agents.

![Le panneau des modèles et de l’effort](img/models.webp)

**Effort** règle le temps que le modèle passe à réfléchir avant d’agir. Un niveau élevé convient mieux aux problèmes difficiles, mais il consomme davantage de votre limite. Au quotidien, le niveau habituel suffit.

Pour choisir avec quoi démarrent les nouveaux projets, ouvrez **Réglages**, section **Nouveaux chats**.

## Changer en cours de route

Vous pouvez passer à un autre agent à tout moment, même pendant qu’un agent répond. Le nouveau reçoit un résumé de la discussion, les derniers messages et tous les fichiers. Si vous revenez au premier, il se souvient de ce qu’il savait et apprend ce qu’il a manqué.

C’est surtout utile quand une limite est épuisée : l’app propose **Continuer à partir d’ici avec** un autre agent, et il suffit d’un geste. Lunokod ne change jamais d’agent de lui-même.

## Un agent pour une seule tâche

Une tâche revient à l’agent de son chat. Pour la donner à un autre, ouvrez sa page : **Qui la fait**. Ou dites-le : « confie celle-ci à Codex ».

## Qui surveille les agents

Les agents travaillent sans vous consulter à chaque étape. Les actions risquées sont contrôlées avant d’être exécutées : Claude Code, Codex et Antigravity ont leurs propres contrôles, et pour OpenCode, c’est Lunokod qui s’en charge. En cas de doute, l’action arrive dans votre [boîte de réception](inbox.md#autoriser-une-action).
