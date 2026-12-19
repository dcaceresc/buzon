# Cifrado de datos locales

[Documentación](../index.md) · [English](../en/Features/Encryption.md)

El cifrado de la aplicación protege los archivos locales de Buzón con la contraseña que eliges. La contraseña se pide al abrir la aplicación.

## Activar y desbloquear

1. Abre **Configuración → Cifrado de la aplicación**.
2. Introduce una contraseña, confírmala y activa el cifrado.
3. Al volver a abrir Buzón, escribe la contraseña en la pantalla de bloqueo y pulsa `Enter`.

El mecanismo usa [go-secretbox](https://github.com/floatpane/go-secretbox), Argon2id y AES-256-GCM. Los metadatos se guardan en `secure.meta`. La contraseña protege la configuración y la caché en disco, que se descifran durante la sesión. Con el cifrado activo, Buzón sincroniza en primer plano y detiene el daemon. La sincronización y los avisos de correo en segundo plano se suspenden mientras la aplicación está cerrada.

## Desactivar

Abre **Configuración → Cifrado de la aplicación** y confirma la desactivación. Buzón vuelve a guardar los archivos como JSON sin cifrar, devuelve las contraseñas de correo al llavero y quita `secure.meta`.

La contraseña de cifrado requiere mantenerse disponible para recuperar los datos. Las claves y certificados externos de PGP y S/MIME, así como los tokens OAuth, se gestionan por separado.
