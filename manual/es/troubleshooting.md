# Cuando algo no funciona

Casi todos los problemas se reducen a uno de estos. Mira aquí primero.

## No hay conexión con el ordenador

La app lo dice encima de la lista de proyectos y debajo del nombre del chat. Si las tareas aún no se han cargado, también lo dice ahí. Sigue intentándolo sola. Si continúa así:

1. ¿Está encendido y despierto? Un portátil con la tapa cerrada está en reposo.
2. ¿Tiene internet? Abre en él cualquier sitio.
3. ¿Está funcionando el programa? En el ordenador:

   ```sh
   ~/.local/bin/hegemon status
   ```

   Si no, `~/.local/bin/hegemon restart` lo pone en marcha.

Los mensajes que escribas entretanto no se pierden: se envían en cuanto vuelve la conexión.

## El código no funciona

Vale durante diez minutos y para un solo dispositivo. Obtén otro con `~/.local/bin/hegemon pair`.

## «command not found»

Tu terminal no busca en `~/.local/bin`. Escribe la ruta completa, `~/.local/bin/hegemon`, como en estas páginas.

## El agente no está listo

Abre **Agentes y uso**. Ahí dice qué falta: el agente no está instalado, no se ha iniciado sesión o su suscripción ha terminado. Después de iniciar sesión, toca **Comprobar de nuevo**.

## Las tareas no empiezan

Abre las tareas del proyecto y lee la línea bajo **Inicio automático**. Dice por qué:

- Está desactivado: actívalo.
- [Un límite](limits.md#cuando-el-límite-está-casi-agotado) se ha agotado: siguen tras la renovación.
- Dos tareas han fallado seguidas: míralas y vuelve a activarlo.
- Otra tarea [va sola](parallel.md#dos-tipos-especiales) en este momento.

## No se ofrece hacer varias tareas a la vez

La propia carpeta del proyecto tiene que ser un repositorio de git. Pide al chat del proyecto que prepare git.

## El Mac pregunta por el acceso a una carpeta

macOS protege Escritorio, Documentos, Descargas y algunas más. Si un agente necesita algo de ahí, aparece una pregunta en la pantalla del propio ordenador, y el trabajo espera hasta que alguien la responda. Los proyectos en `~/Dev` no tienen este problema.

## Falta algo de lo que dicen estas páginas

Puede que la app o el programa del ordenador sean más antiguos que la documentación. Actualiza la app y ejecuta `~/.local/bin/hegemon update` en el ordenador.

## Cuéntanoslo

**Informar de un problema**, en los ajustes, nos envía lo que has escrito junto con un registro técnico. El registro no contiene nombres, rutas ni palabras tuyas, y lo ves entero antes de que salga.
