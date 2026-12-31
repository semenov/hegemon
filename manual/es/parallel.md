# Varias tareas a la vez

De entrada, un proyecto hace las tareas de una en una. Si permites más, cada una trabaja en una copia del proyecto y no se estorban.

## Cómo activarlo

Abre las tareas del proyecto, toca **A la vez** y elige un número, hasta 12. O díselo al chat: «haz tres tareas a la vez».

Dos o tres es un buen comienzo. Con más tareas, tus [límites](limits.md) se gastan antes y el ordenador trabaja más: compilar ocupa memoria.

## Cómo evitan chocar

![Tres tareas trabajan en copias y se fusionan de una en una](img/copies.svg)

1. Cada tarea que cambia archivos recibe su propia copia del proyecto y su propia rama de git.
2. Trabaja y hace sus commits ahí. Tu carpeta no se toca.
3. Al terminar, incorpora lo que otras han hecho entretanto y vuelve a comprobar su trabajo.
4. Después, su trabajo se fusiona en tu rama principal, tarea por tarea. Las que aguardan turno muestran {violet|Espera la fusión}.

Si has cambiado algo por tu cuenta en la carpeta del proyecto y no has hecho commit, sigue siendo tuyo. Las tareas no lo sobrescriben.

> **Hace falta git.** La propia carpeta del proyecto tiene que ser un repositorio de git. Los proyectos nuevos creados en Lunokod ya lo son. Sin git, las tareas van una tras otra, en la misma carpeta.

## Dos tipos especiales

- **No cambia archivos**: la tarea solo investiga algo. Estas tareas no esperan a las demás.
- **Va sola**: la tarea estorbaría a todas, por ejemplo un gran cambio de nombres. Empieza cuando las demás han terminado, y las que cambian archivos la esperan.

El agente marca las tareas por su cuenta. Puedes cambiarlo en la página de la tarea, en **Cómo hacerla**.

## Reglas para todas las tareas

¿Hay algo que solo puede usar una tarea cada vez, o una comprobación que nunca debe faltar? Díselo al chat del proyecto. Él mantiene **Las reglas del proyecto para las tareas**, y todas las tareas las reciben.
