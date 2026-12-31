# En cas de problème

La plupart des ennuis se ramènent à l’un de ces cas. Commencez par regarder ici.

## Pas de connexion à l’ordinateur

L’app le dit au-dessus de la liste des projets et sous le nom du chat. Si les tâches ne sont pas encore chargées, elle le dit aussi à leur place. Elle réessaie d’elle-même. Si cela dure :

1. Est-il allumé et actif ? Un ordinateur portable au capot fermé est en veille.
2. Est-il connecté à internet ? Ouvrez-y n’importe quel site.
3. Le programme est-il lancé ? Sur l’ordinateur :

   ```sh
   ~/.local/bin/hegemon status
   ```

   Sinon, `~/.local/bin/hegemon restart` le démarre.

Les messages que vous écrivez entre-temps ne sont pas perdus : ils partent dès que la connexion est rétablie.

## Le code ne marche pas

Il est valable dix minutes et pour un seul appareil. Obtenez-en un nouveau avec `~/.local/bin/hegemon pair`.

## « command not found »

Ce message veut dire que votre terminal ne cherche pas dans `~/.local/bin`. Écrivez le chemin complet, `~/.local/bin/hegemon`, comme dans ces pages.

## L’agent n’est pas prêt

Ouvrez **Agents et utilisation**. Vous y verrez ce qui manque : l’agent n’est pas installé, n’est pas connecté à son compte, ou son abonnement a pris fin. Une fois la connexion faite, touchez **Vérifier à nouveau**.

## Les tâches ne démarrent pas

Ouvrez les tâches du projet et lisez la ligne sous **Démarrage auto**. Elle dit pourquoi :

- Il est désactivé : activez-le.
- [Une limite](limits.md#quand-la-limite-est-presque-épuisée) est épuisée : les tâches reprennent après la réinitialisation.
- Deux tâches ont échoué à la suite : regardez-les, puis réactivez-le.
- Une autre tâche [avance seule](parallel.md#deux-cas-particuliers) en ce moment.

## Impossible de choisir plusieurs tâches en parallèle

Le dossier du projet doit être lui-même un dépôt git. Demandez au chat du projet de mettre git en place.

## Le Mac demande l’accès à un dossier

macOS protège le Bureau, Documents, Téléchargements et quelques autres dossiers. Si un agent a besoin de quelque chose qui s’y trouve, une question apparaît sur l’écran de l’ordinateur lui-même, et le travail attend que quelqu’un y réponde. Les projets dans `~/Dev` n’ont pas ce problème.

## Il vous manque quelque chose de décrit ici

L’app ou le programme de l’ordinateur est peut-être plus ancien que cette documentation. Mettez l’app à jour, et lancez `~/.local/bin/hegemon update` sur l’ordinateur.

## Nous prévenir

**Signaler un problème**, dans les réglages, nous envoie ce que vous avez écrit, accompagné d’un journal technique. Ce journal ne contient ni noms, ni chemins, ni aucun texte de vous, et vous le voyez en entier avant l’envoi.
