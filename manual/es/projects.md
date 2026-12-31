# Proyectos

Un proyecto es una carpeta de tu ordenador con su propio chat. La pantalla principal los muestra todos, con lo que está pasando en cada uno.

![La pantalla principal: límites, tareas y proyectos](img/home.webp)

## Dónde están los proyectos

Todo lo que hay en la carpeta `~/Dev` de tu ordenador es un proyecto. Pon ahí una carpeta y aparecerá en la app. Empieza un proyecto en la app y su carpeta aparecerá ahí, con git ya preparado.

¿La carpeta está en otro sitio y tiene que quedarse allí? Ejecuta esto dentro de ella, en el ordenador:

```sh
~/.local/bin/hegemon add
```

## Moverte por la lista

- Arriba están los proyectos que has usado en las dos últimas semanas. Los demás están en **Otros proyectos**.
- Desliza un proyecto hacia la derecha y toca **Fijar**: se queda siempre arriba.
- Deslízalo hacia la izquierda y toca **Archivar**, o **Más** para cambiarle el nombre, ver sus archivos o eliminarlo.
- **Buscar** encuentra un proyecto por su nombre, su descripción o el último mensaje. Para buscar en un chat entero, abre **Buscar** en el menú de ese chat.

Si solo tienes un proyecto, la app se abre directamente en su chat, y la lista queda un paso atrás.

## Archivar o eliminar

| | El chat | La carpeta en el ordenador |
| --- | --- | --- |
| **Archivar** | Sale de la lista y vuelve con **Desarchivar** | Se queda |
| **Eliminar** | Va a **Chats eliminados**, en los ajustes | Va a la papelera |

Una carpeta conectada con `hegemon add` nunca se tira: el proyecto sale de la app y la carpeta se queda donde estaba.
