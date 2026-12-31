# Privacidad y seguridad

Tus chats, tareas y archivos se quedan en tu ordenador y tus dispositivos. Lo que pasa por nuestro servidor va cifrado, con [una excepción](#qué-nos-llega) en la versión 0.1.1.

## Quién ve qué

| | Chats, tareas, archivos | Qué es lo que ve |
| --- | --- | --- |
| Tu ordenador y tus dispositivos | Sí | Todo, son tuyos |
| Nuestro relay | No, va cifrado | Direcciones de red, el identificador del ordenador, cuándo y cuánto se envió, y lo que se [detalla más abajo](#qué-nos-llega) |
| La empresa del agente | Lo que escribes a ese agente y los archivos que lee | Lo mismo que cuando usas el agente en un terminal |
| Apple | No, va cifrado | Que ha llegado una notificación |

En casa, en la misma red, la app puede hablar con el ordenador directamente. Entonces los chats no pasan en absoluto por nuestro relay.

[En el navegador](browser.md#es-tan-seguro-como-la-app) hay un riesgo más: la página en sí viene de nuestro servidor.

## Qué nos llega

- Solo en la versión 0.1.1: el principio del primer mensaje de un proyecto nuevo, hasta 600 caracteres. Un modelo de lenguaje saca de ahí el nombre del proyecto, y no lo guardamos. La próxima versión no lo enviará.
- Tu correo, si lo indicas. Con él guardamos los nombres y tipos de tus ordenadores y dispositivos, y cuándo se añadió y se vio por última vez cada uno. Puedes eliminarlo todo en los ajustes.
- Los problemas de los que nos informas. Antes de enviar el mensaje lo ves entero, palabra por palabra. Ese sí podemos leerlo.

## Cómo se conectan los dispositivos

- Un código sirve una vez, durante diez minutos. Tras unos pocos intentos fallidos deja de valer.
- Las claves se crean en el dispositivo y en el ordenador. Nunca nos llegan.
- ¿Has perdido un teléfono? En otro dispositivo abre **Ajustes**, **Dispositivos** y quítalo. Pierde el acceso al instante.

No hay que crear ninguna cuenta. El correo es opcional.

## Las empresas de los agentes

Un agente envía tus mensajes y los archivos que lee a su empresa, con la cuenta que tienes allí. Antes del primer mensaje a cada agente, la app te pide tu consentimiento. **Datos para los agentes**, en los ajustes, muestra lo que has aceptado.

## Qué pueden hacer los agentes en tu ordenador

Trabajan en tu nombre: pueden leer y cambiar lo mismo que tú. Por eso:

- Los pasos arriesgados se [revisan](agents.md#quién-vigila-a-los-agentes) antes de ejecutarse, y algunos te llegan a ti.
- Las tareas trabajan [en copias](parallel.md#cómo-evitan-chocar) cuando el proyecto permite varias a la vez, y lo que hizo una tarea se puede deshacer.
- Los secretos se [dan por su nombre](attachments-and-secrets.md#dar-un-secreto-a-un-agente), no se pegan en los chats.

Ninguna comprobación es perfecta. Guarda copias de seguridad de lo importante, como harías en cualquier caso.

El texto completo está en la [política de privacidad](https://lunokod.semenov.ai/privacy).
