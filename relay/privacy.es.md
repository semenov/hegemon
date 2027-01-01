# Lunokod: Política de privacidad

*Actualizada el 1 de enero de 2027. Para escribirnos: «Informar de un problema» en la app o, a la vista de todos, [en GitHub](https://github.com/semenov/lunokod/issues).*

Lunokod es una app para iPhone, iPad,<!--android Android,android--> Mac y Linux que habla con agentes de programación, como Claude Code o Codex, que funcionan **en tu propio ordenador**. En resumen:

- Tus chats, tareas y archivos se quedan en tu ordenador y en tus dispositivos. Nosotros no podemos leerlos.
- Entre tus dispositivos y tu ordenador viajan cifrados de extremo a extremo, directamente o a través de nuestro servidor.
- Lo que escribes a un agente va de tu ordenador a la empresa que hace ese agente, con la cuenta que tienes allí.
- No hay anuncios, ni análisis de uso, ni rastreo, y no vendemos nada sobre ti.

## Qué hay en tus dispositivos

- Las claves que conectan este dispositivo con tu ordenador, en el llavero del sistema; en el Mac y en Linux, en archivos que solo puede leer tu usuario.<!--android En Android están cifradas con una clave que guarda el sistema.android-->
- Los mensajes y las respuestas desde notificaciones que aún no se han enviado, incluido lo que has compartido con Lunokod desde otras apps, lo que has escrito y no has enviado, y pequeñas marcas, como qué carpetas están abiertas. Para que funcione compartir, también los nombres de tus ordenadores, proyectos y temas. Los chats en sí se cargan desde tu ordenador.
- Si usas el dictado, el modelo de voz (unos 480 MB o menos, se descarga una sola vez de nuestro servidor).

Al eliminar la app se elimina todo esto excepto las claves, que iOS puede conservar en el llavero. Para que dejen de servir, quita antes el dispositivo: Ajustes, Olvidar este Mac, o bien Ajustes, Dispositivos en otro dispositivo.

## Qué hay en tu ordenador

El programa Lunokod guarda allí los chats, las tareas, los archivos que has adjuntado, los secretos que le has dado y la lista de dispositivos conectados. Todo está en las carpetas de tu propio usuario. Se quita con `~/.local/bin/lunokod uninstall`, que pregunta qué hacer con los chats.

## Qué ve nuestro servidor

Nuestro servidor (el relay, lunokod.semenov.ai) conecta tus dispositivos con tu ordenador cuando no están en la misma red y transmite las notificaciones. No tiene las claves de lo que pasa por él. Sí ve, porque no puede ser de otro modo:

- las **direcciones de red (IP)** de tu ordenador y de tus dispositivos;
- el **identificador** del ordenador, un número de aspecto aleatorio creado a partir de su clave, y las claves públicas de los dispositivos que se conectan a él;
- **cuándo** se conectan y **cuántos** datos pasan.

De todo esto:

- **Solo en la memoria**: las direcciones de red y las marcas de las claves de los dispositivos, para frenar los abusos. Se olvidan unos dos días después de la última conexión del ordenador, como mucho, y cada vez que se reinicia el servidor. Las direcciones no se escriben en el registro ni en el disco.
- **En el registro del servidor**: los ocho primeros caracteres del identificador del ordenador, cuándo se conectó y se desconectó, la hora y el tamaño de los archivos, las notificaciones y los avisos de problemas que transmitió, y que se pidió iniciar sesión. Ni direcciones, ni correos, ni nombres, ni contenidos. El registro tiene un tamaño fijo (30 MB) y las líneas más antiguas se sobrescriben.
- **Los archivos** que adjuntas o abres están en el servidor cifrados, con una clave que el servidor no tiene, hasta que se recogen, una hora como máximo.

En la misma red, tus dispositivos pueden hablar directamente con el ordenador, y entonces los chats no pasan en absoluto por nuestro servidor.

## En un navegador

Lunokod también se abre en un navegador, en cualquier dispositivo, en [web.lunokod.app](https://web.lunokod.app). El navegador se vincula a tu ordenador como cualquier otro dispositivo: los chats pasan cifrados por nuestro servidor y no podemos leerlos. El navegador guarda su clave de forma que la página no puede entregarla, lo que has escrito y no has enviado, y pequeñas marcas como el idioma. Safari no puede guardar una clave de esa forma, así que allí se guarda cifrada, y quien sustituyera la página podría llevarse la propia clave. «Desvincular este navegador» borra la clave.

**La propia página viene de nuestro servidor** cada vez que la abres. Quien lograra entrar en el servidor y cambiarla vería los chats de quienes la abran entonces y podría escribir a los agentes en su nombre. Si le hubieran permitido el micrófono, también podría escuchar mientras estuviera abierta. Las apps no tienen este riesgo.

## Tu correo, si lo das

El correo es opcional, todo funciona sin él. Si lo escribes (Ajustes, Correo, o `~/.local/bin/lunokod login`), nuestro servidor guarda: el correo, los nombres y los tipos de tus ordenadores y de sus dispositivos («iPhone de Ana», iPhone), y cuándo se añadió y se vio por última vez cada uno. Sirve para iniciar sesión en tus ordenadores y para nada más: no enviamos boletines.

«Cerrar sesión» quita de estos datos ese ordenador y sus dispositivos; el correo se elimina junto con su último ordenador. «Eliminar el correo del servidor», en el mismo lugar, elimina de una vez todos los datos: el correo, todos sus ordenadores y sus dispositivos. También puedes escribirnos y lo eliminaremos.

## Cuando informas de un problema

«Informar de un problema» nos envía lo que escribiste, tu correo si lo diste para recibir respuesta, las versiones, el tipo de dispositivo y los registros técnicos de la app y del programa de tu ordenador, sin nombres ni contenidos. Todo se te muestra palabra por palabra antes de enviarlo. No se envía nada sin que tú lo toques. A diferencia de tus chats, esto sí puede leerlo nuestro servidor: lo guarda hasta que nos llega el correo con ello, un mes como máximo. Conservamos ese correo el tiempo que lo necesitemos para encontrar y corregir el problema.

## Copias de seguridad

Las **copias de seguridad** del servidor se hacen cada noche, cifradas, y se conservan hasta seis meses. Lo que has eliminado, y los archivos que estuvieran de camino en ese momento (siempre cifrados con tu clave), desaparecen de ellas a medida que caducan.

## Quién más recibe algo

- **Las empresas de los agentes.** El agente de tu ordenador envía tus mensajes, los adjuntos y los archivos del proyecto que lee a su fabricante o al servicio cuyo modelo elegiste: Anthropic (Claude), OpenAI (Codex), Google (Antigravity), OpenCode y el proveedor del modelo. Si está Claude, también recibe el readme y la lista de archivos de tus proyectos, para escribir sus descripciones breves. Esto ocurre con tu propia cuenta y según las condiciones y las políticas de privacidad de esas empresas. Nosotros no estamos entre tú y ellas. Antes del primer mensaje a cada agente, la app dice quién recibe los datos y te pide tu consentimiento. Puedes retirarlo en Ajustes, «Datos para los agentes». Para cosas pequeñas (comprobar un paso arriesgado, poner título a un chat), Lunokod también puede preguntar a otro agente en el que hayas iniciado sesión en el ordenador: recibe solo lo necesario para eso.
- **Apple**, para entregar las notificaciones: la dirección del dispositivo para notificaciones y un texto cifrado con una clave que solo tienen tu dispositivo y tu ordenador. Apple ve que hay un mensaje nuevo, no lo que dice. El trabajo en la pantalla de bloqueo y en el widget va por el mismo camino: Apple y nuestro servidor ven que se está trabajando en algo, y cuándo, pero no en qué.
- **Google**, para entregar las notificaciones a un teléfono con Android, una vez que las hayas permitido allí: lo mismo, la dirección de la app para notificaciones y el texto cifrado. Google ve que hay un mensaje nuevo y cuándo, no lo que dice. No hemos incluido Google Analytics.
- **Resend** (resend.com), que envía nuestros correos: tu dirección de correo y el mensaje para iniciar sesión, con el nombre de tu ordenador y un enlace que vale 15 minutos; y los problemas de los que informas, de camino a nosotros.
- **GitHub**, donde están nuestros programas: el programa de tu ordenador busca allí una versión nueva cada pocas horas, y las apps para<!--android Android,android--> Mac y Linux se descargan de allí. GitHub ve la dirección de red, como en cualquier descarga.
- **GitHub u otros sitios**, por lo demás solo si abres un enlace o tocas para mostrar una imagen que está allí: ese sitio ve tu dirección, como en un navegador.

## Para qué pide permiso la app

- **Micrófono**: para dictar. La voz se convierte en texto en el propio dispositivo, o en tu ordenador si lo eliges en los ajustes, y siempre que dictas en un navegador; en ese caso va hasta allí cifrada. Las grabaciones no se guardan en ningún sitio y nunca nos llegan. Las respuestas las leen en voz alta las voces del propio sistema, en el dispositivo.
- **Cámara**: para escanear el código de conexión y hacer las fotos que adjuntas. **Fotos**: para adjuntar imágenes y para guardarlas.
- **Red local**: para acceder directamente a tu ordenador.
- **Notificaciones**: para avisarte de que un agente ha terminado o te espera.
<!--android- **Instalar apps** (Android): para poner una versión nueva en lugar de esta, ya que no viene de una tienda.android-->

Puedes denegar cada uno de ellos, lo demás sigue funcionando.

## El ejemplo

«Ver un ejemplo», en la primera pantalla, muestra proyectos inventados. Funciona dentro de la app: lo que escribes allí no se envía a nadie y desaparece cuando lo cierras.

## Tus derechos

Puedes preguntar qué datos tenemos sobre ti, pedir que se rectifiquen o se supriman, u oponerte a su uso; la ley de tu país puede darte más derechos, entre ellos el de reclamar ante tu autoridad de protección de datos. Sin un correo no tenemos forma de saber qué ordenador es el tuyo, así que indícanos su identificador. Conservamos datos solo para lo que se describe aquí: para prestar el servicio que has pedido y para protegerlo de abusos.

Lunokod no está pensado para menores de 13 años, y no conservamos sus datos a sabiendas.

Si esta política cambia, el texto nuevo aparece aquí con su fecha, y los cambios importantes se comunican en la app.
