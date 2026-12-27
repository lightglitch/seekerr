# Premiers pas

Il vous faut :

- [Radarr](https://radarr.video) pour les films, [Sonarr 4](https://sonarr.tv) pour les séries, ou les deux
- Une [clé MDBList gratuite](https://mdblist.com/preferences/#api), pour les notes. Une [clé OMDb gratuite](https://www.omdbapi.com/apikey.aspx) est un bon secours

## Avec Docker

Copiez [docker-compose.yml](../../docker-compose.yml) dans un dossier vide et lancez :

```sh
docker compose run --rm seekerr init               # pose quelques questions et crée config/seekerr.yaml
docker compose run --rm seekerr check              # teste les clés, les services et les listes
docker compose run --rm seekerr import --dry-run   # montre ce qui serait ajouté
docker compose up -d                               # importe toutes les deux heures
```

Sous Linux, Docker crée la configuration en tant que root : lancez `sudo chown $USER config/seekerr.yaml` pour la modifier.

Vous pouvez aussi le faire dans le navigateur : mettez `SEEKERR_WEB_ENABLED` à `true` et publiez le port 8484 avant le premier
démarrage, et l’[interface web](web-interface.md) montre ce qui manque.

Pour exécuter Seekerr avec un autre utilisateur, définissez `PUID` et `PGID`. Les fichiers de `config` appartiennent alors à cet
utilisateur. Pour Unraid, voir [sa page](unraid.md).

## Sans Docker

Téléchargez une [version](https://github.com/lightglitch/seekerr/releases) et lancez `seekerr init`, `seekerr check`,
`seekerr import --dry-run` et `seekerr cron`.

## Ce qui arrive aux nouveaux titres

Seekerr ne lance aucune recherche tant que vous n’activez pas `searchForMovie` ou `searchForMissing`. Les nouveaux titres sont
pourtant surveillés, donc Radarr et Sonarr peuvent les télécharger quand une version paraît. Mettez `monitored: false` pour
Radarr et `monitor: none` pour Sonarr afin de seulement remplir la bibliothèque.

## Commandes

| Commande | Ce qu’elle fait |
| --- | --- |
| `seekerr init` | Crée un fichier de configuration, avec les profils et les dossiers de votre Radarr et Sonarr |
| `seekerr check` | Teste tout sans rien modifier. `--notify` envoie aussi un message de test |
| `seekerr import` | Importe une fois. `--dry-run` montre seulement le résultat, `--list nom` utilise une seule liste |
| `seekerr cron` | Reste en marche et importe selon une planification |
| `seekerr version` | Affiche la version |

Utilisez `--config fichier` pour une configuration qui n’est pas dans `config/seekerr.yaml`, et `--help` pour toutes les options.

## Ensuite

1. Activez l’[interface web](web-interface.md) pour voir ce que font les importations.
2. Choisissez vos [filtres globaux](filters.md) et ajoutez des [listes](lists.md).
3. Recevez des [notifications](notifications.md).
