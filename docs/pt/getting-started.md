# Primeiros passos

Precisa de:

- [Radarr](https://radarr.video) para filmes, [Sonarr 4](https://sonarr.tv) para séries, ou ambos
- Uma [chave gratuita do MDBList](https://mdblist.com/preferences/#api), para as classificações. Uma [chave gratuita do OMDb](https://www.omdbapi.com/apikey.aspx) é uma boa alternativa

## Com Docker

Copie o [docker-compose.yml](../../docker-compose.yml) para uma pasta vazia e execute:

```sh
docker compose run --rm seekerr init               # faz algumas perguntas e cria config/seekerr.yaml
docker compose run --rm seekerr check              # testa as chaves, os serviços e as listas
docker compose run --rm seekerr import --dry-run   # mostra o que seria adicionado
docker compose up -d                               # importa a cada duas horas
```

No Linux, o Docker cria a configuração como root: execute `sudo chown $USER config/seekerr.yaml` para a editar.

Também pode fazer isto no navegador: defina `SEEKERR_WEB_ENABLED` como `true` e publique a porta 8484 antes do primeiro
arranque, e a [interface web](web-interface.md) mostra o que falta.

Para executar o Seekerr com outro utilizador, defina `PUID` e `PGID`. Os ficheiros em `config` passam então a pertencer a esse
utilizador. Para o Unraid, veja [a sua página](unraid.md).

## Sem Docker

Descarregue uma [versão](https://github.com/lightglitch/seekerr/releases) e execute `seekerr init`, `seekerr check`,
`seekerr import --dry-run` e `seekerr cron`.

## O que acontece aos novos títulos

O Seekerr não inicia nenhuma procura até ligar `searchForMovie` ou `searchForMissing`. No entanto, os novos títulos são
monitorizados, por isso o Radarr e o Sonarr podem transferi-los quando aparecer um lançamento. Defina `monitored: false` para o
Radarr e `monitor: none` para o Sonarr para apenas preencher a biblioteca.

## Comandos

| Comando | O que faz |
| --- | --- |
| `seekerr init` | Cria um ficheiro de configuração, com os perfis e as pastas do seu Radarr e Sonarr |
| `seekerr check` | Testa tudo sem alterar nada. `--notify` também envia uma mensagem de teste |
| `seekerr import` | Importa uma vez. `--dry-run` só mostra o resultado, `--list nome` usa uma única lista |
| `seekerr cron` | Fica em execução e importa segundo um agendamento |
| `seekerr version` | Mostra a versão |

Use `--config ficheiro` para uma configuração que não está em `config/seekerr.yaml`, e `--help` para ver todas as opções.

## A seguir

1. Ligue a [interface web](web-interface.md) para ver o que as importações fazem.
2. Escolha os seus [filtros globais](filters.md) e adicione [listas](lists.md).
3. Receba [notificações](notifications.md).
