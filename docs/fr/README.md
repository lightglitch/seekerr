# Documentation

Seekerr trouve de bons films et de bonnes séries pour vous, et les ajoute à Radarr et à Sonarr. Le but est une bibliothèque qui
grandit toute seule, avec des titres qui valent la peine d’être vus, sans parcourir des listes et des notes chaque semaine.

## Comment ça marche

1. **Il lit vos listes** : titres populaires, nouveautés, une liste de titres à voir ou un flux, de sites comme MDBList, TMDB,
   Trakt, Letterboxd et AniList.
2. **Il récupère les notes** de chaque titre, de sites comme IMDb, Rotten Tomatoes, Metacritic et Trakt.
3. **Il écarte ce qui ne passe pas vos filtres**, comme une note IMDb inférieure à 7, peu de votes, ou un genre que vous n’aimez
   pas.
4. **Il ajoute le reste** à Radarr (films) et à Sonarr (séries), et peut vous envoyer un message.

Il le fait selon une planification. L’historique montre ce qui a été ajouté, et pourquoi le reste ne l’a pas été. Quand
Seekerr ne peut pas récupérer les notes d’un titre, il ne l’ajoute pas.

Seekerr ne télécharge rien : Radarr et Sonarr s’en chargent, avec vos paramètres. Ce n’est pas non plus un endroit où d’autres
personnes demandent des titres, comme [Seerr](https://github.com/seerr-team/seerr).

## Pages

| Page | Ce qu’elle explique |
| --- | --- |
| [Premiers pas](getting-started.md) | Installer Seekerr, et les commandes |
| [Unraid](unraid.md) | Installer sur Unraid, et configurer dans le navigateur |
| [Interface web](web-interface.md) | Toutes les pages : état, historique et paramètres |
| [Filtres globaux](filters.md) | Notes, genres, règles et presque acceptés |
| [Listes](lists.md) | Les sites que Seekerr sait lire |
| [Configuration](configuration.md) | Le fichier, les clés, la planification, les variables d’environnement et les données conservées |
| [Notifications](notifications.md) | Discord, Gotify, Slack et Telegram |
| [Ajouter une connexion](sign-in.md) | Mettre l’interface web derrière une connexion, avec un exemple |
| [Passer de la version 1 à la 2](migrating-to-v2.md) | Ce qui a changé |

Pour compiler ou modifier Seekerr, voir [Development](../../README.md#development), en anglais.
