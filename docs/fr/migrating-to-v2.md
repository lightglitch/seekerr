# Passer de la version 1 à la 2

Gardez votre fichier de configuration. Lancez `seekerr check` avec la nouvelle version, et il vous dit ce qu’il faut changer.
Lancez ensuite `seekerr import --dry-run` avant de redémarrer `seekerr cron`.

Vous devez changer :

- **Les listes IMDb.** IMDb empêche les programmes de lire ses pages, donc ces listes affichent une erreur et sont ignorées.
  Exportez la liste en CSV et mettez le fichier dans `url`, ou trouvez une copie sur [MDBList](https://mdblist.com).
- **RARBG.** Le site a disparu, supprimez donc la liste.
- **Les filtres**, si vous n’en aviez pas : les films ont maintenant besoin d’une note IMDb de 7 et de 1000 votes. Mettez
  `minImdb: 0` sous `filter` pour tout ajouter.
- **`minimumAvailability` et `limit`**, si vous ne les aviez pas définis : les valeurs par défaut sont maintenant `released` et
  100.

Vous pouvez nettoyer, mais ce n’est pas obligatoire. **Mettre à jour le fichier**, sur la [page d’état](web-interface.md#état), fait presque tout :

- `services.guessIt` et `guessIt` dans les listes sont ignorés. Seekerr lit lui-même les noms des versions.
- `revision: true` active maintenant `importer.nearMisses`, qui n’a pas besoin de règles, et `REVISION_MOVIE` s’appelle
  `NEAR_MISSES`. Les règles de `revision` sont ignorées. Les presque acceptés ne fonctionnent qu’avec des filtres comme
  `minImdb`, pas avec les règles `exclude`.
- `services.resty` s’appelle maintenant `services.http`.
- Les règles comme `Ratings.Imdb != 0 && Ratings.Imdb < 7` fonctionnent toujours. `minImdb: 7` est plus court, et rejette aussi
  les films sans note.

Pour ajouter des séries, définissez `services.sonarr` et ajoutez des listes avec `media: series`. Elles utilisent `seriesFilter`,
pas `filter`.

Attendez-vous à plus de films des listes RSS qu’avant : la version 1 ne traitait que le premier titre de chaque importation.
