# Instale e conecte

Um comando no computador, um código no celular. Leva uns dois minutos.

## Primeiros passos

1. No computador, abra um terminal e execute o comando. Ele não exige permissões de administrador.

   ```sh
   curl -fsSL https://lunokod.semenov.ai/install | sh
   ```

   No fim aparecem um código QR e nove dígitos.

   O macOS pode avisar que um programa agora pode rodar em segundo plano. É o Lunokod: ele precisa estar rodando para o celular chegar até ele.

2. No celular, abra o Lunokod e toque em **Escanear o código**. Aponte a câmera para o código. Não dá para usar a câmera? Toque em **Digitar os números**. Não tem o app? [Use um navegador](browser.md): os mesmos dígitos funcionam lá.

3. Confira se há um agente. Se nenhum estiver pronto, o app pergunta **Qual assinatura você tem?** e ajuda a instalar um.

![A primeira tela: escaneie o código ou digite os números](img/first.webp)

O código serve uma única vez e vale por dez minutos. Para gerar outro, execute no computador:

```sh
~/.local/bin/lunokod pair
```

> **Instalou antes de janeiro de 2027?** Então o comando se chama `hegemon` até o Lunokod se atualizar sozinho. Depois disso, os dois nomes funcionam.

## Se o Mac não tiver o git

A instalação avisa, e o macOS mostra uma janela própria que oferece as ferramentas de desenvolvedor: o git faz parte delas. Clique ali em **Instalar** e espere alguns minutos antes do primeiro projeto. A janela não apareceu? Execute `xcode-select --install`. É o git que permite que várias tarefas [trabalhem lado a lado](parallel.md) e que você desfaça uma tarefa.

## No Mac, pelo app

Se você tem o app para Mac, nem precisa do terminal: clique em **Instalar neste Mac**. O app instala o programa e se conecta a ele sozinho.

Se o Mac não tiver o git, o app se oferece para instalá-lo. Aceite.

## Entre na conta do agente

Os agentes trabalham com a sua própria conta, então é preciso entrar uma vez em cada um.

| Agente | Onde entrar |
| --- | --- |
| Codex, OpenCode | Pelo celular ou no computador |
| Claude Code, Antigravity | No próprio computador: pelo terminal ou no app para Mac |

Para o Claude Code, o comando é `~/.local/bin/claude auth login`. O app no celular também o mostra e percebe sozinho quando você já entrou.

Se você já usa um agente no terminal, a conta já está conectada e não há nada a fazer.

## Conecte outro dispositivo

Abra **Ajustes**, depois **Dispositivos** e **Adicionar um dispositivo**. Aparece um novo código para escanear. Cada dispositivo conectado vê todos os chats.

Também é nos ajustes que se inclui um segundo computador, em **Adicionar um computador**. Para passar de um para outro, toque no nome do computador na tela principal.

## Mantenha o computador ativo

Os agentes só trabalham com o computador ligado. Enquanto houver tarefas em andamento, o Lunokod não deixa que ele adormeça. Para ter acesso a qualquer hora, ative **Não dormir quando na tomada** nos ajustes. Um notebook com a tampa fechada dorme mesmo assim.

## Atualização e remoção

O programa no computador se atualiza sozinho. Se houver agentes trabalhando nessa hora, eles continuam de onde pararam.

Para removê-lo, execute `~/.local/bin/lunokod uninstall`. Ele pergunta se você quer excluir os chats. Os seus projetos ficam onde estão.
