# DSyncEnv

**DSyncEnv** es una herramienta de línea de comandos (CLI) escrita en Go, diseñada para la sincronización y gestión de entornos de desarrollo de forma **totalmente segura y gratuita**. Te permite sincronizar tus variables de entorno, alias y dotfiles (`.bashrc`, `.zshrc`, etc.) entre múltiples ordenadores utilizando cifrado de extremo a extremo (E2E) y la infraestructura gratuita de GitHub Gists.

Nadie (ni siquiera GitHub) podrá ver tus secretos, contraseñas o variables, ya que todo se comprime y se cifra localmente en tu máquina usando **AES-256-GCM** y contraseñas derivadas mediante **Argon2id** antes de subir a la nube.

---

## 🌟 Características Principales

- 🔐 **Cifrado E2E Real:** Todo el proceso de compresión y cifrado ocurre en tu máquina. La nube solo almacena bytes ininteligibles.
- ☁️ **Nube Gratuita e Ilimitada:** Usa GitHub Gists como backend de almacenamiento sin coste ni necesidad de configurar bases de datos.
- ⚡ **Compresión Inteligente:** Usa `gzip` antes del cifrado para minimizar el consumo de ancho de banda y almacenamiento.
- 🐚 **Inyección Nativa (Eval):** Genera comandos compatibles con `bash` y `fish` para cargar directamente las variables desencriptadas en la sesión activa sin dejar rastro en disco.
- 🔍 **Diff Integrado:** Compara tu estado local con el estado remoto cifrado antes de descargar y sobreescribir tus dotfiles.
- 🖥️ **TUI:** Interfaz visual opcional de terminal gestionada con `Bubbletea`.

---

## ⚙️ Configuración y Requisitos

### 1. Requisitos
- [Go 1.21+](https://go.dev/) (solo si deseas compilarlo desde el código fuente).

### 2. Crear credenciales en la nube
Para utilizar la sincronización en la nube, necesitas un Token de GitHub y crear un Gist vacío:
1. Ve a tus [Settings de GitHub > Developer Settings > Personal access tokens (classic)](https://github.com/settings/tokens).
2. Genera un nuevo token marcando **únicamente** la casilla `gist`. Copia el token (empieza por `ghp_`).
3. Ve a [gist.github.com](https://gist.github.com/), crea un archivo con nombre cualquiera (ej. `storage.json`) con el contenido `{}` y dale a **Create secret gist**.
4. En la barra de direcciones, copia el ID largo que aparece al final de la URL (ej. `042248efc2f302d3014e1d1ebaf9087d`).

### 3. Archivo `.env`
Crea un archivo llamado `.env` en la carpeta donde vayas a ejecutar el programa, o añade estas variables a tu consola:

```env
SYNCENV_GITHUB_TOKEN="ghp_TU_TOKEN_SECRETO"
SYNCENV_GITHUB_GIST_ID="TU_GIST_ID"
```
*¡DSyncEnv leerá automáticamente este archivo `.env`!*

---

## 🚀 Guía de Uso

### 1. Inicializar el Entorno
```bash
./syncenv init
```
Esto creará un archivo local `.syncenv.json` en tu carpeta. Aquí es donde le dices al programa qué archivos (dotfiles) y variables quieres rastrear. Ejemplo:
```json
{
  "env_vars": ["MI_API_KEY", "DB_PASSWORD"],
  "dotfiles": [".bash_aliases", "config/settings.yaml"]
}
```

### 2. Subir y Cifrar (PC 1)
Una vez configurado tu `.syncenv.json`, ejecuta:
```bash
./syncenv push
```
Se te pedirá de forma segura que inventes una **Master Passphrase**. El programa recogerá tus dotfiles y variables, las comprimirá, las encriptará con tu contraseña maestra y las subirá a tu GitHub Gist.

### 3. Descargar y Sincronizar (PC 2)
Ve a tu otro ordenador, descarga DSyncEnv y pon tu archivo `.env`. Luego comprueba si hay cambios y sincroniza:
```bash
./syncenv diff  # Te dice qué variables/dotfiles hay en la nube que no tienes localmente
./syncenv pull
```
Introduce **la misma contraseña maestra**. DSyncEnv descargará el bloque de la nube, lo desencriptará en memoria y actualizará o creará los dotfiles en tu disco.

### 4. Inyectar variables (Eval)
DSyncEnv no guarda las variables de entorno en archivos de texto plano para mantener la seguridad. Para usarlas en tu terminal actual, haz lo siguiente dependiendo de tu shell:

**Para Bash/Zsh:**
```bash
eval $(./syncenv eval bash)
```

**Para Fish:**
```bash
eval (./syncenv eval fish)
```
*(Al poner la contraseña, el programa inyectará todas las variables secretas directamente en la memoria de tu terminal, listas para ser usadas).*

---

## 🏗️ Construcción

Si deseas compilar el binario tú mismo:
```bash
CGO_ENABLED=0 go build -a -ldflags '-extldflags "-static"' -o syncenv ./cmd/syncenv
```
