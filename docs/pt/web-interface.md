# Interface web

O `seekerr cron` pode servir uma página que mostra o que as importações fazem, e onde pode alterar as definições. As imagens
aqui têm dados de exemplo, e estão em inglês.

![A página do estado](../images/status.png)

## Ligar a página

A página está desligada por predefinição. Ligue-a no ficheiro de configuração, e reinicie o `seekerr cron`:

```yaml
web:
  enabled: true
  listen: ":8484"
```

Depois abra a porta 8484 desse computador, como `http://192.168.1.100:8484`. Com o Docker, remova o `#` antes de `ports` e de
`SEEKERR_WEB_ENABLED` no [docker-compose.yml](../../docker-compose.yml).

Quando a configuração ainda não existe, ou tem erros, a página mostra o que falta. Nada é importado até guardar uma completa.

> **A página não tem início de sessão.** Quem a conseguir abrir pode iniciar importações e alterar as definições. Use-a só numa
> rede em que confia, e nunca abra a porta à internet. Para a usar de fora, [adicione um início de sessão](sign-in.md).

O menu também tem esta documentação, para a versão que usa. A versão está no fim do menu ao fundo da barra
lateral, com uma ligação para o Seekerr no GitHub.

## Estado

- **No topo**, em todas as páginas: quando começa a próxima importação, ou o progresso da que está em curso. **Simulação** mostra
  o que uma importação faria, sem adicionar nada. **Importar agora** adiciona o que passa nos seus filtros. **Parar** termina uma
  importação.
- **Problemas das últimas importações**: cada lista mostra os da sua própria última importação, até que uma importação ou
  simulação dessa lista funcione. **Ocultar** esconde-os neste navegador até haver um novo.
- **Verifique a configuração**: definições com um erro ou um nome antigo. **Atualizar o ficheiro** corrige as antigas e mantém
  os seus valores. O ficheiro anterior fica guardado ao lado, com a terminação `.bak`.
- **Adicionados**: quantos títulos as últimas 100 importações adicionaram.
- **Radarr** e **Sonarr**: se funcionam, e a sua versão. A seta verifica-os novamente.
- **Classificações**: os serviços que dão as classificações.
- **Últimos adicionados**: os títulos mais recentes. O cartão grande tem o que tem a melhor classificação IMDb. Escolha um cartaz
  para ver os seus detalhes.
- **Listas**: a última importação de cada lista, com os seus resultados ou o seu erro. Uma lista também pode ser importada sozinha
  aqui. O seu nome abre as suas definições.

## Histórico

As últimas 100 importações, e o que aconteceu a cada título.

![O histórico, com uma tabela de títulos](../images/history.png)

Cada importação verifica novamente os mesmos títulos. Um título com o mesmo resultado na mesma lista tem uma só linha, com a
importação mais recente e quantas vezes aconteceu. Quando o resultado muda, há uma linha nova.

Escolha a data de uma importação para ver só os seus títulos. Também pode procurar por título, e filtrar por tipo (filmes ou
séries), resultado ou lista.

**Limpar histórico** remove todas as importações e os seus resultados, também da página do estado. Não altera o Radarr nem o
Sonarr.

