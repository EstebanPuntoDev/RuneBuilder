# RuneBuilder

Aplicación de escritorio nativa y ultraligera para Windows (**Wails v2 + Go + React/TypeScript + WebView2**) diseñada para crear y gestionar sin límite tus propias **Páginas de Runas, Hechizos de Invocador y Conjuntos de Objetos (Item Sets)** de League of Legends sin gastar Esencias Azules y con **cero impacto en el rendimiento durante la partida**.

## Características principales

- **Runas ilimitadas a mano:** Editor visual con Rama Principal, Rama Secundaria (lógica FIFO auténtica del cliente), 3 Fragmentos de Estadísticas (*Stat Shards*), etiquetas de *matchup* y notas.
- **Hechizos de Invocador (D/F) opcionales:** Respeta tu tecla preferida para Destello y los aplica automáticamente en *Champ Select*.
- **Conjuntos de Objetos (Item Sets) vinculables:** Editor manual por bloques (*Inicio, Núcleo, Situacionales* y bloques propios) con catálogo de Grieta del Invocador y ARAM, sincronizados directamente en tu cliente de LoL sin tocar tus otros sets.
- **Detección en vivo en Champ Select:** Conexión por WebSocket WAMP local de la LCU (0% *polling*), salto automático al campeón seleccionado, importación en 1 clic y auto-importación opcional de tu página marcada como `★ Principal`.
- **Página editable dedicada en LoL:** Reutiliza siempre una página gestionada (`RuneBuilder: ...`) sin sobrescribir tus otras páginas editables ni tocar las predefinidas de Riot.
- **Cero lag en partida:** Ejecutable único (~12 MB), sin Electron ni Overwolf, sin *overlays* DirectX, caché local por parche (`%AppData%\RuneBuilder\`), **Modo Dormido automático** en partida y **Bandeja del sistema (*System Tray*)**.
- **Idiomas:** Español (`es_ES`) e Inglés (`en_US`) tanto en interfaz como en datos oficiales de Riot.

## Ejecutar

Ejecutable listo para usar:

```text
build\bin\RuneBuilder.exe
```

## Desarrollo

Requisitos: Go, Node.js y Wails v2 CLI (`wails`).

```powershell
# Modo desarrollo con hot-reload
wails dev

# Compilar ejecutable de producción
wails build -clean
```
