# Installer et connecter

Une commande sur l’ordinateur, un code sur le téléphone : l’installation prend deux ou trois minutes.

## Mettre en place

1. Sur l’ordinateur, ouvrez un terminal et lancez cette commande. Elle ne demande pas de droits d’administrateur.

   ```sh
   curl -fsSL https://lunokod.semenov.ai/install | sh
   ```

   À la fin, elle affiche un code QR et neuf chiffres.

   macOS peut signaler qu’un programme a désormais le droit de fonctionner en arrière-plan. C’est Lunokod : il doit tourner pour que votre téléphone puisse le joindre.

2. Sur le téléphone, ouvrez Lunokod et touchez **Scanner le code**, puis visez le code avec l’appareil photo. Pas d’appareil photo ? Touchez **Saisir les chiffres**. Pas d’app du tout ? [Utilisez un navigateur](browser.md) : les mêmes chiffres y fonctionnent.

3. Vérifiez qu’un agent est disponible. Si aucun n’est prêt, l’app demande **Quel abonnement avez-vous ?** et vous aide à en installer un.

![Le premier écran : scanner le code ou saisir les chiffres](img/first.webp)

Le code sert une seule fois et reste valable dix minutes. Pour en obtenir un nouveau, lancez ceci sur l’ordinateur :

```sh
~/.local/bin/lunokod pair
```

> **Installé avant janvier 2027 ?** La commande s’appelle alors `hegemon`, jusqu’à ce que Lunokod se mette à jour tout seul. Ensuite, les deux noms fonctionnent.

## Si git n’est pas présent sur le Mac

L’installation vous le dit, et macOS affiche sa propre fenêtre qui propose les outils de développement : git en fait partie. Cliquez-y sur **Installer** et laissez passer quelques minutes avant votre premier projet. Pas de fenêtre ? Lancez `xcode-select --install`. C’est git qui permet à plusieurs tâches d’[avancer côte à côte](parallel.md), et à vous d’annuler ce qu’une tâche a fait.

## Sur un Mac, depuis l’app

Si vous avez l’app pour Mac, vous pouvez vous passer du terminal : cliquez sur **Installer sur ce Mac**. L’app installe le programme et s’y connecte toute seule.

Si git n’est pas présent sur le Mac, l’app propose de l’installer. Acceptez.

## Connecter un agent à son compte

Les agents travaillent avec votre propre compte. Il faut donc connecter chacun d’eux une fois.

| Agent | Où se connecter |
| --- | --- |
| Codex, OpenCode | Depuis le téléphone ou sur l’ordinateur |
| Claude Code, Antigravity | Sur l’ordinateur lui-même : dans son terminal ou dans l’app pour Mac |

Pour Claude Code, la commande est `~/.local/bin/claude auth login`. L’app du téléphone l’affiche aussi et remarque d’elle-même que vous êtes connecté.

Si vous utilisez déjà un agent dans le terminal, il est connecté et vous n’avez rien à faire.

## Associer un autre appareil

Ouvrez **Réglages**, puis **Appareils**, puis **Ajouter un appareil**. Un nouveau code à scanner s’affiche. Chaque appareil associé voit tous les chats.

Un deuxième ordinateur s’ajoute aussi dans les réglages, avec **Ajouter un ordinateur**. Pour passer de l’un à l’autre, touchez le nom de l’ordinateur sur l’écran principal.

## Éviter la mise en veille

Les agents ne travaillent que si l’ordinateur est allumé. Lunokod l’empêche de se mettre en veille tant que des tâches sont en cours. Pour pouvoir le joindre à tout moment, activez **Rester actif sur secteur** dans les réglages. Un ordinateur portable se met quand même en veille quand on ferme le capot.

## Mises à jour et désinstallation

Le programme de l’ordinateur se met à jour tout seul. Si des agents sont au travail à ce moment-là, ils reprennent là où ils en étaient.

Pour le désinstaller, lancez `~/.local/bin/lunokod uninstall`. Il vous demande s’il faut supprimer les chats. Vos projets restent où ils sont.
