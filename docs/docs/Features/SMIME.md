# Correo firmado y cifrado con S/MIME

[Documentación](../index.md) · [English](../en/Features/SMIME.md)

S/MIME firma, verifica, cifra y descifra correo mediante certificados. Los certificados y las claves se configuran por cuenta.

## Configurar una cuenta

Obtén un certificado de una autoridad de certificación o crea uno autofirmado para pruebas. En **Configuración → Cuentas**, selecciona la cuenta e indica las rutas al certificado y la clave privada en formato PEM.

```json
{
  "smime_cert": "/home/ana/.certs/cert.pem",
  "smime_key": "/home/ana/.certs/private.pem",
  "smime_sign_by_default": true
}
```

Usa los controles S/MIME en la fila de adjuntos para firmar o cifrar. Para cifrar, guarda los certificados públicos de los destinatarios en `~/.config/buzon/certs/<correo>.pem`. Buzón incluye tu certificado para que puedas leer el mensaje en la carpeta de enviados.

## Generar un certificado de prueba

```sh
mkdir -p ~/.certs
openssl req -x509 -newkey rsa:4096 -keyout ~/.certs/private.pem -out ~/.certs/cert.pem \
  -days 365 -nodes -subj "/CN=Ana/emailAddress=ana@example.com"
chmod 600 ~/.certs/private.pem
```

`-nodes` deja la clave privada sin frase de paso. Protege el archivo y usa un certificado emitido por una autoridad de confianza para intercambio habitual. Un destinatario debe confiar explícitamente en un certificado autofirmado para que desaparezcan los avisos de firma. Consulta [los pasos por sistema](../en/Features/SMIME.md#trusting-your-self-signed-certificate).

```sh
openssl x509 -in ~/.certs/cert.pem -noout -text
```

Puedes usar este comando para revisar el titular y las fechas de vigencia. Si la firma no se verifica, comprueba que el certificado corresponde al remitente y que su cadena es de confianza.
