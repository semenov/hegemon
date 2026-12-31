# Qué significa cada estado

El color de una tarjeta te dice si hace falta algo de ti. Solo el rosa lo pide.

![Los estados de una tarea y cómo pasa de uno a otro](img/states.svg)

| Estado | Qué significa | Qué haces tú |
| --- | --- | --- |
| {pink|Te necesita} | El agente preguntó algo o el trabajo falló | Responde o toca **Continuar** |
| {mint|En curso} | Un agente está trabajando en ella | Nada |
| {violet|En espera} | Ya empezó y espera algo | Nada, sigue sola |
| {blue|Sin empezar} | Está en la cola | Nada, o iníciala tú |
| {mint|Hecho} | Terminada, con un informe | Léelo cuando quieras |

## {pink|Te necesita}

Casi siempre es una pregunta o un permiso. La página dice qué ha pasado, qué hace falta y qué elegiría el agente. Muchas veces basta un toque: mira [Bandeja de entrada](inbox.md).

A veces el trabajo no sale. Entonces la página tiene **Qué salió mal** y el botón **Continuar**, que lo retoma en el mismo punto. Los tropiezos breves, como una conexión perdida, se reintentan solos antes de que te enteres.

## {mint|En curso}

Al lado puedes ver una de estas cosas:

- **En pausa hasta** y una hora: el [límite](limits.md#cuando-el-límite-está-casi-agotado) del agente está casi agotado. La tarea sigue sola cuando se renueva. ¿Tienes prisa? **Continuar ahora**.
- **Continúa más tarde**: el límite está agotado del todo. La tarea sigue sola cuando se renueva.
- Una línea con el paso actual, para que sepas que sigue viva.

## {violet|En espera}

La tarea ya ha empezado y continuará sin ti. La tarjeta dice a qué espera:

| En la tarjeta | Por qué |
| --- | --- |
| **Proceso largo en marcha** | Una compilación, unas pruebas o una medición avanzan por su cuenta |
| **Espera la fusión** | El trabajo está terminado y otra tarea está incorporando sus cambios en este momento |
| **Espera a otras** | Pidió algo a otra tarea o a otro proyecto |
| **Espera a que haya sitio en el ordenador** | Falta memoria o disco; empieza en cuanto haya suficiente |
| **Detenida** | La detuviste tú o el chat del proyecto, y puede continuar |

## {blue|Sin empezar}

Está en la cola. El texto discreto junto a la etiqueta dice a qué espera: su turno, una tarea a la que da continuidad o que toques **Iniciar**. Más en [La cola](queue.md).

## {mint|Hecho} y canceladas

Una tarea terminada se queda en **Historial** para siempre. Una cancelada también, y **Devolver al trabajo** la pone otra vez en la cola.
