# Add a sign-in to the web interface

The [web interface](web-interface.md) has no sign-in of its own. A proxy in front of it can ask for one. This guide uses
[Tinyauth](https://github.com/tinyauthapp/tinyauth) for the sign-in and [Caddy](https://caddyserver.com) as the proxy. All files are in
[examples/tinyauth](../examples/tinyauth).

```text
browser ──> Caddy ──> is this person signed in? ──> Tinyauth
              │
              └── yes ──> Seekerr
```

Seekerr has no open port, so the only way to it is through the sign-in.

## What you need

- A server with Docker, where the ports 80 and 443 are free
- A domain, with the names `seekerr` and `auth` pointing to the server, such as `seekerr.example.com` and `auth.example.com`

Caddy gets the certificates by itself. For that, the internet must reach the ports 80 and 443. If it does not, remove the
`#` before `local_certs` in the [Caddyfile](../examples/tinyauth/Caddyfile). Browsers then show a warning until you trust
the certificate of Caddy.

## Steps

1. Copy the files of [examples/tinyauth](../examples/tinyauth) to the server, and rename `.env.example` to `.env`.
2. Create a user:

   ```sh
   docker run --rm -it ghcr.io/tinyauthapp/tinyauth:v5.2.0 user create --interactive
   ```

3. Put your domain and the user in `.env`. Keep the single quotes:

   ```sh
   DOMAIN=example.com
   USERS='name:$2a$10$...'
   ```

4. Create the configuration of Seekerr, unless you already have one in `config`:

   ```sh
   docker compose run --rm seekerr init
   docker compose run --rm seekerr check
   ```

5. Start everything, and open `https://seekerr.example.com`:

   ```sh
   docker compose up -d
   ```

## More users, GitHub or Google

Put a comma between users in `USERS`. Everybody who can sign in can change the settings and start imports.

Tinyauth can also use GitHub, Google or another OAuth service. See [its documentation](https://tinyauth.app).

## With another proxy

Authelia, Authentik, oauth2-proxy and others work too. What matters:

- Do not publish the port 8484 of Seekerr, because that would be a way around the sign-in.
- Add the name of the page to `web.hosts`, or set `SEEKERR_WEB_HOSTS`.
- To show who is signed in, send the headers `Remote-User`, `Remote-Name` and `Remote-Email`, and remove the ones that come
  from the browser.

## Problems

| What you see | What to do |
| --- | --- |
| "this host name is not allowed" | The name in the browser is not in `SEEKERR_WEB_HOSTS` |
| "Your sign-in ended" | Reload the page to sign in again |
| A warning about the certificate | Normal with `local_certs`. Otherwise read `docker compose logs caddy` |
| "set it in .env" | `DOMAIN` or `USERS` is missing in `.env` |
