# Atualizar da versão 1

Mantenha o seu ficheiro de configuração. Execute `seekerr check` com a nova versão, e ele diz-lhe o que mudar.
Depois execute `seekerr import --dry-run` antes de voltar a iniciar o `seekerr cron`.

Precisa de mudar:

- **Listas do IMDb.** O IMDb impede os programas de ler as suas páginas, por isso estas listas mostram um erro e são ignoradas.
  Exporte a lista como CSV e defina `url` com o ficheiro, ou encontre uma cópia no [MDBList](https://mdblist.com).
- **RARBG.** O site acabou, por isso remova a lista.
- **Filtros**, se não tinha nenhum: os filmes precisam agora de uma classificação IMDb de 7 e de 1000 votos. Defina `minImdb: 0`
  em `filter` para adicionar tudo.
- **`minimumAvailability` e `limit`**, se não os definiu: os valores predefinidos são agora `released` e 100.

Pode limpar, mas não é obrigatório. **Atualizar o ficheiro**, na [página de estado](web-interface.md#estado), faz quase tudo:

- `services.guessIt` e `guessIt` nas listas são ignorados. O Seekerr lê os nomes dos lançamentos sozinho.
- `revision: true` liga agora `importer.nearMisses`, que não precisa de regras, e `REVISION_MOVIE` é agora `NEAR_MISSES`. As
  regras de `revision` são ignoradas. Os quase aceites só funcionam com filtros como `minImdb`, não com regras `exclude`.
- `services.resty` é agora `services.http`.
- Regras como `Ratings.Imdb != 0 && Ratings.Imdb < 7` continuam a funcionar. `minImdb: 7` é mais curto, e também rejeita filmes
  sem classificação.

Para adicionar séries, defina `services.sonarr` e adicione listas com `media: series`. Elas usam `seriesFilter`, não `filter`.

Conte com mais filmes das listas RSS do que antes: a versão 1 só processava o primeiro título de cada importação.
