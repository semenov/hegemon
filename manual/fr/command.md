# La commande lunokod

Vous pouvez tout faire dans l’app. Ces commandes s’utilisent dans le terminal de l’ordinateur, quand cela va plus vite, et dans vos scripts.

Si votre terminal répond « command not found », écrivez `~/.local/bin/lunokod` au lieu de `lunokod`.

Pour savoir ce que fait une commande avant de la lancer, ajoutez `--help` : `lunokod backup --help` ne fait que la décrire et ne change rien.

## Appareils

| Commande | Ce qu’elle fait |
| --- | --- |
| `lunokod pair` | Affiche un code pour associer un appareil |
| `lunokod devices` | Liste les appareils associés |
| `lunokod devices revoke <name>` | Dissocie un appareil |
| `lunokod login`, `lunokod logout` | Connecte cet ordinateur avec un e-mail, ou le déconnecte |

## Projets

| Commande | Ce qu’elle fait |
| --- | --- |
| `lunokod projects` | Liste les projets |
| `lunokod add` | Fait du dossier courant un projet, où qu’il se trouve |

## Le programme lui-même

| Commande | Ce qu’elle fait |
| --- | --- |
| `lunokod status` | Dit s’il est lancé et ce qu’il fait |
| `lunokod restart` | Le redémarre. Le travail interrompu reprend tout seul |
| `lunokod update` | Installe tout de suite une version plus récente |
| `lunokod log` | Dit où se trouve le journal |
| `lunokod backup` | Les copies quotidiennes des chats et des tâches : en faire une maintenant, ou récupérer quelque chose |
| `lunokod uninstall` | Supprime le programme. Vos projets restent |

## Depuis vos scripts

Un script peut signaler un événement au chat d’un projet, ou lui confier une tâche :

```sh
echo "La sauvegarde de cette nuit a échoué" | lunokod send shop --from "Sauvegarde"
```

`shop` est le projet, et `--from` donne le nom que vous verrez dans le chat. Avec `--task "Répare la sauvegarde"`, le texte devient une tâche. Pour le reste, lancez `lunokod send --help`.

> **Les agents s’en servent aussi.** Vous les verrez appeler `lunokod` pour les tâches, les secrets et les sites. C’est ainsi qu’ils travaillent avec l’app, et vous n’avez pas besoin de ces commandes-là.
