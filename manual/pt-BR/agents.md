# Agentes e modelos

O Lunokod funciona com quatro agentes de programação. Use aquele de que você já tem assinatura, ou vários, cada um no que faz melhor.

## Os quatro

| Agente | Quem faz | Do que você precisa |
| --- | --- | --- |
| Claude Code | Anthropic | Uma assinatura do Claude |
| Codex | OpenAI | Um plano do ChatGPT que inclua o Codex |
| OpenCode | OpenCode, com modelos de muitas empresas | Uma assinatura do OpenCode Go |
| Antigravity | Google | Uma conta do Google |

Um agente conectado com uma chave de API também funciona. Nesse caso, você paga à empresa pelo que usar, e não há limites para mostrar.

Chats, tarefas, perguntas, arquivos, ditado: tudo funciona igual com qualquer um deles. As diferenças são pequenas:

- As skills, os hooks e os servidores MCP do Claude Code só funcionam no Claude Code.
- Com o Claude Code e o OpenCode, dá para retirar uma mensagem que ainda não foi lida.
- Com o Antigravity, o Google guarda as conversas e pode usá-las para melhorar os produtos dele. Você pode desativar isso nos ajustes do próprio Antigravity. O app avisa quando você o escolhe.

## Escolha um modelo

O nome do modelo fica ao lado do campo de mensagem. Toque nele para ver os modelos de todos os seus agentes.

![O painel com modelos e esforço](img/models.webp)

**Esforço** é o quanto o modelo pensa antes de agir. Um nível mais alto é melhor para problemas difíceis e gasta mais do seu limite. Para o trabalho do dia a dia, o nível normal basta.

Defina com o que os novos projetos começam em **Ajustes**, na seção **Novos chats**.

## Troque no meio do caminho

Você pode passar para outro agente a qualquer momento, até enquanto um deles responde. O novo recebe um resumo da conversa, as últimas mensagens e todos os arquivos. Se você voltar, o primeiro se lembra do que sabia e fica sabendo do que perdeu.

Isso ajuda principalmente quando um limite acaba: o app oferece **Continuar daqui com** outro agente, e basta um toque. O Lunokod nunca troca por conta própria.

## Um agente para uma só tarefa

Uma tarefa vai para o agente do chat dela. Para passá-la a outro, abra a página da tarefa: **Quem faz**. Ou diga: “deixe esta com o Codex”.

## Quem verifica os agentes

Os agentes trabalham sem consultar você a cada etapa. As etapas arriscadas são verificadas antes da execução: o Claude Code, o Codex e o Antigravity têm verificações próprias, e no OpenCode quem verifica é o Lunokod. Quando a verificação fica em dúvida, a etapa chega à sua [caixa de entrada](inbox.md#permita-uma-etapa).
