# Notifications

Seekerr can send messages to Discord, Gotify, Slack and Telegram. Each service has its own webhook and events. You can edit
them in the [web interface](web-interface.md#notifications), or in the configuration file:

```yaml
notifications:
  gotify:
    webhook: "http://192.168.1.100:8070/message?token=XXXX"
    events: [ADDED_MOVIE, ADDED_SERIES, PROBLEMS]
```

## Webhooks

| Service | `webhook` |
| --- | --- |
| `discord` | `https://discord.com/api/webhooks/...`, from the settings of a channel |
| `gotify` | `http://host/message?token=XXXX`, with the token of an application |
| `slack` | `https://hooks.slack.com/services/...` |
| `telegram` | `https://api.telegram.org/bot<token>/sendMessage?chat_id=<id>` |

## Events

| Event | When |
| --- | --- |
| `ADDED_MOVIE`, `ADDED_SERIES` | Something was added, one message each |
| `NEAR_MISSES` | There are new [near misses](filters.md#near-misses), in one message |
| `PROBLEMS` | A list or service stopped working or works again, or an item could not be added. Only once for each problem |
| `FINISH_ALL_FEEDS` | An import added something, in one message |
| `START_FEED`, `FINISH_FEED` | The same for each list |

Without `events`, all of them are sent. `seekerr check --notify` sends a test message.
