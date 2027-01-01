# Lunokod en el navegador

Abre tus chats y tareas en cualquier ordenador o teléfono sin instalar nada, en [web.lunokod.app](https://web.lunokod.app).

## Conectar un navegador

1. Abre [web.lunokod.app](https://web.lunokod.app).
2. En el ordenador donde están tus proyectos, ejecuta `~/.local/bin/lunokod pair` en el terminal. ¿Todavía no tiene Lunokod? Ejecuta esto en su lugar: lo [instala](install.md) y también muestra los números.

   ```sh
   curl -fsSL https://lunokod.semenov.ai/install | sh
   ```

3. Escribe los nueve números que aparecen. Sirven una vez, durante diez minutos.

El ordenador tiene que estar encendido, igual que para la app del teléfono.

Safari olvida una página que no se abre en una semana. Añádela primero a la pantalla de inicio (en un Mac, al Dock) y conéctate desde ahí.

## Empezar un proyecto

Escribe qué quieres crear, investigar o probar. Si aún no hay proyectos, el campo para hacerlo ya está a la vista; más adelante, pulsa **Proyecto nuevo**. La carpeta y el nombre del proyecto salen de tu primer mensaje.

Si en el ordenador aún no puede trabajar ningún agente, la página te lleva a **Agentes y uso**, con los comandos para instalar uno e iniciar sesión. Ejecútalos en el ordenador: la página se da cuenta sola cuando está listo.

## Qué puedes hacer ahí

Chats, preguntas, tareas, archivos y lo que una tarea cambió en ellos, adjuntos, uso y los ajustes principales. En el teléfono la página se ve como la app: desliza una fila de la lista, o mantenla pulsada, para fijarla o archivarla. Puedes buscar en la lista y en cualquier chat, seleccionar palabras para responder a ellas, hablar de una respuesta aparte, en su propio tema, y retirar un mensaje que sigue en la cola. Selecciona líneas de un archivo, o de lo que cambió una tarea, para escribir sobre ellas; los cambios de una tarea terminada se pueden deshacer, y recuperar, en su página. `⌘/` (`Ctrl+/` en Windows y Linux) muestra los atajos de teclado. En el teléfono, toca el nombre de un chat para ver cuánto contexto se ha usado y para buscar en la conversación o compactarla. Escribe `/` para elegir un comando.

La lista de todas las tareas tiene una búsqueda, un botón para una tarea nueva y, al final, el historial de lo hecho con estadísticas. Mantén pulsada una tarea, o haz clic derecho en ella, para iniciarla, cancelarla o eliminarla.

Mantén pulsado un proyecto, o haz clic derecho en él, para cambiarle el nombre, empezar de cero su conversación o ver dónde está su carpeta. El panel de un chat, que se abre desde su nombre, ofrece lo mismo. En las tareas de un proyecto, arrastra una que no haya empezado por el tirador de la derecha para cambiar el orden. Las programaciones también se pueden pausar, cambiar, iniciar al momento y eliminar ahí.

## Dictar en el navegador

Pulsa el micrófono junto al campo del mensaje. Tu ordenador convierte la voz en texto: el sonido le llega cifrado y no se guarda. La primera vez, la página pregunta si te parece bien, y el navegador pide permiso para usar el micrófono.

Safari en el iPhone vuelve a preguntar por el micrófono tras diez minutos sin dictar y cada vez que se carga la página. Para que recuerde la respuesta, pulsa el botón a la izquierda de la dirección y luego «Ajustes del sitio web…», «Micrófono», «Permitir». Una página en la pantalla de inicio no tiene ese ajuste: ahí Safari seguirá preguntando.

Si el ordenador aún no tiene un modelo de voz, la página ofrece descargar uno en él. Elige otro en **Ajustes**, **Dictado**. Para quitar un modelo, usa la app.

Si se corta la conexión, sigue hablando: la página guarda el sonido y lo envía cuando el ordenador vuelve. Sin conexión no se puede empezar un dictado.

## Notificaciones en el navegador

En el navegador de un ordenador, activa **Ajustes**, **Notificaciones**, **En este navegador**. El navegador te pregunta entonces si las permites. Te enteras de preguntas, respuestas y tareas terminadas mientras la página está abierta, aunque sea en una pestaña de fondo. Un clic abre el lugar exacto. Si ya estás viendo ese chat, no se muestra nada.

Si no aparece ninguna, permite las notificaciones del navegador en los ajustes del propio ordenador. En los navegadores de los teléfonos no hay: ahí usa la app.

El número en el título de la pestaña es cuántas cosas te esperan.

## Qué queda solo en la app

- eliminar chats y proyectos, y recuperarlos;
- añadir otros dispositivos, cambiarles el nombre y quitarlos;
- quitar modelos de voz del ordenador;
- los secretos y los archivos que pueden contener claves o contraseñas;
- el correo y la instalación de agentes;
- informar de un problema solo a nosotros: en el navegador se abre GitHub, donde lo ve todo el mundo.

## Desvincularlo

En el navegador: **Ajustes** y luego **Desvincular este navegador**. Hazlo cuando el ordenador no sea tuyo. También puedes hacerlo desde la app: **Ajustes**, **Dispositivos**.

Un navegador que no usas durante 90 días se desvincula solo.

## ¿Es tan seguro como la app?

Casi. Los chats van cifrados entre el navegador y tu ordenador, y nuestro relay no puede leerlos. Pero la página en sí viene de nuestro servidor cada vez que la abres. Si alguien entrara en el servidor y sustituyera la página, podría ver los chats de quienes la abrieran en ese momento, y escuchar a esas personas mientras estuviera abierta si le habían permitido usar el micrófono. Las apps no tienen este riesgo, así que para lo más importante usa la app.
