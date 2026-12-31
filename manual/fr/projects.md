# Projets

Un projet, c’est un dossier de votre ordinateur avec son propre chat. L’écran principal les montre tous, avec ce qui se passe dans chacun.

![L’écran principal : limites, tâches et projets](img/home.webp)

## Où se trouvent les projets

Tout ce qui est dans le dossier `~/Dev` de votre ordinateur est un projet. Déposez-y un dossier, et il apparaît dans l’app. Démarrez un projet dans l’app, et son dossier y est créé, avec git déjà configuré.

Le dossier est ailleurs et doit y rester ? Lancez ceci dans ce dossier, sur l’ordinateur :

```sh
~/.local/bin/hegemon add
```

## S’y retrouver dans la liste

- Les projets utilisés ces deux dernières semaines sont en haut. Les autres sont sous **Autres projets**.
- Balayez un projet vers la droite, puis touchez **Épingler** : il reste en haut.
- Balayez-le vers la gauche pour **Archiver**, ou touchez **Plus** pour le renommer, voir ses fichiers ou le supprimer.
- **Rechercher** trouve un projet par son nom, sa description ou son dernier message. Pour fouiller tout un chat, ouvrez **Rechercher** dans le menu de ce chat.

Si vous n’avez qu’un projet, l’app s’ouvre directement dans son chat, et la liste est juste un écran en arrière.

## Archiver ou supprimer

| | Le chat | Le dossier sur l’ordinateur |
| --- | --- | --- |
| **Archiver** | Quitte la liste, revient avec **Désarchiver** | Reste |
| **Supprimer** | Va dans **Chats supprimés**, dans les réglages | Va dans la corbeille |

Un dossier ajouté avec `hegemon add` n’est jamais jeté : le projet quitte l’app, et le dossier reste où il était.
