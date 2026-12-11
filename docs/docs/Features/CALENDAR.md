# Invitaciones de calendario

[Documentación](../index.md) · [English](../en/Features/CALENDAR.md)

El lector detecta partes MIME `text/calendar` y adjuntos `.ics`. Al abrir el mensaje, muestra una tarjeta con título, fecha, ubicación y organizador. Los datos de la invitación se guardan en la caché del mensaje.

| Tecla | Respuesta |
| --- | --- |
| `1` | Aceptar |
| `2` | Rechazar |
| `3` | Aceptar provisionalmente |

Los atajos aparecen al detectar una invitación. Buzón envía un correo al organizador con el estado `ACCEPTED`, `DECLINED` o `TENTATIVE`, una parte `text/calendar; method=REPLY` y el adjunto `invite.ics`. Mantiene el hilo mediante los encabezados del correo original y usa iMIP (RFC 6047).

Outlook, Apple Calendar y Thunderbird admiten estas respuestas. Google Calendar puede entregar la respuesta como correo sin actualizar la asistencia por su cuenta. Buzón reconoce invitaciones nuevas (`REQUEST`) y cancelaciones (`CANCEL`). Si no puede leer un calendario, muestra el archivo como adjunto.
