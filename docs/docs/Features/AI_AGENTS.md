# Enviar correo desde agentes de IA

[Documentación](../index.md) · [English](../en/Features/AI_AGENTS.md)

`buzon send` permite a un agente preparar un correo mediante la CLI sin abrir la interfaz. Configura una cuenta en Buzón y verifica que su contraseña o el token OAuth estén disponibles.

```sh
buzon send --to ana@example.com --subject "Notas de la reunión" --body "Adjunto el resumen."
```

El agente puede especificar `--from` para elegir cuenta, `--cc` y `--bcc` para copias, `--attach` para archivos y `--body -` para leer el texto de la entrada estándar. La [referencia de comandos](CLI.md#buzon-send) incluye firma, cifrado y códigos de salida.

## Usar la habilidad de envío

El repositorio incluye [una habilidad para enviar correo](../../../SKILLS/send-email/SKILL.md) que explica la sintaxis y pide confirmar destinatarios, asunto y contenido antes del envío. Instálala siguiendo el mecanismo de habilidades del agente que uses. En Claude Code puedes enlazar la carpeta `SKILLS/send-email` desde `~/.claude/skills/`.

## Usar desde un script

```sh
buzon send --to equipo@example.com --subject "Reporte diario" --body - < reporte.md
```

El comando funciona en tareas programadas y scripts si la cuenta y las credenciales están accesibles en el entorno donde se ejecutan. Protege las credenciales y evita imprimir tokens en registros.
