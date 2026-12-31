# O comando hegemon

Tudo pode ser feito no app. Estes comandos são para o terminal do computador, para quando isso for mais rápido, e para os seus scripts.

Se o terminal disser “command not found”, escreva `~/.local/bin/hegemon` em vez de `hegemon`.

Para ver o que um comando faz antes de executá-lo, acrescente `--help`: `hegemon backup --help` só explica o comando e não muda nada.

## Dispositivos

| Comando | O que faz |
| --- | --- |
| `hegemon pair` | Mostra um código para conectar um dispositivo |
| `hegemon devices` | Lista os dispositivos conectados |
| `hegemon devices revoke <name>` | Desconecta um deles |
| `hegemon login`, `hegemon logout` | Entra com um e-mail neste computador, ou sai |

## Projetos

| Comando | O que faz |
| --- | --- |
| `hegemon projects` | Lista os projetos |
| `hegemon add` | Transforma a pasta atual em um projeto, onde quer que ela esteja |

## O próprio programa

| Comando | O que faz |
| --- | --- |
| `hegemon status` | Diz se ele está rodando e o que está fazendo |
| `hegemon restart` | Reinicia o programa. O trabalho interrompido continua sozinho |
| `hegemon update` | Instala uma versão mais nova agora |
| `hegemon log` | Diz onde está o log |
| `hegemon backup` | As cópias diárias de chats e tarefas: faça uma agora ou recupere algo |
| `hegemon uninstall` | Remove o programa. Os seus projetos ficam |

## Nos seus scripts

Um script pode avisar ao chat de um projeto que algo aconteceu ou passar uma tarefa a ele:

```sh
echo "O backup da noite falhou" | hegemon send shop --from "Backup"
```

`shop` é o projeto, e `--from` é o nome que você verá no chat. Com `--task "Corrigir o backup"`, o texto vira uma tarefa. Para ver o resto, execute `hegemon send --help`.

> **Você verá os agentes usando também.** Eles chamam o `hegemon` para tarefas, segredos e sites. É assim que eles trabalham com o app, e você mesmo não precisa desses comandos.
