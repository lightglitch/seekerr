# Interface web

`seekerr cron` peut servir une page qui montre ce que font les importations, et où vous pouvez modifier les paramètres. Les images
ici ont des données d’exemple, et sont en anglais.

![La page d’état](../images/status.png)

## Activer la page

La page est désactivée par défaut. Activez-la dans le fichier de configuration, et redémarrez `seekerr cron` :

```yaml
web:
  enabled: true
  listen: ":8484"
```

Ouvrez ensuite le port 8484 de cet ordinateur, comme `http://192.168.1.100:8484`. Avec Docker, retirez le `#` devant `ports` et
`SEEKERR_WEB_ENABLED` dans le [docker-compose.yml](../../docker-compose.yml).

Quand il n’y a pas encore de configuration, ou qu’elle a des erreurs, la page montre ce qui manque. Rien n’est importé avant que
vous en enregistriez une complète.

> **La page n’a pas de connexion.** Toute personne qui peut l’ouvrir peut lancer des importations et modifier les paramètres. Ne
> l’utilisez que sur un réseau de confiance, et n’ouvrez jamais le port à Internet. Pour l’utiliser de l’extérieur,
> [ajoutez une connexion](sign-in.md).

Le menu contient aussi cette documentation, pour la version que vous utilisez. La version est à la fin du
menu en bas de la barre latérale, avec un lien vers Seekerr sur GitHub.

## État

- **En haut**, sur toutes les pages : quand commence la prochaine importation, ou la progression de celle en cours. **Simulation**
  montre ce qu’une importation ferait, sans rien ajouter. **Importer maintenant** ajoute ce qui passe vos filtres. **Arrêter**
  met fin à une importation.
- **Problèmes des dernières importations** : chaque liste affiche ceux de sa propre dernière importation, jusqu’à ce qu’une
  importation ou une simulation de cette liste fonctionne. **Masquer** les cache dans ce navigateur jusqu’au prochain.
- **Vérifiez la configuration** : réglages avec une erreur ou un ancien nom. **Mettre à jour le fichier** corrige les anciens et
  garde vos valeurs. Le fichier précédent est conservé à côté, avec la terminaison `.bak`.
- **Ajoutés** : combien de titres les 100 dernières importations ont ajoutés.
- **Radarr** et **Sonarr** : s’ils fonctionnent, et leur version. La flèche les vérifie à nouveau.
- **Notes** : les services qui donnent les notes.
- **Derniers ajouts** : les titres les plus récents. La grande carte montre celui qui a la meilleure note IMDb. Choisissez une
  affiche pour voir ses détails.
- **Listes** : la dernière importation de chaque liste, avec ses résultats ou son erreur. Une liste peut aussi être importée seule
  ici. Son nom ouvre ses paramètres.

## Historique

Les 100 dernières importations, et ce qui est arrivé à chaque titre.

![L’historique, avec un tableau de titres](../images/history.png)

Chaque importation vérifie de nouveau les mêmes titres. Un titre avec le même résultat dans la même liste a une seule ligne, avec
l’importation la plus récente et le nombre de fois. Quand le résultat change, il y a une nouvelle ligne.

Choisissez la date d’une importation pour ne voir que ses titres. Vous pouvez aussi chercher un titre, et filtrer par type (films ou
séries), par résultat ou par liste.

**Effacer l’historique** supprime toutes les importations et leurs résultats, aussi de la page d’état. Radarr et Sonarr ne
changent pas.

