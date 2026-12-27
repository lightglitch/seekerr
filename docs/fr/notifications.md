# Notifications

Seekerr peut envoyer des messages vers Discord, Gotify, Slack et Telegram. Chaque service a son propre webhook et ses événements.
Vous pouvez les modifier dans l’[interface web](web-interface.md#notifications), ou dans le fichier de configuration :

```yaml
notifications:
  gotify:
    webhook: "http://192.168.1.100:8070/message?token=XXXX"
    events: [ADDED_MOVIE, ADDED_SERIES, PROBLEMS]
```

## Webhooks

| Service | `webhook` |
| --- | --- |
| `discord` | `https://discord.com/api/webhooks/...`, dans les paramètres d’un salon |
| `gotify` | `http://host/message?token=XXXX`, avec le jeton d’une application |
| `slack` | `https://hooks.slack.com/services/...` |
| `telegram` | `https://api.telegram.org/bot<token>/sendMessage?chat_id=<id>` |

## Événements

| Événement | Quand |
| --- | --- |
| `ADDED_MOVIE`, `ADDED_SERIES` | Quelque chose a été ajouté, un message pour chacun |
| `NEAR_MISSES` | Il y a de nouveaux [presque acceptés](filters.md#presque-acceptés), en un seul message |
| `PROBLEMS` | Une liste ou un service a cessé de fonctionner ou refonctionne, ou un titre n’a pas pu être ajouté. Une seule fois par problème |
| `FINISH_ALL_FEEDS` | Une importation a ajouté quelque chose, en un seul message |
| `START_FEED`, `FINISH_FEED` | La même chose pour chaque liste |

Sans `events`, ils sont tous envoyés. `seekerr check --notify` envoie un message de test. Les messages sont en anglais.
