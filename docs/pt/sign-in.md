# Adicionar um início de sessão à interface web

A [interface web](web-interface.md) não tem um início de sessão próprio. Um proxy à frente dela pode pedi-lo. Este guia usa o
[Tinyauth](https://github.com/tinyauthapp/tinyauth) para o início de sessão e o [Caddy](https://caddyserver.com) como proxy.
Todos os ficheiros estão em [examples/tinyauth](../../examples/tinyauth).

```text
navegador ──> Caddy ──> esta pessoa tem sessão iniciada? ──> Tinyauth
                │
                └── sim ──> Seekerr
```

O Seekerr não tem nenhuma porta aberta, por isso o único caminho até ele é através do início de sessão.

## Do que precisa

- Um servidor com Docker, onde as portas 80 e 443 estejam livres
- Um domínio, com os nomes `seekerr` e `auth` a apontar para o servidor, como `seekerr.example.com` e `auth.example.com`

O Caddy obtém os certificados sozinho. Para isso, a internet tem de chegar às portas 80 e 443. Se não chegar, remova o `#`
antes de `local_certs` no [Caddyfile](../../examples/tinyauth/Caddyfile). Os navegadores mostram então um aviso até confiar no
certificado do Caddy.

## Passos

1. Copie os ficheiros de [examples/tinyauth](../../examples/tinyauth) para o servidor, e mude o nome de `.env.example` para `.env`.
2. Crie um utilizador:

   ```sh
   docker run --rm -it ghcr.io/tinyauthapp/tinyauth:v5.2.0 user create --interactive
   ```

3. Ponha o seu domínio e o utilizador em `.env`. Mantenha as plicas:

   ```sh
   DOMAIN=example.com
   USERS='nome:$2a$10$...'
   ```

4. Crie a configuração do Seekerr, a não ser que já tenha uma em `config`:

   ```sh
   docker compose run --rm seekerr init
   docker compose run --rm seekerr check
   ```

5. Inicie tudo, e abra `https://seekerr.example.com`:

   ```sh
   docker compose up -d
   ```

## Mais utilizadores, GitHub ou Google

Ponha uma vírgula entre os utilizadores em `USERS`. Todos os que podem iniciar sessão podem alterar as definições e iniciar
importações.

O Tinyauth também pode usar o GitHub, o Google ou outro serviço OAuth. Veja [a sua documentação](https://tinyauth.app).

## Com outro proxy

Authelia, Authentik, oauth2-proxy e outros também funcionam. O que importa:

- Não publique a porta 8484 do Seekerr, porque isso seria uma forma de contornar o início de sessão.
- Adicione o nome da página a `web.hosts`, ou defina `SEEKERR_WEB_HOSTS`.
- Para mostrar quem tem sessão iniciada, envie os cabeçalhos `Remote-User`, `Remote-Name` e `Remote-Email`, e remova os que vêm
  do navegador.

## Problemas

| O que vê | O que fazer |
| --- | --- |
| "este nome de servidor não é permitido" | O nome no navegador não está em `SEEKERR_WEB_HOSTS` |
| "A sua sessão terminou" | Recarregue a página para voltar a entrar |
| Um aviso sobre o certificado | Normal com `local_certs`. Caso contrário, leia `docker compose logs caddy` |
| "set it in .env" | Falta `DOMAIN` ou `USERS` em `.env` |
