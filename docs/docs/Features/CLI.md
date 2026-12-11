# Referencia de comandos

[Documentación](../index.md) · [English](../en/Features/CLI.md)

Ejecuta `buzon --help` para listar comandos. Los subcomandos funcionan sin abrir la interfaz. Usa direcciones y rutas propias en lugar de los ejemplos.

## buzon send

```sh
buzon send --to ana@example.com --subject "Hola" --body "¿Nos reunimos mañana?"
printf 'Texto del mensaje\n' | buzon send --to ana@example.com --subject "Aviso" --body -
```

| Opción | Uso |
| --- | --- |
| `--to`, `--subject` | Destinatarios separados por comas y asunto, ambos requeridos |
| `--body` | Cuerpo en texto o Markdown. `-` lee de la entrada estándar |
| `--from` | Correo de la cuenta de envío. Por defecto se usa la primera |
| `--cc`, `--bcc` | Destinatarios en copia y copia oculta |
| `--attach` | Ruta de un adjunto. Puede repetirse |
| `--signature=false` | Suprime la firma predeterminada |
| `--sign-pgp`, `--sign-smime` | Firma PGP o S/MIME |
| `--encrypt-smime` | Cifrado S/MIME |

## buzon apply

Comprueba o aplica un parche al árbol de trabajo. Acepta archivo o entrada estándar. Usa `--repo` para indicar un destino, `--check` para verificar sin escribir, `--reverse` para deshacer el parche y `--series` para aplicar un mbox en orden.

```sh
buzon apply --check cambio.patch --repo ~/proyectos/repositorio
buzon apply serie.mbox --series --repo ~/proyectos/repositorio
```

La comprobación puede fallar si hay conflictos, archivos inesperados o rutas inseguras. Consulta la [guía de parches](../for-developers/patch-email.md).

## buzon send-patch

Envía un parche o serie generada desde Git. `--to` es obligatorio. `--repo` selecciona el repositorio y `--range` el rango de commits. Si omites ambos se usa el directorio actual y `HEAD~1..HEAD`. También puedes usar `--cc`, `--from`, `--subject` y `--version` para indicar una revisión de la serie.

```sh
buzon send-patch --to lista@example.org --range origin/main..HEAD --version 2
```

`send`, `apply` y `send-patch` devuelven `0` si la operación termina correctamente y `1` si falla.

## buzon marketplace

Abre el [catálogo de plugins](../marketplace.md).

## buzon install

Instala un plugin desde una URL o un archivo local.

```sh
buzon install https://raw.githubusercontent.com/dcaceresc/buzon/master/plugins/hello.lua
buzon install ~/Descargas/plugin.lua
```

## buzon contacts export

Exporta contactos en JSON o CSV. Sin `-o`, la salida se escribe en la terminal. Usa `--no-header` si necesitas CSV sin encabezado.

```sh
buzon contacts export
buzon contacts export -f csv -o contactos.csv
```

## buzon dict

Gestiona [diccionarios ortográficos](Spellcheck.md) instalados.

```sh
buzon dict add es
buzon dict list
buzon dict remove es
```

## buzon config

Abre la configuración general en el editor. Si indicas el nombre de un plugin, abre su configuración.

```sh
buzon config
buzon config ai_rewrite
```

## buzon oauth

Autoriza cuentas de [Gmail](../setup-guides/gmail.md) y [Outlook](../setup-guides/outlook.md). Indica `--provider gmail` o `--provider outlook` para cuentas con dominio propio.

```sh
buzon oauth auth ana@example.org --provider outlook
buzon oauth token ana@example.org
buzon oauth revoke ana@example.org
```

`oauth token` imprime un token de acceso. Evita guardar esa salida en registros o documentación.

## buzon daemon

Inicia, detiene y consulta el [servicio de segundo plano](DAEMON.md).

## buzon update

Descarga el binario estable más reciente de GitHub Releases y verifica la suma SHA-256 antes de reemplazar el ejecutable.

## buzon version

Muestra la versión del ejecutable. Puedes usar `buzon --version`, `buzon -v` o `buzon version`.
