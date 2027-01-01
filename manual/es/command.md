# El comando lunokod

Todo se puede hacer en la app. Estos comandos son para el terminal del ordenador, para cuando resulta más rápido, y para tus scripts.

Si tu terminal dice «command not found», escribe `~/.local/bin/lunokod` en lugar de `lunokod`.

Para ver qué hace un comando antes de ejecutarlo, añade `--help`: `lunokod backup --help` solo lo explica y no cambia nada.

## Dispositivos

| Comando | Qué hace |
| --- | --- |
| `lunokod pair` | Muestra un código para conectar un dispositivo |
| `lunokod devices` | Lista los conectados |
| `lunokod devices revoke <name>` | Desvincula uno |
| `lunokod login`, `lunokod logout` | Inicia sesión en este ordenador con un correo, o la cierra |

## Proyectos

| Comando | Qué hace |
| --- | --- |
| `lunokod projects` | Los lista |
| `lunokod add` | Convierte la carpeta actual en un proyecto, esté donde esté |

## El programa en sí

| Comando | Qué hace |
| --- | --- |
| `lunokod status` | Dice si está funcionando y qué hace |
| `lunokod restart` | Lo reinicia. El trabajo interrumpido sigue solo |
| `lunokod update` | Instala ahora una versión más reciente |
| `lunokod log` | Dice dónde está el registro |
| `lunokod backup` | Las copias diarias de chats y tareas: hacer una ahora o recuperar algo |
| `lunokod uninstall` | Quita el programa. Tus proyectos se quedan |

## Desde tus scripts

Un script puede avisar al chat de un proyecto de que ha pasado algo, o darle una tarea:

```sh
echo "La copia de seguridad de esta noche ha fallado" | lunokod send shop --from "Copias"
```

`shop` es el proyecto, y `--from` es el nombre que verás en el chat. Con `--task "Arreglar la copia de seguridad"`, el texto se convierte en una tarea. Para lo demás, ejecuta `lunokod send --help`.

> **Verás que los agentes también lo usan.** Llaman a `lunokod` para tareas, secretos y sitios. Es su manera de trabajar con la app; tú no necesitas esos comandos.
