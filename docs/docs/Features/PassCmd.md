# Comando de contraseña (`pass_cmd`)

[Documentación](../index.md) · [English](../en/Features/PassCmd.md)

`pass_cmd` permite recuperar una contraseña desde un gestor externo en lugar de usar el llavero del sistema. Añade la clave a la cuenta correspondiente en `~/.config/buzon/config.json`:

```json
{
  "accounts": [
    {
      "id": "personal",
      "email": "ana@example.com",
      "service_provider": "custom",
      "imap_server": "imap.example.com",
      "smtp_server": "smtp.example.com",
      "pass_cmd": "pass show email/ana@example.com"
    }
  ]
}
```

Buzón ejecuta el comando mediante `sh -c`. Usa su salida estándar como contraseña después de quitar los saltos de línea finales. El comando debe terminar con código `0`.

| Herramienta | Valor de `pass_cmd` |
| --- | --- |
| pass | `pass show email/ana@example.com` |
| gopass | `gopass show -o email/ana@example.com` |
| age | `age --decrypt -i ~/.age/key.txt ~/.secrets/mail.age` |
| Script local | `~/.local/bin/get-mail-password.sh` |

Si `pass_cmd` está configurado, tiene prioridad sobre el llavero y la contraseña almacenada en la configuración cifrada. Si el comando falla, Buzón registra el error y la autenticación queda sin contraseña. La salida del comando se usa en memoria. El archivo de configuración solo guarda el comando.
