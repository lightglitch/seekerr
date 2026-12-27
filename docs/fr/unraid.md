# Unraid

Il vous faut la version 2 de Seekerr, Radarr ou Sonarr, et une [clé MDBList gratuite](https://mdblist.com/preferences/#api).

## Installer

1. Ouvrez le terminal d’Unraid et téléchargez le modèle :

   ```sh
   wget -O /boot/config/plugins/dockerMan/templates-user/my-seekerr.xml \
     https://raw.githubusercontent.com/lightglitch/seekerr/master/unraid/seekerr.xml
   ```

2. Dans Unraid, ouvrez **Docker**, puis **Add Container**, et choisissez **seekerr** sous **Template**.
3. Vérifiez le port et le dossier appdata, et choisissez **Apply**.
4. Choisissez l’icône de Seekerr, puis **WebUI**.

## Configurer

La page montre ce qui manque. Rien n’est importé avant que vous enregistriez.

1. **Radarr et Sonarr** : saisissez l’adresse et la clé d’API de l’un ou des deux, comme `http://192.168.1.100:7878`.
   `localhost` ne fonctionne pas, car c’est le conteneur lui-même. Choisissez **Tester la connexion**, puis le profil de qualité
   et le dossier racine.
2. **Services de données** : saisissez la clé MDBList. Une clé OMDb est un bon secours.
3. **Filtres globaux** et **Listes** : il y a une liste de films pour commencer. Supprimez-la si vous n’utilisez que Sonarr, et ajoutez
   une liste de séries.
4. Choisissez **Enregistrer** en bas de la page.
5. Choisissez **Simulation** en haut. L’[historique](web-interface.md#historique) montre alors ce qu’une importation ajouterait.

Ensuite, il importe toutes les deux heures. Vous pouvez choisir d’autres heures ou jours sous **Planification**.

> **La page n’a pas de connexion.** N’ouvrez pas son port à Internet. Voir [comment ajouter une connexion](sign-in.md).

## Passer de la version 1 à la 2

1. Faites une copie de `/mnt/user/appdata/seekerr`.
2. Téléchargez le modèle comme ci-dessus. Il ajoute au conteneur le port, l’interface web et le propriétaire des fichiers.
3. Sous **Add Container**, choisissez le nouveau modèle. Gardez le même dossier appdata et le même nom, pour qu’Unraid remplace
   l’ancien conteneur.
4. Lisez [ce qui a changé](migrating-to-v2.md). La configuration continue de fonctionner, et la page montre ses erreurs.

## Bon à savoir

- Les fichiers appartiennent à `nobody` et `users`, comme pour les autres conteneurs. Modifiez `PUID` et `PGID` dans la vue
  avancée pour un autre utilisateur. Seekerr change le propriétaire de tout son dossier appdata au démarrage.
- Unraid donne au conteneur son fuseau horaire, que la planification utilise.
- Pour une commande comme `seekerr check`, choisissez l’icône de Seekerr, puis **Console**.
- La configuration contient vos clés, faites donc attention en partageant le dossier appdata.
