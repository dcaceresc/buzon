# Configurar el plugin de reescritura con IA

[Documentación](../index.md) · [English](../en/setup-guides/ai-rewrite.md)

El plugin `ai_rewrite.lua` envía el borrador al proveedor que configures para aplicar una instrucción de reescritura.

```sh
buzon install https://raw.githubusercontent.com/dcaceresc/buzon/master/plugins/ai_rewrite.lua
buzon config ai_rewrite
```

Edita `API_URL`, `API_KEY` y `MODEL` en el archivo del plugin.

| Proveedor | Punto de acceso | Configuración |
| --- | --- | --- |
| Ollama | `http://localhost:11434/v1/chat/completions` | Usa un modelo descargado, por ejemplo `llama3`. Deja `API_KEY` vacío |
| OpenAI | `https://api.openai.com/v1/chat/completions` | Usa una clave de tu cuenta y un modelo disponible |
| Gemini | `https://generativelanguage.googleapis.com/v1beta/openai/chat/completions` | Usa una clave de Google AI Studio y un modelo compatible |
| Claude mediante LiteLLM | `http://localhost:4000/v1/chat/completions` | Configura el proveedor y el modelo en el proxy local |

Conserva cualquier clave fuera del control de versiones. Reinicia Buzón, abre un borrador en el redactor, pulsa `Ctrl+R` y escribe una instrucción como «Hazlo más breve». Revisa la reescritura antes de enviar el mensaje.