| Resultado | Significado |
| --- | --- |
| Adicionado, Seria adicionado | Passou nos filtros. Seria adicionado, se fosse uma simulação |
| Quase aceite | Só uma classificação era um pouco baixa demais, veja [quase aceites](filters.md#quase-aceites) |
| Rejeitado | Não passou nos filtros, ou o Radarr ou o Sonarr não o conhece. O motivo está ao lado |
| Já existe | Está no Radarr ou no Sonarr |
| Excluído | Está nas exclusões do Radarr ou do Sonarr, muitas vezes porque o apagou |
| Falhou | Algo correu mal, e a próxima importação tenta de novo |

As cores das classificações comparam-nas com o filtro da lista:

- **Verde** atinge o mínimo.
- **Vermelho**, com uma seta, está abaixo do mínimo.
- **Cinzento** não tem mínimo.

Usam as definições atuais, por isso podem ser diferentes de um resultado antigo. Não conhecem as suas
[regras](filters.md#regras). `RT` é o Rotten Tomatoes, `MC` é o Metacritic e `LB` é o Letterboxd. Os títulos que já existem têm
as classificações que o Radarr e o Sonarr conhecem. Um título sem classificações foi rejeitado antes de o Seekerr as pedir, ou
está excluído.

Escolha um título para ver a sua sinopse, classificações, motivo, e ligações para o IMDb, TMDB, TheTVDB, Trakt, Letterboxd e
MDBList:

![Os detalhes de um título](../images/title.png)

Um quase aceite tem um botão para o adicionar ao Radarr ou ao Sonarr mesmo assim, na tabela e nos seus detalhes. Usa a qualidade,
a pasta e as outras definições da sua lista, mas não o filtro. Os títulos excluídos ou que já existem não são adicionados.

## Filtros globais

O que um título precisa, para todas as listas. Os filmes e as séries têm os seus próprios filtros.

![Os filtros](../images/filters.png)

- **Classificações mínimas**: todos os títulos têm de atingir o primeiro grupo. Os outros só contam quando o título tem essa
  classificação.
- **Géneros, duração e ano**
- **Regras**: para tudo o resto. Um título é rejeitado quando uma delas é verdadeira. Veja [regras](filters.md#regras). O editor
  sugere o que pode vir a seguir, e mostra os erros enquanto escreve. **Exemplos** tem algumas para começar.
- **Tamanho**: quantos títulos ler do início de cada lista.

## Listas

Um cartão para cada lista. Escolha um para o alterar, ou escreva um nome em **Nova lista** para adicionar uma.

O interruptor de um cartão desativa ou ativa a sua lista de imediato, sem **Guardar**. As importações ignoram uma lista desativada, também numa
simulação, e as suas definições ficam. Ainda pode adicionar os seus [quase aceites](filters.md#quase-aceites) a partir do histórico.

![Os cartões das listas](../images/lists.png)

![As definições de uma lista](../images/list.png)

- **Origem**: o tipo, se tem filmes, séries ou ambos, e o endereço. Veja [todos os tipos](lists.md#tipos).
- **Destino**: o perfil de qualidade, a pasta raiz e, para séries, o que monitorizar. **Geral** usa os do Radarr ou do Sonarr.
- **Filtro desta lista**: só o que deve ser diferente dos filtros globais. Um campo vazio mostra o valor global.

## Radarr e Sonarr

![As definições do Radarr e do Sonarr](../images/libraries.png)

- **Testar ligação** experimenta o que está no cartão, mesmo antes de o guardar.
- Depois de alterar o endereço, introduza novamente a chave da API. De outra forma, alguém poderia enviar a sua chave para outro
  servidor.
- Os perfis de qualidade e as pastas raiz vêm do Radarr e do Sonarr. Enquanto eles não respondem, pode escrever o nome.
- **Procurar de imediato** inicia uma procura por cada novo título. Sem isso, o Radarr e o Sonarr esperam por novos lançamentos.

## Serviços de dados

As chaves dos serviços com classificações e listas, e se falta uma de que precisa. Veja
[onde obter as chaves](configuration.md#chaves). **Testar** experimenta a chave ao lado, mesmo antes de a guardar. Faz um pedido,
que conta para o limite diário.

![Os serviços de dados](../images/services.png)

## Notificações

Introduza o [webhook](notifications.md#webhooks) de um serviço para o ligar, e escolha na tabela o que ele envia.

![Os serviços de notificação e os seus eventos](../images/notifications.png)

Não é possível remover o último evento de um serviço, porque um serviço sem eventos recebe todos. Remova o webhook para o
desligar.

## Agendamento

Quando importar, e quanto tempo esperar pelos outros serviços. **Com que frequência** tem estas opções:

- **Várias vezes por dia**, de hora a hora até a cada 12 horas
- **Todos os dias**, a uma hora
- **Em alguns dias** da semana, a uma hora
- **Personalizado**, para tudo o resto, com uma [expressão cron](configuration.md#agendamento)

A página mostra as próximas importações antes de guardar. As horas são as do servidor. Quando não estão certas, defina a variável
`TZ` no Docker, como `TZ: Europe/Lisbon`.

![O agendamento](../images/schedule.png)

## Guardar alterações

O que edita só é usado depois de **Guardar**. Uma barra amarela no fundo mostra quantas alterações não estão guardadas e em que
páginas, mesmo quando muda de página. O menu tem um ponto ao lado dessas páginas. **Guardar** verifica primeiro as alterações, e
**Descartar** volta às definições guardadas.

Remover uma lista, chave ou webhook pede confirmação, e depois altera logo o ficheiro, sem **Guardar**. As suas outras alterações
ficam como estão. As regras fazem parte de um filtro, por isso remover uma precisa de **Guardar**.

- As alterações vão para o ficheiro de configuração, que mantém os seus comentários. Funcionam a partir da próxima importação, sem
  reiniciar.
- O ficheiro anterior fica ao lado, e termina em `.bak`.
- Quando alguém alterou o ficheiro entretanto, a página pede-lhe que o carregue novamente.
- As definições que vêm de [variáveis de ambiente](configuration.md#variáveis-de-ambiente) estão bloqueadas.
- As definições em `web` e `logger` só podem ser alteradas no ficheiro, seguidas de um reinício.

## Tema, idioma e telemóveis

O menu no fundo da barra lateral tem o tema: claro, escuro ou o do seu sistema, em seis cores. Começa com azul. Cada navegador
lembra-se do seu.

O mesmo menu tem o idioma: inglês, francês ou português. Começa com o do seu navegador. Esta documentação também o segue. O
registo, as notificações, os nomes dos géneros e alguns erros raros são sempre em inglês.

Num telemóvel, o botão no canto superior esquerdo abre o menu.

<img src="../images/phone.png" alt="A página do estado num telemóvel" width="300">

## Privacidade e segurança

- A página nunca mostra chaves, webhooks e endereços de feeds. Só os pode substituir.
- O seu navegador carrega os cartazes do TMDB, TheTVDB e Amazon (para o IMDb), que podem ver o seu endereço IP.
- Quando dá um nome à página num proxy, adicione o nome a `web.hosts`. Os outros nomes são recusados.
- Atrás de um [proxy com início de sessão](sign-in.md), o menu mostra quem é, a partir dos cabeçalhos `Remote-User`,
  `Remote-Name` e `Remote-Email`. O nome só é mostrado, não dá permissões.