| Résultat | Signification |
| --- | --- |
| Ajouté, Serait ajouté | Il a passé les filtres. Serait ajouté, s’il s’agissait d’une simulation |
| Presque accepté | Une seule note était un peu trop basse, voir [presque acceptés](filters.md#presque-acceptés) |
| Rejeté | Il n’a pas passé les filtres, ou Radarr ou Sonarr ne le connaît pas. La raison est à côté |
| Déjà présent | Il est dans Radarr ou Sonarr |
| Exclu | Il est dans les exclusions de Radarr ou de Sonarr, souvent parce que vous l’avez supprimé |
| Échec | Quelque chose s’est mal passé, et la prochaine importation réessaie |

Les couleurs des notes les comparent au filtre de la liste :

- **Vert** : le minimum est atteint.
- **Rouge**, avec une flèche : sous le minimum.
- **Gris** : pas de minimum.

Elles utilisent les paramètres actuels, et peuvent donc différer d’un ancien résultat. Elles ne connaissent pas vos
[règles](filters.md#règles). `RT` est Rotten Tomatoes, `MC` est Metacritic et `LB` est Letterboxd. Les titres déjà présents ont
les notes que Radarr et Sonarr connaissent. Un titre sans notes a été rejeté avant que Seekerr ne les demande, ou il est exclu.

Choisissez un titre pour son synopsis, ses notes, la raison, et des liens vers IMDb, TMDB, TheTVDB, Trakt, Letterboxd et MDBList :

![Les détails d’un titre](../images/title.png)

Un titre presque accepté a un bouton pour l’ajouter malgré tout à Radarr ou Sonarr, dans le tableau et dans ses détails. Il
utilise la qualité, le dossier et les autres paramètres de sa liste, mais pas le filtre. Les titres exclus ou déjà présents ne
sont pas ajoutés.

## Filtres globaux

Ce qu’il faut à un titre, pour toutes les listes. Les films et les séries ont chacun leurs filtres.

![Les filtres](../images/filters.png)

- **Notes minimales** : tous les titres doivent atteindre le premier groupe. Les autres ne comptent que si le titre a cette note.
- **Genres, durée et année**
- **Règles** : pour tout le reste. Un titre est rejeté quand l’une d’elles est vraie. Voir [règles](filters.md#règles).
  L’éditeur propose ce qui peut suivre, et montre les erreurs pendant que vous écrivez. **Exemples** en a quelques-unes pour commencer.
- **Taille** : combien de titres lire au début de chaque liste.

## Listes

Une carte pour chaque liste. Choisissez-en une pour la modifier, ou écrivez un nom sous **Nouvelle liste** pour en ajouter une.

L’interrupteur d’une carte désactive ou active sa liste tout de suite, sans **Enregistrer**. Les importations ignorent une liste désactivée, même en
simulation, et ses paramètres restent. Vous pouvez encore ajouter ses [presque acceptés](filters.md#presque-acceptés) depuis l’historique.

![Les cartes des listes](../images/lists.png)

![Les paramètres d’une liste](../images/list.png)

- **Source** : le type, si elle contient des films, des séries ou les deux, et l’adresse. Voir [tous les types](lists.md#types).
- **Destination** : le profil de qualité, le dossier racine et, pour les séries, ce qu’il faut surveiller. **Général** utilise
  ceux de Radarr ou de Sonarr.
- **Filtre de cette liste** : seulement ce qui doit être différent des filtres globaux. Un champ vide montre la valeur globale.

## Radarr et Sonarr

![Les paramètres de Radarr et de Sonarr](../images/libraries.png)

- **Tester la connexion** essaie ce qui est dans la carte, même avant de l’enregistrer.
- Après avoir modifié l’adresse, saisissez à nouveau la clé d’API. Sinon, quelqu’un pourrait envoyer votre clé à un autre serveur.
- Les profils de qualité et les dossiers racine viennent de Radarr et de Sonarr. Tant qu’ils ne répondent pas, vous pouvez écrire
  le nom.
- **Rechercher tout de suite** lance une recherche pour chaque nouveau titre. Sans cela, Radarr et Sonarr attendent de nouvelles
  versions.

## Services de données

Les clés des services de notes et de listes, et s’il en manque une dont vous avez besoin. Voir
[où obtenir les clés](configuration.md#clés). **Tester** essaie la clé à côté, même avant de l’enregistrer. Il fait un
appel, qui compte pour la limite quotidienne.

![Les services de données](../images/services.png)

## Notifications

Saisissez le [webhook](notifications.md#webhooks) d’un service pour l’activer, et choisissez dans le tableau ce qu’il envoie.

![Les services de notification et leurs événements](../images/notifications.png)

Le dernier événement d’un service ne peut pas être retiré, car un service sans événement les reçoit tous. Supprimez le webhook
pour le désactiver.

## Planification

Quand importer, et combien de temps attendre les autres services. **À quelle fréquence** propose ces choix :

- **Plusieurs fois par jour**, de toutes les heures à toutes les 12 heures
- **Tous les jours**, à une heure
- **Certains jours** de la semaine, à une heure
- **Personnalisé**, pour tout le reste, avec une [expression cron](configuration.md#planification)

La page montre les prochaines importations avant d’enregistrer. Les heures sont celles du serveur. Si elles ne sont pas justes,
définissez la variable `TZ` dans Docker, comme `TZ: Europe/Paris`.

![La planification](../images/schedule.png)

## Enregistrer les modifications

Ce que vous modifiez n’est utilisé qu’après **Enregistrer**. Une barre jaune en bas montre combien de modifications ne sont pas
enregistrées et sur quelles pages, même quand vous changez de page. Le menu a un point à côté de ces pages. **Enregistrer** vérifie
d’abord les modifications, et **Abandonner** revient aux paramètres enregistrés.

Supprimer une liste, une clé ou un webhook demande une confirmation, puis modifie tout de suite le fichier, sans **Enregistrer**.
Vos autres modifications restent telles quelles. Les règles font partie d’un filtre, donc en supprimer une demande **Enregistrer**.

- Les modifications vont dans le fichier de configuration, qui garde ses commentaires. Elles s’appliquent dès la prochaine
  importation, sans redémarrage.
- Le fichier précédent reste à côté, et se termine par `.bak`.
- Quand quelqu’un a modifié le fichier entre-temps, la page vous demande de le recharger.
- Les paramètres qui viennent de [variables d’environnement](configuration.md#variables-denvironnement) sont verrouillés.
- Les paramètres sous `web` et `logger` ne peuvent être modifiés que dans le fichier, suivis d’un redémarrage.

## Thème, langue et téléphones

Le menu en bas de la barre latérale contient le thème : clair, sombre ou celui de votre système, en six couleurs. Il commence en
bleu. Chaque navigateur retient le sien.

Le même menu contient la langue : anglais, français ou portugais. Elle commence par celle de votre navigateur. Cette documentation
la suit aussi. Le journal, les notifications, les noms des genres et quelques erreurs rares sont toujours en anglais.

Sur un téléphone, le bouton en haut à gauche ouvre le menu.

<img src="../images/phone.png" alt="La page d’état sur un téléphone" width="300">

## Vie privée et sécurité

- La page n’affiche jamais les clés, les webhooks et les adresses des flux. Vous pouvez seulement les remplacer.
- Votre navigateur charge les affiches depuis TMDB, TheTVDB et Amazon (pour IMDb), qui peuvent voir votre adresse IP.
- Quand vous donnez un nom à la page dans un proxy, ajoutez ce nom à `web.hosts`. Les autres noms sont refusés.
- Derrière un [proxy avec connexion](sign-in.md), le menu montre qui vous êtes, d’après les en-têtes `Remote-User`, `Remote-Name`
  et `Remote-Email`. Le nom est seulement affiché, il ne donne aucun droit.
