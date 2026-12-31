# Quando algo não funciona

A maioria dos problemas se resume a um destes. Olhe aqui primeiro.

## Sem conexão com o computador

O app avisa acima da lista de projetos e abaixo do nome do chat. Se as tarefas ainda não carregaram, ele avisa ali também. Ele continua tentando sozinho. Se isso persistir:

1. Ele está ligado e ativo? Um notebook com a tampa fechada dorme.
2. Ele tem internet? Abra um site qualquer nele.
3. O programa está rodando? No computador:

   ```sh
   ~/.local/bin/hegemon status
   ```

   Se não estiver, `~/.local/bin/hegemon restart` o inicia.

As mensagens que você escreve nesse meio-tempo não se perdem: elas são enviadas assim que a conexão volta.

## O código não funciona

Ele vale por dez minutos e para um só dispositivo. Gere outro com `~/.local/bin/hegemon pair`.

## “command not found”

O seu terminal não procura em `~/.local/bin`. Escreva o caminho completo, `~/.local/bin/hegemon`, como nestas páginas.

## O agente não está pronto

Abra **Agentes e uso**. Essa tela diz o que falta: o agente não está instalado, a conta não está conectada ou a assinatura acabou. Depois de entrar na conta, toque em **Verificar de novo**.

## As tarefas não começam

Abra as tarefas do projeto e leia a linha embaixo de **Início automático**. Ela diz por quê:

- Está desativado: ative.
- [Um limite](limits.md#quando-o-limite-está-quase-no-fim) acabou: elas continuam depois da renovação.
- Duas tarefas falharam seguidas: dê uma olhada nelas e ative de novo.
- Há uma tarefa em andamento que [não pode ter outras ao lado](parallel.md#dois-tipos-especiais).

## Não aparece a opção de várias tarefas ao mesmo tempo

A pasta do projeto precisa ser, ela mesma, um repositório git. Peça ao chat do projeto que configure o git.

## O Mac pergunta sobre o acesso a uma pasta

O macOS protege as pastas Mesa, Documentos, Transferências e algumas outras. Se um agente precisa de algo ali, a pergunta aparece na tela do próprio computador, e o trabalho espera até que alguém responda. Os projetos em `~/Dev` não têm esse problema.

## Falta algo que está nestas páginas

O app ou o programa no computador pode ser mais antigo que a documentação. Atualize o app e execute `~/.local/bin/hegemon update` no computador.

## Conte para nós

**Relatar um problema**, nos ajustes, nos envia o que você escreveu junto com um log técnico. O log não contém nomes, caminhos nem palavras suas, e você vê tudo antes do envio.
