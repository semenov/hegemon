# La commande hegemon

Vous pouvez tout faire dans l’app. Ces commandes s’utilisent dans le terminal de l’ordinateur, quand cela va plus vite, et dans vos scripts.

Si votre terminal répond « command not found », écrivez `~/.local/bin/hegemon` au lieu de `hegemon`.

Pour savoir ce que fait une commande avant de la lancer, ajoutez `--help` : `hegemon backup --help` ne fait que la décrire et ne change rien.

## Appareils

| Commande | Ce qu’elle fait |
| --- | --- |
| `hegemon pair` | Affiche un code pour associer un appareil |
| `hegemon devices` | Liste les appareils associés |
| `hegemon devices revoke <name>` | Dissocie un appareil |
| `hegemon login`, `hegemon logout` | Connecte cet ordinateur avec un e-mail, ou le déconnecte |

## Projets

| Commande | Ce qu’elle fait |
| --- | --- |
| `hegemon projects` | Liste les projets |
| `hegemon add` | Fait du dossier courant un projet, où qu’il se trouve |

## Le programme lui-même

| Commande | Ce qu’elle fait |
| --- | --- |
| `hegemon status` | Dit s’il est lancé et ce qu’il fait |
| `hegemon restart` | Le redémarre. Le travail interrompu reprend tout seul |
| `hegemon update` | Installe tout de suite une version plus récente |
| `hegemon log` | Dit où se trouve le journal |
| `hegemon backup` | Les copies quotidiennes des chats et des tâches : en faire une maintenant, ou récupérer quelque chose |
| `hegemon uninstall` | Supprime le programme. Vos projets restent |

## Depuis vos scripts

Un script peut signaler un événement au chat d’un projet, ou lui confier une tâche :

```sh
echo "La sauvegarde de cette nuit a échoué" | hegemon send shop --from "Sauvegarde"
```

`shop` est le projet, et `--from` donne le nom que vous verrez dans le chat. Avec `--task "Répare la sauvegarde"`, le texte devient une tâche. Pour le reste, lancez `hegemon send --help`.

> **Les agents s’en servent aussi.** Vous les verrez appeler `hegemon` pour les tâches, les secrets et les sites. C’est ainsi qu’ils travaillent avec l’app, et vous n’avez pas besoin de ces commandes-là.
