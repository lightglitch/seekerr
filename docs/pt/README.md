# Documentação

O Seekerr encontra bons filmes e séries por si, e adiciona-os ao Radarr e ao Sonarr. O objetivo é uma biblioteca que cresce
sozinha, com títulos que vale a pena ver, sem ter de percorrer listas e classificações todas as semanas.

## Como funciona

1. **Lê as suas listas**: títulos populares, novidades, uma lista de títulos para ver ou um feed, de sites como MDBList, TMDB,
   Trakt, Letterboxd e AniList.
2. **Obtém as classificações** de cada título, de sites como IMDb, Rotten Tomatoes, Metacritic e Trakt.
3. **Rejeita o que não passa nos seus filtros**, como uma classificação no IMDb abaixo de 7, poucos votos, ou um género de que
   não gosta.
4. **Adiciona o resto** ao Radarr (filmes) e ao Sonarr (séries), e pode enviar-lhe uma mensagem.

Faz isto de forma agendada. O histórico mostra o que foi adicionado, e porque é que o resto não foi. Quando o
Seekerr não consegue obter as classificações de um título, não o adiciona.

O Seekerr não descarrega nada: isso é feito pelo Radarr e pelo Sonarr, com as suas definições. Também não é um sítio onde outras
pessoas pedem títulos, como o [Seerr](https://github.com/seerr-team/seerr).

## Páginas

| Página | O que explica |
| --- | --- |
| [Primeiros passos](getting-started.md) | Instalar o Seekerr, e os comandos |
| [Unraid](unraid.md) | Instalar no Unraid, e configurar no navegador |
| [Interface web](web-interface.md) | Todas as páginas: estado, histórico e definições |
| [Filtros globais](filters.md) | Classificações, géneros, regras e quase aceites |
| [Listas](lists.md) | Os sites que o Seekerr consegue ler |
| [Configuração](configuration.md) | O ficheiro, chaves, agendamento, variáveis de ambiente e dados guardados |
| [Notificações](notifications.md) | Discord, Gotify, Slack e Telegram |
| [Adicionar um início de sessão](sign-in.md) | Pôr a interface web atrás de um início de sessão, com um exemplo |
| [Atualizar da versão 1](migrating-to-v2.md) | O que mudou |

Para compilar ou alterar o Seekerr, veja [Development](../../README.md#development), em inglês.
