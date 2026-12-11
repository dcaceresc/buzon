# Interfaz de Buzón

[Documentación](../index.md) · [English](../en/Features/UI.md)

Buzón usa Bubble Tea para adaptar la interfaz al ancho y alto de la terminal. El borde de acento identifica el panel con foco, `▌` indica la fila activa y la barra de ayuda muestra los atajos del contexto. Puedes cambiar el [tema](Themes.md) y los [atajos](Keybinds.md).

## Menú principal

![Menú principal de Buzón](../assets/features/main_menu.png)

Usa `↑/↓` o `j/k` para recorrer el menú y `Enter` para abrir una opción. El menú también muestra avisos, como errores, mensajes nuevos y acciones completadas.

## Bandeja de entrada

![Bandeja de entrada](../assets/features/inbox_view.png)

- Las pestañas cambian entre cuentas y la vista **Todas las cuentas**. La barra lateral muestra las carpetas y el correo sin leer cuando hay espacio.
- Los mensajes sin leer resaltan en negrita y con un punto. El [modo visual](../usage.md#visual-mode-multi-select) marca la selección con `✓`. El borde superior muestra carpeta, contador, filtro y modo de conversación.
- La [vista de conversaciones](THREADED_VIEW.md) agrupa mensajes. La [vista dividida](SPLIT_VIEW.md) abre una vista previa a la derecha o debajo de la lista.

## Lector y redactor

![Lector de correo](../assets/features/email_view.png)

En el lector aparecen asunto, participantes, fecha, adjuntos y estados de [PGP](PGP.md) o [S/MIME](SMIME.md). Si el correo contiene una invitación, se muestra una tarjeta de [calendario](CALENDAR.md). Pulsa `Tab` para pasar a los adjuntos y `Enter` para abrir el seleccionado.

![Redactor de correo](../assets/features/compose_email.png)

El redactor muestra campos de dirección y asunto, cuerpo, firma y adjuntos. El enlace **Cc · Cco** revela esos campos cuando están ocultos. Si tienes varias cuentas, también puedes cambiar la dirección de envío desde **De**. Los controles de firma y cifrado aparecen cuando la cuenta los admite. La ayuda de cada campo se puede ocultar desde **Configuración → General**.

## Configuración, paleta y avisos

![Ajustes generales de Buzón](../assets/features/settings.png)

La configuración agrupa cuentas, preferencias, temas y plugins. Los formularios muestran el campo con foco y su ayuda. Al agregar una cuenta, el formulario solicita el correo, el método de acceso y los datos requeridos por el proveedor. `F2` abre el formulario avanzado.

Pulsa `Ctrl+K` para buscar acciones en la paleta. Los avisos de envío, archivado, eliminación y movimiento pueden ofrecer `u` para deshacer. El tiempo se ajusta con `undo_delay_seconds`.

<a id="mouse-support"></a>

## Ratón

Activa el ratón desde **Configuración → General → Compatibilidad con ratón** o con `"mouse_enabled": true` en [la configuración](../Configuration.md). El asistente inicial también ofrece esta opción.

| Acción | Qué hace |
| --- | --- |
| Pasar sobre una fila o botón | Resalta la opción. En la paleta, el resaltado sigue al puntero |
| Clic o doble clic | Selecciona una fila o la abre con doble clic. En el menú, las pestañas y las carpetas basta un clic |
| Clic en la ayuda inferior | Ejecuta el atajo cuando la ayuda está resaltada |
| Rueda | Desplaza el panel situado bajo el puntero. En menús puede mover la selección |
| Arrastrar la barra | Desplaza listas, correo, redactor y paleta |
| Clic fuera de un diálogo | Cierra los diálogos que admiten esa acción, como la paleta y el selector de carpetas |
