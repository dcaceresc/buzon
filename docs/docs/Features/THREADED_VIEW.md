# Vista de conversaciones

[Documentación](../index.md) · [English](../en/Features/THREADED_VIEW.md)

Buzón agrupa mensajes relacionados mediante el algoritmo JWZ. Usa `Message-ID`, `In-Reply-To` y `References` y, cuando faltan esos encabezados, recurre al asunto sin prefijos de respuesta o reenvío. El agrupamiento se recalcula al cambiar la caché de la carpeta.

## Activar

Activa **Vista de conversaciones** en **Configuración → General**, o añade `"enable_threaded": true` en `~/.config/buzon/config.json`. Pulsa `T` (`inbox.toggle_threaded`) en una carpeta para sobrescribir ese ajuste solo allí. La elección individual queda en `folder_cache.json`, bajo `threaded_folders`, y prevalece sobre el valor general.

## Usar

![Hilo expandido en la bandeja de entrada de Buzón](../assets/features/threading_demo.png)

Una conversación contraída aparece con `▸` y la cantidad de mensajes. Pulsa `Enter` para expandirla. Los mensajes individuales llevan `↳`. Pulsa `Enter` en la fila `▴` para cerrar el hilo. Los movimientos por la lista y el modo visual conservan sus atajos habituales. Las acciones sobre una conversación contraída se aplican al mensaje raíz. Expándela para elegir una respuesta concreta.
