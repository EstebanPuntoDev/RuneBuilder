# RuneBuilder

Aplicación de escritorio nativa y ultraligera para Windows (**Wails v2 + Go + React/TypeScript + WebView2**) diseñada para crear, organizar e importar sin límite tus propias **Páginas de Runas, Hechizos de Invocador, Conjuntos de Objetos (Item Sets) y Guías de Skill-Capped** para League of Legends sin gastar Esencias Azules y con **cero impacto en el rendimiento durante la partida**.

---

## Instalación rápida (Windows 10 / 11 64-bit)

Descarga la última versión desde la sección de Releases:

👉 **[Descargar última versión (Releases)](https://github.com/EstebanPuntoDev/RuneBuilder/releases/latest)**

Tienes dos opciones:

1. **Instalador de Windows (`RuneBuilder-amd64-installer.exe`) — Recomendado**
   - Instala la app, crea accesos directos en el Escritorio y Menú Inicio, incluye desinstalador y verifica/instala Microsoft Edge WebView2 automáticamente si hiciera falta.
2. **Versión portable (`RuneBuilder.exe`)**
   - Un único archivo ejecutable: guárdalo donde quieras y ábrelo directamente sin instalar nada.

> **Aviso de Windows SmartScreen:** al ser un proyecto independiente sin certificado comercial de firma de código, la primera vez Windows puede mostrar *"Windows protegió su PC"*. Pulsa **Más información → Ejecutar de todas formas**.

---

## Características principales

- **Runas ilimitadas:** Editor visual con Rama Principal, Rama Secundaria (lógica FIFO auténtica del cliente), 3 Fragmentos de Estadísticas (*Stat Shards*), etiquetas de *matchup*, notas personales y reordenación por arrastrar y soltar.
- **Hechizos de Invocador (D/F) opcionales:** Respeta tu tecla preferida para Destello y los aplica automáticamente en *Champ Select*.
- **Conjuntos de Objetos (Item Sets) vinculables:** Editor por bloques (*Inicio, Núcleo, Situacionales* y bloques propios) con búsqueda bilingüe (ES/EN), añadir rápido con `Enter`, arrastrar para ordenar bloques/objetos/sets, copiar y pegar bloques o sets completos, y sincronización directa con el cliente de LoL sin tocar tus otros sets.
- **Importación y notas de Skill-Capped:** Importa runas, hechizos y builds de [skill-capped.com](https://www.skill-capped.com/) sin duplicados, y consulta las notas detalladas con iconos y tooltips interactivos de objetos y runas.
- **Overlay rápido de notas en partida (`Ctrl+X`):** Ventana compacta centrada sobre el juego (requiere LoL en modo *Sin bordes*) que recuerda el filtro y pestaña donde lo dejaste.
- **Integración en vivo con LoL (LCU WebSocket):**
  - Salta automáticamente al campeón seleccionado en *Champ Select* y vuelve a mostrar la ventana si estaba oculta tras la partida anterior.
  - Importación en 1 clic o auto-importación al fijar tu página marcada como `★ Principal`.
  - Nombra la página en LoL como **`Campeón - Nombre`** (ej. `Ryze - Recomendada`) reutilizando siempre su hueco editable dedicado sin tocar tus otras páginas ni las predefinidas de Riot.
- **Cero lag en partida:** Ejecutable nativo ligero (~12 MB), sin Electron ni Overwolf, caché local por parche (`%AppData%\RuneBuilder\`), **Modo Dormido automático**, **Bandeja del sistema (*System Tray*)**, instancia única y zoom configurable (`Ctrl +` / `Ctrl −` / `Ctrl 0`).
- **Actualizaciones automáticas:** Al abrir la app, busca nuevas versiones en GitHub Releases, verifica la integridad SHA-256, actualiza el ejecutable automáticamente (sin interrumpir nunca una partida ni Selección de Campeón) y reinicia en la nueva versión.
- **Compartir builds con amigos:** Exporta e importa toda tu biblioteca en un clic desde **Ajustes → Exportar / Importar biblioteca (JSON)**.
- **Idiomas:** Español (`es_ES`) e Inglés (`en_US`) tanto en interfaz como en datos oficiales de Riot.

---

## Publicar una nueva versión (GitHub Actions)

El workflow [.github/workflows/release.yml](.github/workflows/release.yml) compila automáticamente el **instalador NSIS** y el **ejecutable portable** en `windows-latest` y crea la Release en GitHub al subir un tag `vX.Y.Z`:

```powershell
git tag v1.0.0
git push origin v1.0.0
```

También puedes lanzar compilaciones de prueba manualmente desde la pestaña **Actions → Release Windows → Run workflow**.

---

## Desarrollo local

Requisitos: Go (1.26+), Node.js (20+) y Wails v2 CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.2`).

```powershell
# Modo desarrollo con hot-reload
wails dev

# Compilar frontend y ejecutable de producción
npm.cmd --prefix frontend run build
wails build -s -skipbindings

# Compilar también el instalador NSIS (requiere NSIS instalado)
wails build -s -skipbindings -nsis -installscope user
```
