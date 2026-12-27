# Seekerr with a sign-in

The page of Seekerr has no sign-in. This example puts [Tinyauth](https://github.com/tinyauthapp/tinyauth) in front of
it, with [Caddy](https://caddyserver.com) as the proxy. Users and passwords are in one file, and Tinyauth can also use
GitHub, Google or another OAuth service, see [its documentation](https://tinyauth.app).

You need a domain with the names `seekerr` and `auth` pointing to your server, such as `seekerr.example.com` and
`auth.example.com`. Caddy gets the certificates, for which the internet must reach the ports 80 and 443 of the server. If
it does not, uncomment `local_certs` in the [Caddyfile](Caddyfile).

1. Copy the files of this folder to your server, and rename `.env.example` to `.env`.
2. Create a user, and put it in `.env` together with your domain:

   ```sh
   docker run --rm -it ghcr.io/tinyauthapp/tinyauth:v5.2.0 user create --interactive
   ```

3. Create the configuration of Seekerr, unless you already have one in `config`:

   ```sh
   docker compose run --rm seekerr init
   docker compose run --rm seekerr check
   ```

4. Start everything with `docker compose up -d`, and open `https://seekerr.example.com`.

Do not publish the port 8484 of Seekerr, because that would be a way around the sign-in. Everybody who can sign in can
change the settings and start imports.
