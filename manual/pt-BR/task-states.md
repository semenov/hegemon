# O que significa cada estado

A cor de um cartão diz se você precisa fazer alguma coisa. Só o rosa pede algo de você.

![Os estados de uma tarefa e como ela passa de um para outro](img/states.svg)

| Estado | O que significa | O que você faz |
| --- | --- | --- |
| {pink|Precisa de você} | O agente fez uma pergunta, ou o trabalho falhou | Responda ou toque em **Continuar** |
| {mint|Em andamento} | Um agente está trabalhando nela agora | Nada |
| {violet|Em espera} | Ela já começou e está esperando algo | Nada, ela continua sozinha |
| {blue|Não iniciada} | Está na fila | Nada, ou inicie você mesmo |
| {mint|Concluído} | Terminou, com um relatório | Leia quando quiser |

## {pink|Precisa de você}

Em geral é uma pergunta ou um pedido de permissão. A página diz o que aconteceu, o que é preciso e o que o agente escolheria. Muitas vezes basta um toque: veja [Caixa de entrada](inbox.md).

Às vezes o trabalho não deu certo. Nesse caso, a página traz **O que deu errado** e o botão **Continuar**, que retoma do mesmo ponto. Problemas passageiros, como uma queda de conexão, são contornados com novas tentativas antes de chegarem até você.

## {mint|Em andamento}

Ao lado do estado, pode aparecer:

- **Em pausa até** e um horário: o [limite](limits.md#quando-o-limite-está-quase-no-fim) do agente está quase no fim. A tarefa continua sozinha depois da renovação. Está com pressa? **Continuar agora**.
- **Continua depois**: o limite acabou de vez. A tarefa continua sozinha depois da renovação.
- Uma linha com a etapa atual, para você saber que o trabalho está andando.

## {violet|Em espera}

A tarefa já começou e vai continuar sem você. O cartão diz o que ela espera:

| No cartão | Por quê |
| --- | --- |
| **Processo longo em andamento** | Uma compilação, uma bateria de testes ou uma medição está rodando sozinha |
| **Espera o merge** | O trabalho terminou, e outra tarefa está fazendo o próprio merge neste momento |
| **Espera por outras** | Ela pediu algo a outra tarefa ou a outro projeto |
| **Espera espaço no computador** | Falta memória ou disco, e ela começa quando houver o suficiente |
| **Parada** | Você ou o chat do projeto a interrompeu, e ela pode continuar |

## {blue|Não iniciada}

Está na fila. O texto discreto ao lado do estado diz o que ela espera: a vez dela, uma tarefa que ela continua ou o seu **Iniciar**. Saiba mais em [A fila](queue.md).

## {mint|Concluído} e canceladas

Uma tarefa concluída fica no **Histórico** para sempre. Uma cancelada também, e **Devolver ao trabalho** a põe de novo na fila.
