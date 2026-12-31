# El comando hegemon

Todo se puede hacer en la app. Estos comandos son para el terminal del ordenador, para cuando resulta más rápido, y para tus scripts.

Si tu terminal dice «command not found», escribe `~/.local/bin/hegemon` en lugar de `hegemon`.

Para ver qué hace un comando antes de ejecutarlo, añade `--help`: `hegemon backup --help` solo lo explica y no cambia nada.

## Dispositivos

| Comando | Qué hace |
| --- | --- |
| `hegemon pair` | Muestra un código para conectar un dispositivo |
| `hegemon devices` | Lista los conectados |
| `hegemon devices revoke <name>` | Desvincula uno |
| `hegemon login`, `hegemon logout` | Inicia sesión en este ordenador con un correo, o la cierra |

## Proyectos

| Comando | Qué hace |
| --- | --- |
| `hegemon projects` | Los lista |
| `hegemon add` | Convierte la carpeta actual en un proyecto, esté donde esté |

## El programa en sí

| Comando | Qué hace |
| --- | --- |
| `hegemon status` | Dice si está funcionando y qué hace |
| `hegemon restart` | Lo reinicia. El trabajo interrumpido sigue solo |
| `hegemon update` | Instala ahora una versión más reciente |
| `hegemon log` | Dice dónde está el registro |
| `hegemon backup` | Las copias diarias de chats y tareas: hacer una ahora o recuperar algo |
| `hegemon uninstall` | Quita el programa. Tus proyectos se quedan |

## Desde tus scripts

Un script puede avisar al chat de un proyecto de que ha pasado algo, o darle una tarea:

```sh
echo "La copia de seguridad de esta noche ha fallado" | hegemon send shop --from "Copias"
```

`shop` es el proyecto, y `--from` es el nombre que verás en el chat. Con `--task "Arreglar la copia de seguridad"`, el texto se convierte en una tarea. Para lo demás, ejecuta `hegemon send --help`.

> **Verás que los agentes también lo usan.** Llaman a `hegemon` para tareas, secretos y sitios. Es su manera de trabajar con la app; tú no necesitas esos comandos.
