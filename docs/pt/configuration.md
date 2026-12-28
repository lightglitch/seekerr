# Configuração

A configuração é um ficheiro YAML, `config/seekerr.yaml`. O `seekerr init` cria-o, e pode alterá-lo num editor ou na
[interface web](web-interface.md). [O exemplo](../../config/seekerr.sample.yaml) tem todas as definições com uma explicação, em
inglês.

| Secção | O que tem |
| --- | --- |
| `cron` | [Quando importar](#agendamento) |
| `web` | A [interface web](web-interface.md) |
| `logger` | Quanto registar, e em que ficheiro |
| `services` | Radarr, Sonarr e os [serviços de dados](#chaves), com as suas chaves |
| `notifications` | [Para onde enviar mensagens](notifications.md) |
| `importer` | As [listas](lists.md) e os [filtros](filters.md) |

Depois de uma alteração, execute `seekerr check`. Ele encontra erros e testa as suas chaves, serviços e listas.

Uma alteração num editor precisa de um reinício do `seekerr cron`. Uma alteração na interface web não.

## Chaves

| Serviço | Para que é preciso | Onde obter a chave |
| --- | --- | --- |
| Radarr, Sonarr | Adicionar filmes e séries. É preciso um deles | No Radarr ou no Sonarr, em Settings, General |
| `mdblist` | As classificações. É preciso este ou o `omdb`, veja [de onde vêm as classificações](filters.md#de-onde-vêm-as-classificações). As listas do MDBList não precisam dele | [Preferências do MDBList](https://mdblist.com/preferences/#api), gratuita para 1000 pedidos por dia |
| `omdb` | A alternativa para as classificações | [omdbapi.com](https://www.omdbapi.com/apikey.aspx), gratuita para 1000 pedidos por dia |
| `tmdb` | Listas do tipo `tmdb` | [Definições do TMDB](https://www.themoviedb.org/settings/api), gratuita |
| `trakt` | Listas do tipo `trakt` | O ID de cliente de uma [aplicação](https://trakt.tv/oauth/applications) |

O ficheiro tem as suas chaves, por isso não o partilhe.

## Agendamento

O `cron` tem o minuto, a hora, o dia do mês, o mês e o dia da semana:

| `cron` | Quando |
| --- | --- |
| `25 */2 * * *` | A cada duas horas, aos 25 minutos, o valor predefinido |
| `30 6 * * *` | Todos os dias às 6:30 |
| `0 20 * * 5` | Todas as sextas-feiras às 20:00 |

Escolha um minuto diferente de 0. Muitos programas usam a pesquisa do Sonarr exatamente à hora certa, e nessa altura ela
falha muitas vezes.

Com o Docker, a variável `TZ` define o fuso horário.

## Variáveis de ambiente

As definições fora dos filtros e das listas podem vir do ambiente, o que é útil para as chaves. Use maiúsculas e `_`:
`services.radarr.apiKey` é `SEEKERR_SERVICES_RADARR_APIKEY`. `SEEKERR_CONFIG_PATH` é a pasta da configuração.

## Dados guardados

O Seekerr guarda as classificações, o que já lhe disse e as últimas 100 importações numa base de dados ao lado da configuração,
como `seekerr.db`. Assim, um reinício não repete mensagens, nem gasta os limites diários do MDBList e do OMDb. Pode apagá-la.
