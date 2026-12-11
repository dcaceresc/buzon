# Correo firmado y cifrado con PGP

[Documentación](../index.md) · [English](../en/Features/PGP.md)

Buzón firma y verifica mensajes PGP. También cifra mensajes para destinatarios que tengan una clave pública disponible y descifra correo con tu clave privada.

## Configurar una cuenta con GnuPG

Genera una clave con `gpg --full-generate-key` o usa una que ya tengas. Exporta los archivos que usarás en Buzón. Sustituye la dirección de ejemplo por la de tu clave.

```sh
mkdir -p ~/.config/buzon/pgp
chmod 700 ~/.config/buzon/pgp
gpg --export --armor ana@example.com > ~/.config/buzon/pgp/public.asc
gpg --export-secret-keys --armor ana@example.com > ~/.config/buzon/pgp/private.asc
chmod 600 ~/.config/buzon/pgp/private.asc
```

En **Configuración → Cuentas**, selecciona **Archivo** como origen y guarda las rutas de clave pública y privada. Los ajustes se guardan por cuenta:

```json
{
  "pgp_public_key": "/home/ana/.config/buzon/pgp/public.asc",
  "pgp_private_key": "/home/ana/.config/buzon/pgp/private.asc",
  "pgp_sign_by_default": true,
  "pgp_encrypt_by_default": false
}
```

## Firmar y cifrar

En el redactor, usa los controles PGP de la fila de adjuntos. Puedes activar la firma por defecto en la cuenta. Para el cifrado, guarda la clave de cada destinatario en `~/.config/buzon/pgp/<correo>.asc`. Buzón incluye tu propia clave pública para que puedas leer el mensaje enviado.

Si faltan claves, Buzón puede pedirte permiso para buscarlas mediante [Web Key Directory](https://datatracker.ietf.org/doc/draft-koch-openpgp-webkey-service/). WKD consulta el dominio del destinatario por HTTPS y guarda las claves localmente. El operador del dominio puede saber para qué dirección se hizo la búsqueda. Al verificar una firma recibida, Buzón también puede buscar la clave que falta.

## Usar YubiKey

Configura el acceso PC/SC y comprueba que GnuPG reconoce la tarjeta con `gpg --card-status`. Luego selecciona **YubiKey** como origen en la cuenta PGP y conserva disponible el archivo de clave pública. Algunas operaciones requieren el PIN o un toque de confirmación. La [guía detallada de YubiKey](../en/Features/PGP.md#setting-up-pgp-with-yubikey) explica las dependencias por sistema y cómo importar o generar claves en la tarjeta.

## Resolver problemas

Si no se detecta la tarjeta, comprueba PC/SC, permisos de dispositivo y si otro proceso tiene abierto el lector. Si una firma aparece como no verificada, comprueba que tienes la clave pública del remitente y coteja su huella antes de confiar en ella. Los [casos de diagnóstico](../en/Features/PGP.md#troubleshooting) incluyen pinentry, permisos USB y problemas con `scdaemon`.

[Configuración S/MIME](SMIME.md) describe el método alternativo basado en certificados.

## Preparar PC/SC para una YubiKey

| Sistema | Paquetes o servicios |
| --- | --- |
| Debian y Ubuntu | `pcscd` y `pcsc-tools` |
| Arch Linux | `pcsclite` y `ccid` |
| Fedora | `pcsc-lite` y `pcsc-lite-ccid` |
| macOS | El sistema incluye PC/SC. Instala GnuPG si necesitas gestionar la tarjeta |

En sistemas con systemd, revisa el servicio con `systemctl status pcscd`. En macOS, comprueba la tarjeta con `gpg --card-status`. Si la aplicación ve la tarjeta pero no puede acceder a ella, comprueba si GnuPG u otro cliente está ocupando el lector. Puedes cerrar el proceso de tarjeta de GnuPG con `gpgconf --kill scdaemon` y volver a probar.

Para preparar una clave en hardware, elige una de estas rutas:

- **Mover una subclave existente**. Haz antes una copia segura de la clave privada. Abre `gpg --edit-key <id>`, selecciona la subclave correspondiente y usa `keytocard`. Comprueba las ranuras de firma y cifrado antes de guardar.
- **Generar claves en la tarjeta**. Abre `gpg --card-edit`, entra en el modo `admin` y usa `generate`. Exporta la clave pública para configurar Buzón y distribuirla a tus contactos.

Para descifrar, conecta la tarjeta, abre el mensaje y escribe el PIN cuando Buzón lo solicite. Si la tarjeta exige confirmación física, tócala cuando lo indique. Lee el [procedimiento y ejemplos completos](../en/Features/PGP.md#setting-up-pgp-with-yubikey) antes de trasladar una clave que ya usas.

## Indicadores y diagnóstico

El lector indica si un mensaje está firmado, verificado o cifrado. Si el remitente publica una clave mediante WKD, Buzón puede actualizar el indicador después de encontrarla. Si no encuentra la clave, obténla por otro canal y comprueba la huella.

| Síntoma | Qué revisar |
| --- | --- |
| El daemon PC/SC no responde | Comprueba que `pcscd` está instalado y en ejecución |
| Buzón no encuentra la tarjeta | Prueba `gpg --card-status` o `pcsc_scan` y revisa que la tarjeta esté conectada |
| Error de permisos USB | Comprueba los permisos y reglas udev correspondientes al dispositivo |
| El lector está ocupado | Cierra aplicaciones que usen la tarjeta y reinicia `scdaemon` si hace falta |
| Error de PIN | Comprueba el PIN de usuario y los intentos restantes |
| No hay una clave en el llavero | Revisa la ruta y que el archivo corresponda a la cuenta o al remitente |
| Aparece pinentry y bloquea la terminal | Revisa la configuración de GnuPG y del lector de tarjetas |
