# Lunokod: Política de Privacidade

*Atualizada em 1º de janeiro de 2027. Para falar conosco: “Relatar um problema” no app ou, em público, [no GitHub](https://github.com/semenov/lunokod/issues).*

Lunokod é um app para iPhone, iPad,<!--android Android,android--> Mac e Linux que conversa com agentes de programação, como o Claude Code ou o Codex, que rodam **no seu próprio computador**. Em resumo:

- Seus chats, tarefas e arquivos ficam no seu computador e nos seus dispositivos. Não podemos lê-los.
- Entre os seus dispositivos e o seu computador, eles trafegam com criptografia de ponta a ponta, diretamente ou pelo nosso servidor.
- O que você escreve a um agente vai do seu computador para a empresa que faz esse agente, na sua conta lá.
- Não há anúncios, nem análise de uso, nem rastreamento, e não vendemos nada sobre você.

## O que fica nos seus dispositivos

- As chaves que conectam este dispositivo ao seu computador, nas Chaves do sistema; no Mac e no Linux, em arquivos que só o seu usuário pode ler.<!--android No Android, elas são criptografadas com uma chave guardada pelo sistema.android-->
- Mensagens e respostas dadas em notificações que ainda não foram enviadas, entre elas o que você compartilhou de outros apps com Lunokod, o que você digitou e não enviou, e pequenas marcas, como quais pastas estão abertas. Para que o compartilhamento funcione, também os nomes dos seus computadores, projetos e tópicos. Os chats em si são carregados do seu computador.
- Se você usa o ditado, o modelo de fala (cerca de 480 MB ou menos, baixado uma vez do nosso servidor).

Excluir o app apaga tudo isso, exceto as chaves, que o iOS pode manter nas Chaves do sistema. Para torná-las inúteis, remova antes o dispositivo: Ajustes, Esquecer este Mac, ou Ajustes, Dispositivos em outro dispositivo.

## O que fica no seu computador

O programa Lunokod guarda ali os chats, as tarefas, os arquivos que você anexou, os segredos que você confiou a ele e a lista de dispositivos conectados. Tudo fica nas pastas do seu próprio usuário. Para removê-lo, use `~/.local/bin/lunokod uninstall`, que pergunta o que fazer com os chats.

## O que o nosso servidor vê

Nosso servidor (o relay, lunokod.semenov.ai) conecta os seus dispositivos ao seu computador quando eles não estão na mesma rede e repassa as notificações. Ele não tem as chaves do que passa por ele. Ele vê, porque é necessário:

- **os endereços de rede (IP)** do seu computador e dos seus dispositivos;
- o **ID** do computador, um número de aparência aleatória gerado a partir da chave dele, e as chaves públicas dos dispositivos que se conectam a ele;
- **quando** eles se conectam e **quanto** passa.

Disso:

- **Somente na memória**: endereços de rede e marcas das chaves dos dispositivos, para conter abusos. São esquecidos em cerca de dois dias depois da última conexão do computador, e sempre que o servidor reinicia. Os endereços não são gravados no log nem em disco.
- **No log do servidor**: os oito primeiros caracteres do ID do computador, quando ele se conectou e se desconectou, o horário e o tamanho dos arquivos, notificações e relatos de problemas que o servidor repassou, e que um login foi solicitado. Nada de endereços, e-mails, nomes ou conteúdo. O log tem tamanho fixo (30 MB), e as linhas mais antigas são sobrescritas.
- **Os arquivos** que você anexa ou abre ficam no servidor criptografados, com uma chave que o servidor não tem, até serem baixados, por uma hora no máximo.

Na mesma rede, seus dispositivos podem falar diretamente com o computador, e então os chats nem passam pelo nosso servidor.

## Em um navegador

O Lunokod também abre em um navegador, em qualquer dispositivo, em [web.lunokod.app](https://web.lunokod.app). O navegador é conectado ao seu computador como qualquer outro dispositivo: as conversas passam criptografadas pelo nosso servidor e não conseguimos lê-las. O navegador guarda a chave dele de uma forma que a página não consegue entregar, o que você digitou e não enviou, e pequenas marcas como o idioma. O Safari não consegue guardar uma chave dessa forma, então lá ela fica guardada criptografada, e quem substituísse a página poderia levar a própria chave. “Desconectar este navegador” apaga a chave.

**A própria página vem do nosso servidor** toda vez que você a abre. Quem conseguisse invadir o servidor e trocá-la veria as conversas de quem a abrisse naquele momento e poderia escrever aos agentes em nome dessas pessoas. Se elas tivessem permitido o microfone à página, também poderia ouvi-las enquanto ela estivesse aberta. Os apps não têm esse risco.

## Seu e-mail, se você o informar

O e-mail é opcional, tudo funciona sem ele. Se você informar um (Ajustes, E-mail, ou `~/.local/bin/lunokod login`), nosso servidor guarda: o e-mail, os nomes e tipos dos seus computadores e dos dispositivos deles (“iPhone da Ana”, iPhone), quando cada um foi adicionado e visto pela última vez. Ele serve para fazer o login dos seus computadores, e para mais nada: não enviamos newsletters.

“Sair” tira esse computador e os dispositivos dele desse registro; o e-mail é excluído junto com o último computador. “Excluir o e-mail do servidor”, no mesmo lugar, exclui o registro inteiro de uma vez: o e-mail, todos os computadores e os dispositivos deles. Você também pode nos escrever, e nós o excluímos.

## Quando você relata um problema

“Relatar um problema” nos envia o que você escreveu, o seu e-mail, se você o informou para receber resposta, as versões, o tipo de dispositivo e os logs técnicos do app e do programa no seu computador, sem nomes nem conteúdo. Tudo é mostrado a você, palavra por palavra, antes do envio. Nada é enviado sem o seu toque. Ao contrário dos seus chats, este relato o nosso servidor pode ler: ele o guarda até que o e-mail com ele chegue a nós, por um mês no máximo. Guardamos esse e-mail pelo tempo necessário para encontrar e corrigir o problema.

## Backups

**Backups** do servidor são feitos toda noite, criptografados, e guardados por até seis meses. O que você excluiu, e os arquivos que por acaso estavam a caminho naquele momento (ainda criptografados com a sua chave), sai deles à medida que expiram.

## Quem mais recebe algo

- **As empresas dos agentes.** Suas mensagens, os anexos e os arquivos do projeto que um agente lê são enviados pelo agente no seu computador à empresa que o faz ou ao serviço cujo modelo você escolheu: Anthropic (Claude), OpenAI (Codex), Google (Antigravity), OpenCode e o provedor do modelo. Se o Claude estiver lá, ele também recebe o readme e a lista de arquivos dos seus projetos, para escrever descrições curtas deles. Isso acontece na sua própria conta e conforme os termos e as políticas de privacidade dessas empresas. Nós não ficamos entre você e elas. Antes da primeira mensagem a cada agente, o app diz quem recebe os dados e pede o seu consentimento. Você pode revogá-lo em Ajustes, “Dados para agentes”. Para coisas pequenas (verificar uma etapa arriscada, dar nome a um chat), Lunokod também pode consultar outro agente em que você entrou no computador: ele recebe só o necessário para isso.
- **Apple**, para entregar notificações: o endereço do dispositivo para notificações e um texto criptografado com uma chave que só o seu dispositivo e o seu computador têm. A Apple vê que há uma nova mensagem, não o que ela diz. O andamento do trabalho na Tela Bloqueada e no widget segue o mesmo caminho: a Apple e o nosso servidor veem que algo está sendo feito, e quando, mas não o quê.
- **Google**, para entregar notificações a um telefone com Android, depois que você as permitir nele: o mesmo, o endereço do app para notificações e o texto criptografado. O Google vê que há uma nova mensagem e quando, não o que ela diz. Deixamos o Google Analytics de fora.
- **Resend** (resend.com), que envia os nossos e-mails: o seu endereço de e-mail e a mensagem de login, com o nome do seu computador e um link válido por 15 minutos; e os problemas que você relata, a caminho de nós.
- **GitHub**, onde ficam os nossos programas: o programa no seu computador procura lá uma versão nova a cada poucas horas, e os apps para<!--android Android,android--> Mac e Linux são baixados de lá. O GitHub vê o endereço de rede, como em qualquer download.
- **GitHub ou outros sites**, fora isso, só se você abrir um link ou tocar para mostrar uma imagem que está lá: esse site vê o seu endereço, como em um navegador.

## Para que o app pede permissão

- **Microfone**: para ditar. A fala vira texto no próprio dispositivo ou no seu próprio computador, se você escolher isso nos ajustes e sempre que ditar em um navegador; nesse caso, ela vai criptografada até ele. As gravações não são guardadas em lugar nenhum e nunca chegam a nós. As respostas são lidas em voz alta pelas vozes do próprio sistema, no dispositivo.
- **Câmera**: para ler o código de conexão e tirar fotos que você anexa. **Fotos**: para anexar imagens e para salvá-las.
- **Rede local**: para chegar ao seu computador diretamente.
- **Notificações**: para avisar que um agente terminou ou espera por você.
<!--android- **Instalar apps** (Android): para colocar uma versão nova no lugar desta, já que ela não vem de uma loja.android-->

Você pode recusar qualquer uma delas, e o resto continua funcionando.

## O exemplo

“Ver um exemplo”, na primeira tela, mostra projetos inventados. Ele funciona dentro do app: o que você digita ali não é enviado a ninguém e desaparece quando você o fecha.

## Seus direitos

Você pode perguntar o que temos sobre você, pedir a correção ou a exclusão desses dados ou se opor ao uso deles; a lei do seu país pode lhe dar outros direitos, inclusive o de apresentar uma reclamação à autoridade de proteção de dados do seu país. Sem um e-mail, não temos como saber qual computador é o seu, então informe o ID dele. Guardamos dados só para o que está descrito aqui: prestar o serviço que você pediu e protegê-lo de abusos.

Lunokod não se destina a crianças menores de 13 anos, e não guardamos os dados delas conscientemente.

Se esta política mudar, o novo texto aparece aqui com a data, e as mudanças importantes são comunicadas no app.
