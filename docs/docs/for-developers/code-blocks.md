# Bloques de código en el lector

[Documentación](../index.md) · [English](../en/for-developers/code-blocks.md)

El lector conserva la estructura de los bloques de código de correos HTML y les aplica resaltado cuando puede identificar el lenguaje. Si el lenguaje es desconocido, conserva el texto en un bloque sin resaltar.

| Token | Ejemplo | Color |
| --- | --- | --- |
| Palabra reservada | `func`, `return`, `if` | Acento del tema |
| Cadena | `"hola"` | Amarillo |
| Comentario | `// ...` | Color secundario |
| Número | `42`, `0xFF` | Naranja |
| Función | `Println` | Azul |
| Tipo | `string` | Cian |
| Constante | `true`, `false`, `nil` | Púrpura |
| Puntuación | `{ } ( )` | Texto tenue |

## Lenguajes

Se incluyen Go, Python, JavaScript, TypeScript, Rust, C, C++, Java, Ruby, Bash, HTML, CSS, JSON, YAML, SQL y Markdown. Se reconocen alias como `py`, `js`, `ts`, `rs`, `sh`, `yml` y `md`.

## Procesamiento

1. `internal/htmlsanitizer` limpia el contenido HTML antes de renderizarlo.
2. `clib/htmlconv.c` convierte `<pre><code>` y conserva la etiqueta de lenguaje cuando existe.
3. `view/highlight.go` aplica el resaltado.
4. `view/html.go` adapta el bloque a la presentación del lector.

Usa un identificador tras la cerca de Markdown al redactar para comunicar el lenguaje al renderizador:

```go
fmt.Println("Hola desde Buzón")
```

Para añadir soporte, registra los alias y el comportamiento de resaltado y comprueba que el bloque conserva indentación y saltos de línea. Ejecuta `go test ./view ./clib`.
