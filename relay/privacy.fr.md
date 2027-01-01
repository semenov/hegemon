# Lunokod : politique de confidentialité

*Mise à jour le 1er janvier 2027. Pour nous écrire : « Signaler un problème » dans l’app ou, publiquement, [sur GitHub](https://github.com/semenov/lunokod/issues).*

Lunokod est une app pour iPhone, iPad,<!--android Android,android--> Mac et Linux qui dialogue avec des agents de code, comme Claude Code ou Codex, exécutés **sur votre propre ordinateur**. En bref :

- Vos conversations, vos tâches et vos fichiers restent sur votre ordinateur et vos appareils. Nous ne pouvons pas les lire.
- Entre vos appareils et votre ordinateur, ils circulent chiffrés de bout en bout, directement ou en passant par notre serveur.
- Ce que vous écrivez à un agent va de votre ordinateur à l’entreprise qui édite cet agent, avec le compte que vous y avez.
- Il n’y a ni publicité, ni outil d’analyse, ni suivi, et nous ne vendons rien qui vous concerne.

## Ce qui se trouve sur vos appareils

- Les clés qui relient cet appareil à votre ordinateur, dans le trousseau du système ; sur Mac et Linux, dans des fichiers que seul votre compte utilisateur peut lire.<!--android Sur Android, elles sont chiffrées avec une clé conservée par le système.android-->
- Les messages et les réponses aux notifications qui ne sont pas encore envoyés, y compris ce que vous avez partagé vers Lunokod depuis d’autres apps, ce que vous avez tapé sans l’envoyer, et de petits repères, comme les dossiers ouverts. Pour que le partage fonctionne, aussi les noms de vos ordinateurs, projets et sujets. Les conversations elles-mêmes sont chargées depuis votre ordinateur.
- Si vous utilisez la dictée, le modèle vocal (environ 480 Mo ou moins, téléchargé une seule fois depuis notre serveur).

Supprimer l’app efface tout cela, sauf les clés, qu’iOS peut conserver dans le trousseau. Pour les rendre inutilisables, retirez d’abord l’appareil : Réglages, Oublier ce Mac, ou Réglages, Appareils sur un autre appareil.

## Ce qui se trouve sur votre ordinateur

Le programme Lunokod y conserve les conversations, les tâches, les fichiers que vous avez joints, les secrets que vous lui avez confiés et la liste des appareils connectés. Tout cela se trouve dans les dossiers de votre utilisateur. On le désinstalle avec `~/.local/bin/lunokod uninstall`, qui vous demande quoi faire des conversations.

## Ce que voit notre serveur

Notre serveur (le relay, lunokod.semenov.ai) relie vos appareils à votre ordinateur quand ils ne sont pas sur le même réseau, et transmet les notifications. Il n’a pas les clés de ce qui passe par lui. Il voit en revanche, parce qu’il le faut :

- **les adresses réseau (IP)** de votre ordinateur et de vos appareils ;
- **l’identifiant** de l’ordinateur, un nombre d’apparence aléatoire tiré de sa clé, et les clés publiques des appareils qui s’y connectent ;
- **quand** ils se connectent, et **quelle quantité** de données passe.

Parmi ces données :

- **En mémoire uniquement** : les adresses réseau et des empreintes des clés des appareils, pour empêcher les abus. Elles sont oubliées dans les deux jours environ qui suivent la dernière connexion de l’ordinateur, et à chaque redémarrage du serveur. Les adresses ne sont écrites ni dans le journal ni sur le disque.
- **Dans le journal du serveur** : les huit premiers caractères de l’identifiant de l’ordinateur, ses heures de connexion et de déconnexion, l’heure et la taille des fichiers, des notifications et des signalements de problèmes transmis, le fait qu’une connexion par e-mail a été demandée. Pas d’adresses, d’e-mails, de noms ni de contenus. Le journal a une taille fixe (30 Mo), et les lignes les plus anciennes sont écrasées.
- **Les fichiers** que vous joignez ou ouvrez se trouvent sur le serveur chiffrés, avec une clé que le serveur n’a pas, jusqu’à leur récupération, une heure au maximum.

Sur un même réseau, vos appareils peuvent parler directement à l’ordinateur, et les conversations ne passent alors pas du tout par notre serveur.

## Dans un navigateur

Lunokod s’ouvre aussi dans un navigateur, sur n’importe quel appareil, à l’adresse [web.lunokod.app](https://web.lunokod.app). Le navigateur est associé à votre ordinateur comme tout autre appareil : les chats passent chiffrés par notre serveur et nous ne pouvons pas les lire. Le navigateur conserve sa clé sous une forme que la page ne peut pas divulguer, ce que vous avez saisi sans l’envoyer et de petits repères comme la langue. Safari ne sait pas conserver une clé sous cette forme : elle y est donc conservée chiffrée, et quiconque remplacerait la page pourrait prendre la clé elle-même. « Dissocier ce navigateur » supprime la clé.

**La page elle-même vient de notre serveur** chaque fois que vous l’ouvrez. Quiconque parviendrait à pénétrer dans le serveur et à la remplacer verrait les chats de ceux qui l’ouvrent alors et pourrait écrire aux agents en leur nom. S’ils lui ont autorisé le micro, il pourrait aussi les écouter tant qu’elle est ouverte. Les apps n’ont pas ce risque.

## Votre e-mail, si vous le donnez

L’e-mail est facultatif, tout fonctionne sans lui. Si vous en indiquez un (Réglages, E-mail, ou `~/.local/bin/lunokod login`), notre serveur conserve : l’e-mail, les noms et les types de vos ordinateurs et de leurs appareils (« iPhone d’Anna », iPhone), la date d’ajout et de dernière connexion de chacun. Il sert à connecter vos ordinateurs, et à rien d’autre : pas de newsletter.

« Se déconnecter » retire cet ordinateur et ses appareils de cet enregistrement ; l’e-mail est supprimé avec son dernier ordinateur. « Supprimer l’e-mail du serveur », au même endroit, supprime tout l’enregistrement d’un coup : l’e-mail, tous ses ordinateurs et leurs appareils. Vous pouvez aussi nous écrire, et nous le supprimerons.

## Quand vous signalez un problème

« Signaler un problème » nous envoie ce que vous avez écrit, votre e-mail si vous en avez donné un pour la réponse, les versions, le type d’appareil et les journaux techniques de l’app et du programme de votre ordinateur, débarrassés des noms et des contenus. Tout cela vous est montré mot pour mot avant l’envoi. Rien n’est envoyé sans votre appui. Contrairement à vos chats, notre serveur peut lire ce signalement : il le conserve jusqu’à ce que l’e-mail qui le contient nous soit parvenu, un mois au maximum. Nous gardons cet e-mail aussi longtemps que nécessaire pour trouver et corriger le problème.

## Sauvegardes

Des **sauvegardes** du serveur sont faites chaque nuit, chiffrées et conservées jusqu’à six mois. Ce que vous avez supprimé, ainsi que les fichiers qui se trouvaient en transit à ce moment-là (toujours chiffrés avec votre clé), en disparaît à mesure qu’elles expirent.

## Qui d’autre reçoit quelque chose

- **Les entreprises des agents.** Vos messages, vos pièces jointes et les fichiers du projet qu’un agent lit sont envoyés par l’agent, depuis votre ordinateur, à son éditeur ou au service dont vous avez choisi le modèle : Anthropic (Claude), OpenAI (Codex), Google (Antigravity), OpenCode et le fournisseur du modèle. Si Claude est installé, il reçoit aussi le readme et la liste des fichiers de vos projets, pour en rédiger la courte description. Cela se fait avec votre propre compte, selon les conditions et les politiques de confidentialité de ces entreprises. Nous ne sommes pas entre vous et elles. Avant le premier message à chaque agent, l’app indique qui reçoit les données et demande votre consentement. Vous pouvez le retirer dans Réglages, « Données pour les agents ». Pour de petites choses (vérifier une étape risquée, nommer une conversation), Lunokod peut aussi interroger un autre agent auquel vous êtes connecté sur l’ordinateur : il ne reçoit que ce qu’il faut pour cela.
- **Apple**, pour distribuer les notifications : l’adresse de l’appareil pour les notifications, et un texte chiffré avec une clé que seuls votre appareil et votre ordinateur possèdent. Apple voit qu’il y a un nouveau message, pas ce qu’il dit. Le travail affiché sur l’écran verrouillé et dans le widget suit le même chemin : Apple et notre serveur voient qu’un travail est en cours, et quand, pas lequel.
- **Google**, pour distribuer les notifications à un téléphone Android, une fois que vous les y avez autorisées : la même chose, l’adresse de l’app pour les notifications et le texte chiffré. Google voit qu’il y a un nouveau message et quand, pas ce qu’il dit. Nous n’avons pas inclus Google Analytics.
- **Resend** (resend.com), qui envoie nos e-mails : votre e-mail et le message de connexion, avec le nom de votre ordinateur et un lien valable 15 minutes ; et les problèmes que vous signalez, en route vers nous.
- **GitHub**, où se trouvent nos programmes : le programme sur votre ordinateur y cherche une nouvelle version toutes les quelques heures, et les apps pour<!--android Android,android--> Mac et Linux y sont téléchargées. GitHub voit l’adresse réseau, comme pour tout téléchargement.
- **GitHub ou d’autres sites**, sinon seulement si vous ouvrez un lien ou touchez pour afficher une image qui s’y trouve : ce site voit votre adresse, comme dans un navigateur.

## Les autorisations que l’app demande

- **Micro** : pour dicter. La voix est convertie en texte sur l’appareil lui-même, ou sur votre propre ordinateur si vous le choisissez dans les réglages, et toujours quand vous dictez dans un navigateur ; elle y est alors envoyée chiffrée. Les enregistrements ne sont conservés nulle part et ne nous parviennent jamais. Les réponses sont lues à voix haute par les voix du système, sur l’appareil.
- **Appareil photo** : pour scanner le code de connexion et prendre les photos que vous joignez. **Photos** : pour joindre des images et les enregistrer.
- **Réseau local** : pour joindre directement votre ordinateur.
- **Notifications** : pour vous dire qu’un agent a terminé ou vous attend.
<!--android- **Installation d’apps** (Android) : pour remplacer cette version par une nouvelle, car elle ne vient pas d’une boutique.android-->

Chacune peut être refusée, le reste continue de fonctionner.

## L’exemple

« Voir un exemple » sur le premier écran montre des projets fictifs. Il fonctionne à l’intérieur de l’app : ce que vous y tapez n’est envoyé à personne et disparaît quand vous le fermez.

## Vos droits

Vous pouvez demander quelles données nous détenons à votre sujet, les faire rectifier ou supprimer, ou vous opposer à leur utilisation ; la loi de votre pays peut vous donner d’autres droits, dont celui d’introduire une réclamation auprès de votre autorité de protection des données. Sans e-mail, nous n’avons aucun moyen de savoir quel ordinateur est le vôtre : indiquez-nous donc son identifiant. Nous ne conservons des données que pour ce qui est décrit ici : fournir le service que vous avez demandé et le protéger contre les abus.

Lunokod ne s’adresse pas aux enfants de moins de 13 ans, et nous ne conservons pas sciemment leurs données.

Si cette politique change, le nouveau texte paraît ici avec sa date, et les changements importants sont annoncés dans l’app.
