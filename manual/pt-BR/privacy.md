# Privacidade e segurança

Os seus chats, tarefas e arquivos ficam no seu computador e nos seus dispositivos. O que passa pelo nosso servidor é criptografado, com [uma exceção](#o-que-chega-até-nós) na versão 0.1.1.

## Quem vê o quê

| | Chats, tarefas, arquivos | O que é visível |
| --- | --- | --- |
| O seu computador e os seus dispositivos | Sim | Tudo, eles são seus |
| O nosso relay | Não, está criptografado | Endereços de rede, o ID do computador, quando e quanto foi enviado, e o que está [listado abaixo](#o-que-chega-até-nós) |
| A empresa do agente | O que você escreve a esse agente e os arquivos que ele lê | O mesmo que ao usar o agente em um terminal |
| A Apple | Não, está criptografado | Que uma notificação chegou |

Em casa, na mesma rede, o app pode falar direto com o computador. Nesse caso, os chats nem passam pelo nosso relay.

[No navegador](browser.md#é-tão-seguro-quanto-o-app) há um risco a mais: a própria página vem do nosso servidor.

## O que chega até nós

- Só na versão 0.1.1: o começo da primeira mensagem de um novo projeto, até 600 caracteres. Um modelo de linguagem tira dali o nome do projeto, e nós não guardamos o texto. A próxima versão não vai enviá-lo.
- O seu e-mail, se você o informar. Com ele guardamos os nomes e tipos dos seus computadores e dispositivos, e quando cada um foi adicionado e visto pela última vez. Você pode excluir tudo nos ajustes.
- Um problema que você relata. Antes de enviar, você vê a mensagem inteira, palavra por palavra. Essa nós podemos ler.

## Como os dispositivos se conectam

- Um código serve uma única vez, por dez minutos. Depois de algumas tentativas erradas, ele perde a validade.
- As chaves são criadas no dispositivo e no computador. Elas nunca chegam até nós.
- Perdeu o celular? Em outro dispositivo, abra **Ajustes**, **Dispositivos** e remova-o. Ele perde o acesso na hora.

Não é preciso criar conta. O e-mail é opcional.

## As empresas dos agentes

Um agente envia as suas mensagens e os arquivos que lê à empresa dele, na sua própria conta lá. Antes da primeira mensagem a cada agente, o app pede o seu consentimento. **Dados para agentes**, nos ajustes, mostra o que você autorizou.

## O que os agentes podem fazer no seu computador

Eles trabalham em seu nome: podem ler e alterar o que você pode. Por isso:

- As etapas arriscadas são [verificadas](agents.md#quem-verifica-os-agentes) antes da execução, e algumas chegam até você.
- As tarefas trabalham [em cópias](parallel.md#como-elas-não-se-atrapalham) quando o projeto permite várias ao mesmo tempo, e o que uma tarefa fez pode ser desfeito.
- Os segredos são [passados pelo nome](attachments-and-secrets.md#passe-um-segredo-a-um-agente), não colados nos chats.

Nenhuma verificação é perfeita. Tenha backup do que importa, como você faria de qualquer forma.

O texto completo está na [política de privacidade](https://lunokod.semenov.ai/privacy).
