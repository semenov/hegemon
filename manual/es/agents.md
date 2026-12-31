# Agentes y modelos

Lunokod funciona con cuatro agentes de programación. Usa el de tu suscripción, o varios, cada uno para lo que mejor hace.

## Los cuatro

| Agente | De quién es | Qué necesitas |
| --- | --- | --- |
| Claude Code | Anthropic | Una suscripción a Claude |
| Codex | OpenAI | Un plan de ChatGPT que incluya Codex |
| OpenCode | OpenCode, con modelos de muchas empresas | Una suscripción a OpenCode Go |
| Antigravity | Google | Una cuenta de Google |

También funciona un agente con la sesión iniciada mediante una clave de API. En ese caso pagas a esa empresa por lo que usas, y no hay límites que mostrar.

Chats, tareas, preguntas, archivos, dictado: todo funciona igual con cualquiera. Las diferencias son pequeñas:

- Las skills, los hooks y los servidores MCP propios de Claude Code solo funcionan con Claude Code.
- Un mensaje que aún no se ha leído se puede recuperar con Claude Code y OpenCode.
- Con Antigravity, Google guarda las conversaciones y puede usarlas para mejorar sus productos. Puedes desactivarlo en los ajustes del propio Antigravity. La app te lo recuerda cuando lo eliges.

## Elegir un modelo

El nombre del modelo está junto al campo del mensaje. Tócalo para ver los modelos de todos tus agentes.

![El panel con los modelos y el esfuerzo](img/models.webp)

**Esfuerzo** es cuánto piensa el modelo antes de actuar. Un nivel más alto va mejor para problemas difíciles y gasta más de tu límite. Para el trabajo de cada día basta el nivel habitual.

Con qué empiezan los proyectos nuevos se elige en **Ajustes**, en **Chats nuevos**.

## Cambiar a mitad de camino

Puedes pasar a otro agente en cualquier momento, incluso mientras uno está respondiendo. El nuevo recibe un resumen de la conversación, los últimos mensajes y todos los archivos. Si vuelves, el primero recuerda lo que sabía y se entera de lo que se ha perdido.

Es especialmente útil cuando se agota un límite: la app te ofrece **Seguir desde aquí con** otro agente, y basta un toque. Lunokod nunca cambia por su cuenta.

## Un agente para una tarea

Una tarea va al agente de su chat. Para dársela a otro, abre su página: **Quién la hace**. O dilo: «que esta la haga Codex».

## Quién vigila a los agentes

Los agentes trabajan sin preguntarte por cada paso. Los arriesgados se revisan antes de ejecutarse: Claude Code, Codex y Antigravity lo hacen con sus propias comprobaciones, y para OpenCode lo hace Lunokod. Cuando la comprobación no lo tiene claro, el paso llega a tu [bandeja de entrada](inbox.md#permitir-un-paso).
