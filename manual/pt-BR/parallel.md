# Várias tarefas ao mesmo tempo

Por padrão, um projeto faz uma tarefa por vez. Se você permitir mais, cada uma trabalha em uma cópia do projeto, e assim elas não se atrapalham.

## Como ativar

Abra as tarefas do projeto, toque em **Simultâneas** e escolha um número, até 12. Ou diga ao chat: “faça três tarefas ao mesmo tempo”.

Duas ou três é um bom começo. Mais tarefas gastam os seus [limites](limits.md) mais rápido e exigem mais do computador: compilar consome memória.

## Como elas não se atrapalham

![Três tarefas trabalham em cópias, e o merge é feito uma por vez](img/copies.svg)

1. Cada tarefa que altera arquivos recebe a sua própria cópia do projeto e o seu próprio branch no git.
2. É ali que ela trabalha e faz os commits. A sua pasta não é tocada.
3. Ao terminar, ela incorpora o que as outras fizeram nesse meio-tempo e verifica tudo de novo.
4. Então é feito o merge no seu branch principal, uma tarefa por vez. As que aguardam a vez mostram {violet|Espera o merge}.

Se você mesmo alterou algo na pasta do projeto e ainda não fez o commit, isso continua sendo seu. As tarefas não sobrescrevem.

> **É preciso ter git.** A pasta do projeto precisa ser, ela mesma, um repositório git. Os projetos criados no Lunokod já são. Sem git, as tarefas são feitas uma após a outra, direto na pasta.

## Dois tipos especiais

- **Não altera arquivos**: a tarefa só investiga algo. Tarefas assim não esperam pelas outras.
- **Roda sem outras**: nenhuma outra pode rodar junto, porque a tarefa atrapalharia todas, como uma grande troca de nomes no código. Ela começa quando as outras terminam, e as que alteram arquivos esperam por ela.

O próprio agente marca as tarefas. Você pode mudar isso na página da tarefa, em **Como fazer**.

## Regras para todas as tarefas

Há algo que só uma tarefa pode usar por vez, ou uma verificação que precisa ser feita sempre? Diga ao chat do projeto. Ele mantém **As regras do projeto para tarefas**, e todas as tarefas as recebem.
