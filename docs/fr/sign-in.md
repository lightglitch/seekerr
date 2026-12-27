# Ajouter une connexion à l’interface web

L’[interface web](web-interface.md) n’a pas de connexion à elle. Un proxy placé devant peut la demander. Ce guide utilise
[Tinyauth](https://github.com/tinyauthapp/tinyauth) pour la connexion et [Caddy](https://caddyserver.com) comme proxy.
Tous les fichiers sont dans [examples/tinyauth](../../examples/tinyauth).

```text
navigateur ──> Caddy ──> cette personne est-elle connectée ? ──> Tinyauth
                 │
                 └── oui ──> Seekerr
```

Seekerr n’a aucun port ouvert, donc le seul chemin vers lui passe par la connexion.

## Ce qu’il vous faut

- Un serveur avec Docker, dont les ports 80 et 443 sont libres
- Un domaine, avec les noms `seekerr` et `auth` qui pointent vers le serveur, comme `seekerr.example.com` et `auth.example.com`

Caddy obtient les certificats tout seul. Pour cela, Internet doit pouvoir atteindre les ports 80 et 443. Sinon, retirez le `#`
devant `local_certs` dans le [Caddyfile](../../examples/tinyauth/Caddyfile). Les navigateurs affichent alors un avertissement
jusqu’à ce que vous fassiez confiance au certificat de Caddy.

## Étapes

1. Copiez les fichiers de [examples/tinyauth](../../examples/tinyauth) sur le serveur, et renommez `.env.example` en `.env`.
2. Créez un utilisateur :

   ```sh
   docker run --rm -it ghcr.io/tinyauthapp/tinyauth:v5.2.0 user create --interactive
   ```

3. Mettez votre domaine et l’utilisateur dans `.env`. Gardez les guillemets simples :

   ```sh
   DOMAIN=example.com
   USERS='nom:$2a$10$...'
   ```

4. Créez la configuration de Seekerr, sauf si vous en avez déjà une dans `config` :

   ```sh
   docker compose run --rm seekerr init
   docker compose run --rm seekerr check
   ```

5. Démarrez le tout, et ouvrez `https://seekerr.example.com` :

   ```sh
   docker compose up -d
   ```

## Plus d’utilisateurs, GitHub ou Google

Mettez une virgule entre les utilisateurs dans `USERS`. Toute personne qui peut se connecter peut modifier les paramètres et
lancer des importations.

Tinyauth peut aussi utiliser GitHub, Google ou un autre service OAuth. Voir [sa documentation](https://tinyauth.app).

## Avec un autre proxy

Authelia, Authentik, oauth2-proxy et d’autres fonctionnent aussi. Ce qui compte :

- Ne publiez pas le port 8484 de Seekerr, car ce serait un moyen de contourner la connexion.
- Ajoutez le nom de la page à `web.hosts`, ou définissez `SEEKERR_WEB_HOSTS`.
- Pour montrer qui est connecté, envoyez les en-têtes `Remote-User`, `Remote-Name` et `Remote-Email`, et supprimez ceux qui
  viennent du navigateur.

## Problèmes

| Ce que vous voyez | Que faire |
| --- | --- |
| « ce nom d’hôte n’est pas autorisé » | Le nom dans le navigateur n’est pas dans `SEEKERR_WEB_HOSTS` |
| « Votre session est terminée » | Rechargez la page pour vous reconnecter |
| Un avertissement sur le certificat | Normal avec `local_certs`. Sinon, lisez `docker compose logs caddy` |
| « set it in .env » | `DOMAIN` ou `USERS` manque dans `.env` |
