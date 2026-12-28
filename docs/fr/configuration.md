# Configuration

La configuration est un fichier YAML, `config/seekerr.yaml`. `seekerr init` le crée, et vous pouvez le modifier dans un éditeur
ou dans l’[interface web](web-interface.md). [L’exemple](../../config/seekerr.sample.yaml) contient tous les paramètres avec une
explication, en anglais.

| Section | Ce qu’elle contient |
| --- | --- |
| `cron` | [Quand importer](#planification) |
| `web` | L’[interface web](web-interface.md) |
| `logger` | Combien écrire dans le journal, et dans quel fichier |
| `services` | Radarr, Sonarr et les [services de données](#clés), avec leurs clés |
| `notifications` | [Où envoyer les messages](notifications.md) |
| `importer` | Les [listes](lists.md) et les [filtres](filters.md) |

Après une modification, lancez `seekerr check`. Il trouve les erreurs et teste vos clés, services et listes.

Une modification dans un éditeur demande un redémarrage de `seekerr cron`. Une modification dans l’interface web, non.

## Clés

| Service | À quoi il sert | Où obtenir la clé |
| --- | --- | --- |
| Radarr, Sonarr | Ajouter des films et des séries. Il en faut un des deux | Dans Radarr ou Sonarr, sous Settings, General |
| `mdblist` | Les notes. Il faut celui-ci ou `omdb`, voir [d’où viennent les notes](filters.md#doù-viennent-les-notes). Les listes de MDBList n’en ont pas besoin | [Préférences de MDBList](https://mdblist.com/preferences/#api), gratuite pour 1000 appels par jour |
| `omdb` | Le secours pour les notes | [omdbapi.com](https://www.omdbapi.com/apikey.aspx), gratuite pour 1000 appels par jour |
| `tmdb` | Les listes de type `tmdb` | [Paramètres de TMDB](https://www.themoviedb.org/settings/api), gratuite |
| `trakt` | Les listes de type `trakt` | L’ID client d’une [application](https://trakt.tv/oauth/applications) |

Le fichier contient vos clés, ne le partagez donc pas.

## Planification

`cron` contient la minute, l’heure, le jour du mois, le mois et le jour de la semaine :

| `cron` | Quand |
| --- | --- |
| `25 */2 * * *` | Toutes les deux heures, à la minute 25, la valeur par défaut |
| `30 6 * * *` | Tous les jours à 6:30 |
| `0 20 * * 5` | Tous les vendredis à 20:00 |

Choisissez une autre minute que 0. Beaucoup de programmes utilisent la recherche de Sonarr à l’heure pile, et elle échoue
souvent à ce moment-là.

Avec Docker, la variable `TZ` définit le fuseau horaire.

## Variables d’environnement

Les paramètres hors des filtres et des listes peuvent venir de l’environnement, ce qui est utile pour les clés. Utilisez des
majuscules et `_` : `services.radarr.apiKey` devient `SEEKERR_SERVICES_RADARR_APIKEY`. `SEEKERR_CONFIG_PATH` est le dossier de la
configuration.

## Données conservées

Seekerr conserve les notes, ce qu’il vous a déjà signalé et les 100 dernières importations dans une base de données à côté de la
configuration, comme `seekerr.db`. Ainsi, un redémarrage ne répète pas les messages et n’use pas les limites quotidiennes de
MDBList et d’OMDb. Vous pouvez la supprimer.
