# Notificações

O Seekerr pode enviar mensagens para o Discord, Gotify, Slack e Telegram. Cada serviço tem o seu webhook e os seus eventos. Pode
editá-los na [interface web](web-interface.md#notificações), ou no ficheiro de configuração:

```yaml
notifications:
  gotify:
    webhook: "http://192.168.1.100:8070/message?token=XXXX"
    events: [ADDED_MOVIE, ADDED_SERIES, PROBLEMS]
```

## Webhooks

| Serviço | `webhook` |
| --- | --- |
| `discord` | `https://discord.com/api/webhooks/...`, das definições de um canal |
| `gotify` | `http://host/message?token=XXXX`, com o token de uma aplicação |
| `slack` | `https://hooks.slack.com/services/...` |
| `telegram` | `https://api.telegram.org/bot<token>/sendMessage?chat_id=<id>` |

## Eventos

| Evento | Quando |
| --- | --- |
| `ADDED_MOVIE`, `ADDED_SERIES` | Algo foi adicionado, uma mensagem por cada |
| `NEAR_MISSES` | Há novos [quase aceites](filters.md#quase-aceites), numa só mensagem |
| `PROBLEMS` | Uma lista ou serviço deixou de funcionar ou voltou a funcionar, ou um título não pôde ser adicionado. Só uma vez por cada problema |
| `FINISH_ALL_FEEDS` | Uma importação adicionou algo, numa só mensagem |
| `START_FEED`, `FINISH_FEED` | O mesmo para cada lista |

Sem `events`, são enviados todos. `seekerr check --notify` envia uma mensagem de teste. As mensagens são em inglês.
