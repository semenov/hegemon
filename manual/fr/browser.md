# Lunokod dans un navigateur

Ouvrez vos chats et vos tâches sur n’importe quel ordinateur ou téléphone, sans rien installer, à l’adresse [web.lunokod.app](https://web.lunokod.app).

## Associer un navigateur

1. Ouvrez [web.lunokod.app](https://web.lunokod.app).
2. Sur l’ordinateur où se trouvent vos projets, lancez `~/.local/bin/hegemon pair` dans le terminal. Lunokod n’y est pas encore ? Lancez plutôt ceci : la commande [installe Lunokod](install.md) et affiche aussi les chiffres.

   ```sh
   curl -fsSL https://lunokod.semenov.ai/install | sh
   ```

3. Saisissez les neuf chiffres affichés. Ils servent une seule fois et restent valables dix minutes.

L’ordinateur doit être allumé, comme pour l’app du téléphone.

Safari oublie une page qui n’est pas ouverte pendant une semaine. Ajoutez-la d’abord à l’écran d’accueil (sur Mac, au Dock) et associez-la depuis là.

## Démarrer un projet

Écrivez ce que vous voulez construire, étudier ou essayer. Si vous n’avez encore aucun projet, le champ de saisie est là d’emblée ; par la suite, cliquez sur **Nouveau projet**. Le projet tire son dossier et son nom de votre premier message.

Si aucun agent ne peut encore travailler sur l’ordinateur, la page vous amène à **Agents et utilisation**, avec les commandes pour en installer un et le connecter. Lancez-les sur l’ordinateur : la page remarque d’elle-même quand c’est fait.

## Ce que vous pouvez y faire

Vous y trouvez les chats, les questions, les tâches, les fichiers et ce qu’une tâche y a modifié, les pièces jointes, l’utilisation et les principaux réglages. Sur un téléphone, la page ressemble à l’app : balayez une ligne de la liste, ou maintenez-la, pour l’épingler ou l’archiver. Vous pouvez faire une recherche dans la liste et dans chaque chat, sélectionner des mots pour y répondre, discuter à part d’une réponse, dans un sujet à elle, et récupérer un message encore dans la file d’attente. Sélectionnez des lignes d’un fichier, ou de ce qu’une tâche a modifié, pour écrire à leur sujet ; les modifications d’une tâche terminée s’annulent et se rétablissent sur sa page. `⌘/` (`Ctrl+/` sous Windows et Linux) affiche les raccourcis clavier. Sur un téléphone, touchez le nom d’un chat pour voir quelle part du contexte est utilisée, faire une recherche dans la conversation ou la résumer. Tapez `/` pour choisir une commande.

La liste de toutes les tâches a une recherche, un bouton pour une nouvelle tâche et, à la fin, l’historique de ce qui est fait, avec des statistiques. Maintenez le doigt sur une tâche, ou faites un clic droit, pour la lancer, l’annuler ou la supprimer.

Maintenez le doigt sur un projet, ou faites un clic droit, pour le renommer, repartir de zéro dans sa conversation ou voir où se trouve son dossier. Le panneau d’un chat, qui s’ouvre par son nom, propose la même chose. Dans les tâches d’un projet, faites glisser une tâche pas encore commencée par la poignée à droite pour changer l’ordre. Les programmations peuvent aussi y être mises en pause, modifiées, lancées tout de suite et supprimées.

## Dicter dans le navigateur

Cliquez sur le micro près du champ de message. C’est votre ordinateur qui transforme la parole en texte : le son y arrive chiffré et n’est pas conservé. La première fois, la page vous demande si cela vous convient, et le navigateur demande l’accès au micro.

Sur iPhone, Safari redemande l’accès au micro après dix minutes sans dictée et à chaque chargement de la page. Pour qu’il retienne la réponse, touchez le bouton à gauche de l’adresse, puis « Réglages du site web… », « Micro », « Autoriser ». Une page sur l’écran d’accueil n’a pas ce réglage : Safari continuera à y poser la question.

Si l’ordinateur n’a pas encore de modèle vocal, la page propose d’en télécharger un sur celui-ci. Pour en choisir un autre, ouvrez **Réglages**, **Dictée**. Pour supprimer un modèle, passez par l’app.

Si la connexion est coupée, continuez à parler : la page garde le son et l’envoie dès que l’ordinateur est de retour. Sans connexion, une dictée ne peut pas commencer.

## Notifications dans le navigateur

Dans un navigateur sur ordinateur, ouvrez **Réglages**, **Notifications**, et activez **Dans ce navigateur**. Le navigateur demande alors s’il faut les autoriser. Vous êtes averti des questions, des réponses et des tâches terminées tant que la page est ouverte, même dans un onglet en arrière-plan. Un clic ouvre le bon endroit. Si vous avez déjà ce chat sous les yeux, rien ne s’affiche.

Si aucune notification n’apparaît, autorisez celles du navigateur dans les réglages de l’ordinateur. Les navigateurs des téléphones n’en affichent pas : utilisez l’app.

Le nombre dans le titre de l’onglet indique combien de choses vous attendent.

## Ce qui reste réservé à l’app

- supprimer des chats et des projets, et les récupérer ;
- ajouter, renommer et retirer d’autres appareils ;
- supprimer des modèles vocaux de l’ordinateur ;
- les secrets, et les fichiers qui peuvent contenir des clés ou des mots de passe ;
- l’e-mail et l’installation des agents ;
- signaler un problème à nous seuls : dans le navigateur, cela ouvre GitHub, où tout le monde le voit.

## Dissocier le navigateur

Dans le navigateur : **Réglages**, puis **Dissocier ce navigateur**. Pensez-y quand l’ordinateur n’est pas le vôtre. Vous pouvez aussi le faire depuis l’app : **Réglages**, **Appareils**.

Un navigateur que vous n’avez pas utilisé depuis 90 jours est dissocié automatiquement.

## Est-ce aussi sûr que l’app ?

Presque. Les chats sont chiffrés entre le navigateur et votre ordinateur, et notre relay ne peut pas les lire. Mais la page elle-même vient de notre serveur chaque fois que vous l’ouvrez. Quelqu’un qui pénétrerait dans le serveur et remplacerait la page pourrait voir les chats de ceux qui l’ouvrent à ce moment-là, et les écouter tant qu’elle est ouverte s’ils lui ont donné accès au micro. Les apps ne présentent pas ce risque : préférez-les pour ce qui compte le plus.
