# Filtros globais

Os filtros decidem que títulos das suas listas são suficientemente bons. Pode editá-los na
[interface web](web-interface.md#filtros-globais), ou no ficheiro de configuração:

```yaml
importer:
  filter:
    minImdb: 7
    minVotes: 1000
  seriesFilter:
    minImdb: 7.5
```

## Definições

`filter` é para filmes e `seriesFilter` para séries. Sem eles, um título precisa de `minImdb: 7` e `minVotes: 1000`. Uma lista
pode substituir valores individuais com o seu próprio `filter`.

| Definição | Um título precisa de |
| --- | --- |
| `minImdb`, `minVotes` | Esta classificação IMDb e este número de votos |
| `minMetacritic`, `minRottenTomatoes` | Esta classificação, se tiver uma |
| `minTrakt`, `minLetterboxd` | Esta classificação, se tiver uma: 0 a 100 no Trakt, 0 a 5 no Letterboxd. Precisa de uma chave do MDBList |
| `minAnilist` | Esta classificação do [AniList](https://anilist.co) de 0 a 100, se for um anime com classificação |
| `minScores` | Uma classificação neste número de sites, entre IMDb, Rotten Tomatoes, Metacritic, Trakt e Letterboxd |
| `minRuntime`, `minYear` | Esta duração em minutos, e este ano |
| `minUserRating` | Esta classificação do utilizador do Letterboxd, de 0,5 a 5 |
| `genres`, `excludeGenres` | Um destes géneros, e nenhum destes. Os nomes são em inglês, como `Comedy` |
| `limit` | Estar entre os primeiros títulos da lista (100, ou 0 para 1000) |
| `exclude` | Nenhuma regra que seja verdadeira |

## Regras

O `exclude` tem regras na [linguagem Expr](https://expr-lang.org/docs/language-definition) para tudo o resto:

```yaml
exclude:
  - 'Year > Now().Year()'
  - '"Horror" in Genre && Ratings.Imdb < 8'
```

As regras podem usar `Type`, `Title`, `OtherTitle` (uma tradução entre parênteses, só de feeds e do AniList), `Year`, `Genre`,
`Language`, `Runtime`, `ImdbVotes`, `CountRatings`, `Ratings.Imdb`, `Ratings.Metacritic`, `Ratings.RottenTomatoes`,
`Ratings.Trakt`, `Ratings.Letterboxd`, `Ratings.Anilist`, `UserRating`, `Imdb`, `Tmdb`, `Tvdb` e, para séries, `Seasons`,
`Status` e `Network`. `Ratings.Sites()` é o número de sites com classificação. Uma classificação que não existe é 0.

### Exemplos

Um título é rejeitado quando a regra é verdadeira. O editor da interface web tem os mesmos, em **Exemplos**.

```expr
// Ainda não lançado
Year > Now().Year()

// Terror com classificação baixa
"Horror" in Genre && Ratings.Imdb < 8

// Sem classificações dos críticos
Ratings.Metacritic == 0 && Ratings.RottenTomatoes == 0

// Poucos votos, a não ser que outros sites gostem
ImdbVotes < 2000 && !(Ratings.Letterboxd >= 3.8 && Ratings.Trakt >= 65)

// Filmes com mais de 3 horas
Type == "movie" && Runtime > 180

// Não está em inglês
!("English" in Language)

// Séries terminadas com muitas temporadas
Type == "series" && Status == "ended" && Seasons > 10
```

## Quase aceites

Com `importer.nearMisses: true`, o Seekerr avisa-o sobre títulos que quase foram adicionados, para que possa decidir. Estes
passam em todos os filtros menos numa classificação, que é no máximo 10% baixa demais: "Trakt: 67, abaixo de 70".
`import --dry-run` mostra-os sempre. Na interface web, **Adicionar** no [histórico](web-interface.md#histórico) adiciona um deles
mesmo assim. Isto só funciona para os filtros simples de classificação, não para as regras `exclude`.

## De onde vêm as classificações

| | MDBList | OMDb |
| --- | --- | --- |
| Classificações | IMDb, Rotten Tomatoes, Metacritic, Trakt, Letterboxd | IMDb, Rotten Tomatoes, Metacritic |
| `Language` nas regras | O idioma original | Todos os idiomas |

Uma chave chega, e o [MDBList](https://mdblist.com/preferences/#api) é a melhor. Com ambas, o Seekerr pergunta ao MDBList, e ao
[OMDb](https://www.omdbapi.com/apikey.aspx) só quando o MDBList:

- não conhece o título, ou não tem a sua classificação IMDb, os géneros ou o idioma
- recusa, por exemplo quando o seu limite diário é atingido

O OMDb não tem o Trakt nem o Letterboxd. Por isso, quando o MDBList recusa e o seu filtro os usa, ou usa `minScores`, os títulos
ficam à espera da próxima importação. Também esperam quando o OMDb recusa. A página e a notificação `PROBLEMS` avisam-no.
Uma classificação desconhecida nunca adiciona um título por engano.

As chaves gratuitas dos dois serviços permitem 1000 pedidos por dia. O Seekerr guarda cada resposta durante um dia, e pede ao
MDBList até 50 títulos de uma só vez. O MDBList também recusa muitos pedidos em pouco tempo. O Seekerr deixa então de lhe
perguntar durante um minuto ou mais.

Quase todos os filmes têm classificação no Trakt e no Letterboxd, por isso use um `minScores` mais alto com o MDBList.

## AniList

O AniList tem uma entrada para cada temporada de um anime. O Seekerr encontra a série certa com os IDs de
[Fribb/anime-lists](https://github.com/Fribb/anime-lists) (ODbL), que descarrega uma vez por dia. Um título de uma lista do
AniList tem a classificação dessa temporada, e os outros a da primeira temporada.

Estas classificações só são lidas quando um filtro as usa. O AniList permite 30 pedidos por minuto, por isso uma primeira
importação com muitos anime demora alguns minutos. Não contam para `minScores`.
