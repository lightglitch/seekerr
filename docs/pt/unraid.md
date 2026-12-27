# Unraid

Precisa da versão 2 do Seekerr, do Radarr ou do Sonarr, e de uma [chave gratuita do MDBList](https://mdblist.com/preferences/#api).

## Instalar

1. Abra o terminal do Unraid e descarregue o modelo:

   ```sh
   wget -O /boot/config/plugins/dockerMan/templates-user/my-seekerr.xml \
     https://raw.githubusercontent.com/lightglitch/seekerr/master/unraid/seekerr.xml
   ```

2. No Unraid, abra **Docker**, depois **Add Container**, e escolha **seekerr** em **Template**.
3. Verifique a porta e a pasta appdata, e escolha **Apply**.
4. Escolha o ícone do Seekerr, e depois **WebUI**.

## Configurar

A página mostra o que falta. Nada é importado até guardar.

1. **Radarr e Sonarr**: introduza o endereço e a chave da API de um ou de ambos, como `http://192.168.1.100:7878`. `localhost`
   não funciona, porque é o próprio contentor. Escolha **Testar ligação**, e depois o perfil de qualidade e a pasta raiz.
2. **Serviços de dados**: introduza a chave do MDBList. Uma chave do OMDb é uma boa alternativa.
3. **Filtros globais** e **Listas**: há uma lista de filmes para começar. Remova-a se só usa o Sonarr, e adicione uma lista de séries.
4. Escolha **Guardar** no fundo da página.
5. Escolha **Simulação** no topo. O [histórico](web-interface.md#histórico) mostra então o que uma importação adicionaria.

Depois disto, importa a cada duas horas. Pode escolher outras horas ou dias em **Agendamento**.

> **A página não tem início de sessão.** Não abra a sua porta à internet. Veja [como adicionar um início de sessão](sign-in.md).

## Atualizar da versão 1

1. Faça uma cópia de `/mnt/user/appdata/seekerr`.
2. Descarregue o modelo como acima. Ele adiciona ao contentor a porta, a interface web e o dono dos ficheiros.
3. Em **Add Container**, escolha o novo modelo. Defina a mesma pasta appdata e o mesmo nome de antes, para que o Unraid
   substitua o contentor antigo.
4. Leia [o que mudou](migrating-to-v2.md). A configuração continua a funcionar, e a página mostra os seus erros.

## Bom saber

- Os ficheiros pertencem a `nobody` e `users`, como nos outros contentores. Altere `PUID` e `PGID` na vista avançada para outro
  utilizador. O Seekerr altera o dono de tudo o que está na sua pasta appdata quando arranca.
- O Unraid dá ao contentor o seu fuso horário, que o agendamento usa.
- Para um comando como `seekerr check`, escolha o ícone do Seekerr, e depois **Console**.
- A configuração tem as suas chaves, por isso tenha cuidado ao partilhar a pasta appdata.
