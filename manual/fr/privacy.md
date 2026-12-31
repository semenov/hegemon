# Confidentialité et sécurité

Vos chats, vos tâches et vos fichiers restent sur votre ordinateur et vos appareils. Ce qui passe par notre serveur est chiffré, à [une exception](#ce-qui-nous-parvient) près dans la version 0.1.1.

## Qui voit quoi

| | Chats, tâches, fichiers | Ce qu’il voit |
| --- | --- | --- |
| Votre ordinateur et vos appareils | Oui | Tout, ils sont à vous |
| Notre relay | Non, c’est chiffré | Les adresses réseau, l’identifiant de l’ordinateur, le moment et le volume des envois, et ce qui est [indiqué plus bas](#ce-qui-nous-parvient) |
| L’entreprise qui édite l’agent | Ce que vous écrivez à cet agent et les fichiers qu’il lit | La même chose que si vous utilisiez l’agent dans un terminal |
| Apple | Non, c’est chiffré | Qu’une notification est arrivée |

Chez vous, sur le même réseau, l’app peut parler directement à l’ordinateur. Les chats ne passent alors pas du tout par notre relay.

[Dans un navigateur](browser.md#est-ce-aussi-sûr-que-lapp), il y a un risque de plus : la page elle-même vient de notre serveur.

## Ce qui nous parvient

- Dans la version 0.1.1 seulement : le début du premier message d’un nouveau projet, jusqu’à 600 caractères. Un modèle de langage en tire le nom du projet, et nous ne le conservons pas. La prochaine version ne l’enverra plus.
- Votre e-mail, si vous en donnez un. Avec lui, nous conservons les noms et les types de vos ordinateurs et appareils, la date d’ajout et la dernière connexion de chacun. Vous pouvez tout supprimer dans les réglages.
- Un problème que vous signalez. Vous voyez le message entier, mot pour mot, avant de l’envoyer. Celui-là, nous pouvons le lire.

## Comment les appareils sont associés

- Un code sert une seule fois, pendant dix minutes. Après quelques essais erronés, il n’est plus valable.
- Les clés sont créées sur l’appareil et sur l’ordinateur. Elles ne nous parviennent jamais.
- Vous avez perdu un téléphone ? Sur un autre appareil, ouvrez **Réglages**, **Appareils**, et retirez-le. Il perd aussitôt l’accès.

Il n’y a pas de compte à créer. L’e-mail est facultatif.

## Les entreprises qui éditent les agents

Un agent envoie vos messages et les fichiers qu’il lit à l’entreprise qui l’édite, avec le compte que vous y avez. Avant le premier message à chaque agent, l’app demande votre accord. **Données pour les agents**, dans les réglages, montre ce que vous avez accepté.

## Ce que les agents peuvent faire sur votre ordinateur

Ils travaillent en votre nom : ils peuvent lire et modifier tout ce que vous pouvez vous-même lire et modifier. C’est pourquoi :

- Les actions risquées sont [contrôlées](agents.md#qui-surveille-les-agents) avant d’être exécutées, et certaines vous sont soumises.
- Les tâches travaillent [dans des copies](parallel.md#comment-elles-évitent-les-conflits) quand le projet en autorise plusieurs à la fois, et ce qu’une tâche a fait peut être annulé.
- Les secrets sont [transmis par leur nom](attachments-and-secrets.md#confier-un-secret-à-un-agent), pas collés dans les chats.

Aucun contrôle n’est parfait. Gardez des sauvegardes de ce qui compte, comme vous le feriez de toute façon.

Le texte complet se trouve dans la [politique de confidentialité](https://lunokod.semenov.ai/privacy).
