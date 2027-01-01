# Lunokod no navegador

Abra os seus chats e tarefas em qualquer computador ou celular, sem instalar nada, em [web.lunokod.app](https://web.lunokod.app).

## Conecte um navegador

1. Abra [web.lunokod.app](https://web.lunokod.app).
2. No computador onde estão os seus projetos, execute `~/.local/bin/hegemon pair` no terminal. Ainda não há Lunokod nele? Então execute este comando, que [instala o Lunokod](install.md) e também mostra os dígitos:

   ```sh
   curl -fsSL https://lunokod.semenov.ai/install | sh
   ```

3. Digite os nove dígitos que aparecerem. Eles servem uma única vez, por dez minutos.

O computador precisa estar ligado, assim como para usar o app no celular.

O Safari esquece uma página que fica uma semana sem ser aberta. Adicione-a antes à Tela de Início (no Mac, ao Dock) e faça a conexão por ali.

## Comece um projeto

Escreva o que você quer criar, pesquisar ou experimentar. Se ainda não houver projetos, o campo para isso já está à vista; depois, clique em **Novo projeto**. A pasta e o nome do projeto saem da sua primeira mensagem.

Se nenhum agente puder trabalhar no computador ainda, a página leva a **Agentes e uso**, com os comandos para instalar um e entrar na conta. Execute-os no computador: a página percebe sozinha quando estiver tudo pronto.

## O que dá para fazer ali

Chats, perguntas, tarefas, arquivos e o que uma tarefa alterou neles, anexos, uso e os principais ajustes. No celular, a página é como o app: deslize uma linha da lista, ou segure-a, para fixá-la ou arquivá-la. Você pode buscar na lista e em qualquer chat, selecionar palavras para responder a elas, discutir uma resposta à parte, em um tópico próprio, e retirar uma mensagem que ainda está na fila. Selecione linhas de um arquivo, ou do que uma tarefa alterou, para escrever sobre elas; na página de uma tarefa concluída, dá para desfazer as alterações e trazê-las de volta. `⌘/` (`Ctrl+/` no Windows e no Linux) mostra os atalhos de teclado. No celular, toque no nome de um chat para ver quanto do contexto está em uso e para buscar na conversa ou compactá-la. Digite `/` para escolher um comando.

A lista de todas as tarefas tem uma busca, um botão para uma nova tarefa e, no fim, o histórico do que foi feito, com estatísticas. Toque e segure uma tarefa, ou clique nela com o botão direito, para iniciar, cancelar ou excluir.

Toque e segure um projeto, ou clique nele com o botão direito, para renomeá-lo, começar a conversa do zero ou ver onde fica a pasta. O painel de um chat, que abre pelo nome dele, tem as mesmas opções. Nas tarefas de um projeto, arraste uma que ainda não começou pela alça à direita para mudar a ordem. Os agendamentos também podem ser pausados, alterados, iniciados na hora e excluídos ali.

## Dite no navegador

Clique no microfone ao lado do campo de mensagem. O seu computador transforma a fala em texto: o som chega lá criptografado e não fica guardado. Na primeira vez, a página pergunta se está tudo bem, e o navegador pede acesso ao microfone.

No iPhone, o Safari volta a pedir o microfone depois de dez minutos sem ditado e a cada carregamento da página. Para ele lembrar a resposta, toque no botão à esquerda do endereço e depois em “Ajustes do Site…”, “Microfone”, “Permitir”. Uma página na Tela de Início não tem esse ajuste: ali o Safari continua perguntando.

Se o computador ainda não tiver um modelo de fala, a página se oferece para baixar um nele. Escolha outro em **Ajustes**, **Ditado**. Para remover um modelo, use o app.

Se a conexão cair, continue falando: a página guarda o som e o envia assim que o computador voltar. Sem conexão, não dá para começar um ditado.

## Notificações no navegador

Em um navegador no computador, ative **Ajustes**, **Notificações**, **Neste navegador**. O navegador então pergunta se você as permite. Você fica sabendo de perguntas, respostas e tarefas concluídas enquanto a página está aberta, mesmo em uma aba em segundo plano. Um clique abre o lugar certo. Se você já estiver olhando para aquele chat, nada aparece.

Se nenhuma aparecer, permita as notificações do navegador nos ajustes do próprio computador. Nos navegadores de celular elas não existem: ali, use o app.

O número no título da aba é a quantidade de coisas que esperam por você.

## O que fica só no app

- excluir chats e projetos, e trazê-los de volta;
- adicionar, renomear e remover outros dispositivos;
- remover modelos de fala do computador;
- os segredos e os arquivos que podem conter chaves ou senhas;
- o e-mail e a instalação de agentes;
- relatar um problema só para nós: no navegador, isso abre o GitHub, onde todos veem.

## Desconecte

No navegador: **Ajustes**, depois **Desconectar este navegador**. Faça isso quando o computador não for seu. Também dá para fazer pelo app: **Ajustes**, **Dispositivos**.

Um navegador que passa 90 dias sem uso é desconectado sozinho.

## É tão seguro quanto o app?

Quase. Os chats são criptografados entre o navegador e o seu computador, e o nosso relay não consegue lê-los. Mas a própria página vem do nosso servidor toda vez que você a abre. Quem invadisse o servidor e trocasse a página poderia ver os chats de quem a abrisse naquele momento e escutar enquanto ela estivesse aberta, se a pessoa tivesse liberado o microfone. Os apps não têm esse risco, então, para o que mais importa, use o app.
