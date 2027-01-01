# Instalar y conectar

Un comando en el ordenador y un código en el teléfono. Se tarda un par de minutos.

## Paso a paso

1. En el ordenador, abre un terminal y ejecuta este comando. No hacen falta permisos de administrador.

   ```sh
   curl -fsSL https://lunokod.semenov.ai/install | sh
   ```

   Al terminar muestra un código QR y nueve números.

   Puede que macOS avise de que un programa ya puede ejecutarse en segundo plano. Es Lunokod: tiene que estar en marcha para que tu teléfono llegue a él.

2. En el teléfono, abre Lunokod y toca **Escanear el código**. Apunta con la cámara al código. ¿No puedes usar la cámara? Toca **Escribir los números**. ¿No tienes la app? [Usa un navegador](browser.md): ahí sirven los mismos números.

3. Comprueba que haya un agente. Si todavía no hay ninguno listo, la app pregunta **¿Qué suscripción tienes?** y te ayuda a instalar uno.

![La primera pantalla: escanear el código o escribir los números](img/first.webp)

El código sirve una sola vez y durante diez minutos. Para obtener otro, ejecuta esto en el ordenador:

```sh
~/.local/bin/lunokod pair
```

> **¿Lo instalaste antes de enero de 2027?** Entonces el comando se llama `hegemon` hasta que Lunokod se actualice solo. Después funcionan los dos nombres.

## Si el Mac no tiene git

La instalación te lo dice, y macOS muestra su propia ventana, que ofrece las herramientas para desarrolladores: git es una de ellas. Pulsa ahí **Instalar** y espera unos minutos antes de tu primer proyecto. ¿No aparece la ventana? Ejecuta `xcode-select --install`. Gracias a git, varias tareas pueden [trabajar en paralelo](parallel.md) y tú puedes deshacer lo que hizo una tarea.

## En un Mac, desde la app

Si tienes la app para Mac, puedes saltarte el terminal: pulsa **Instalar en este Mac**. La app instala el programa y se conecta a él por sí sola.

Si el Mac no tiene git, la app te ofrece instalarlo. Acepta.

## Iniciar sesión en un agente

Los agentes trabajan con tu propia cuenta, así que hay que iniciar sesión una vez en cada uno.

| Agente | Dónde se inicia sesión |
| --- | --- |
| Codex, OpenCode | Desde el teléfono o en el ordenador |
| Claude Code, Antigravity | En el propio ordenador: en su terminal o en la app para Mac |

Para Claude Code el comando es `~/.local/bin/claude auth login`. La app del teléfono también lo muestra y se da cuenta sola cuando ya has iniciado sesión.

Si ya usas un agente en el terminal, la sesión está iniciada y no tienes que hacer nada.

## Conectar otro dispositivo

Abre **Ajustes**, luego **Dispositivos** y luego **Añadir un dispositivo**. Aparece un código nuevo para escanear. Todos los dispositivos conectados ven todos los chats.

Un segundo ordenador también se añade en los ajustes, con **Añadir un ordenador**. Para pasar de uno a otro, toca el nombre del ordenador en la pantalla principal.

## Que el ordenador no se duerma

Los agentes solo trabajan mientras el ordenador está encendido. Lunokod evita que entre en reposo mientras hay tareas en marcha. Para poder acceder a él en cualquier momento, activa **No entrar en reposo al estar enchufado** en los ajustes. Un portátil con la tapa cerrada entra en reposo de todos modos.

## Actualizar y desinstalar

El programa del ordenador se actualiza solo. Si en ese momento hay agentes trabajando, después siguen donde se quedaron.

Para quitarlo, ejecuta `~/.local/bin/lunokod uninstall`. Te pregunta si quieres eliminar los chats. Tus proyectos se quedan donde están.
