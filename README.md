# Home Assistant Quick Bar

<img src="Fibonacci-Fi-Logo.png" alt="Fi app icon" width="64">

![Demo preview of the vertical and horizontal Quick Bar layouts / Demo-Vorschau beider Ansichten](fibonacci-preview.png)

## English

A portable desktop strip for **Windows 10/11 x64** to control your Home Assistant lights, switches, and window covers. No browser or installer required.

- A movable, translucent window. Vertical by default; horizontal and adjustable width are optional.
- Open **Choose & sort devices** to reorder with arrows or drag a translucent row preview. Move all visible devices to the top in one click.
- Click to toggle lights and switches. Green is on by default. The color follows the state reported by Home Assistant, with a read-only check after switching and automatic background updates.
- Drag a cover tile left or right, then release to move it. Empty is fully open; filled is fully closed. Intermediate positions require position support in Home Assistant. Use ↑ or ↓ for full travel and press the same button to stop if supported.
- **Customize colors** for on/off tiles, shutters, background, menus, text and accents. Reset colors without resetting your layout.
- Choose your language at first launch: English, German, Turkish, Arabic or Russian.

### Is this the right Windows widget for you?

- **What it does:** Home Assistant Quick Bar is a free, MIT-licensed desktop widget and always-on-top control bar for Windows 10/11 x64. Keep selected lights, switches, and blinds within reach while working in other apps.
- **What you need:** An existing, reachable Home Assistant instance and a long-lived access token. The included demo works without either.
- **What it does not do:** It is not a full Home Assistant dashboard, a HACS add-on, or a Windows sensor companion. It does not show cameras, run automations itself, or offer macOS/Linux builds. Partial blind positions require hardware support exposed by Home Assistant.
- **Download:** [Latest Windows x64 download and source code](https://github.com/rawpillath/fibonacci-home-assistant-leiste/releases/latest).

### Get started

1. Download the **Windows ZIP** from [Releases](https://github.com/rawpillath/fibonacci-home-assistant-leiste/releases/latest), extract it and open `Home-Assistant-Quick-Bar.exe`. The executable is unsigned. Windows may show a SmartScreen warning; do not bypass it.
2. Try **Demo** or enter your Home Assistant address. If `homeassistant.local` doesn’t work, use the local IP address.
3. In Home Assistant, go to **Profile → Security → Long-lived access tokens**. Create a token and paste it into the app. It stays encrypted on your Windows account. Don’t share it.

There’s no telemetry. The app connects only to the Home Assistant address you enter. External addresses require HTTPS.

---

## Deutsch

Eine portable Desktop-Leiste für **Windows 10/11 x64**, mit der du Lampen, Schalter und Rollos in Home Assistant bedienst. Kein Browser und keine Installation nötig.

- Verschiebbares, transparentes Fenster. Vertikal ist Standard; horizontal und eine andere Breite sind wählbar.
- **Geräte sortieren und auswählen**: mit ↑ / ↓ sortieren oder Zeilen mit halbtransparenter Vorschau ziehen. Alle eingeblendeten Geräte lassen sich gesammelt nach oben verschieben.
- Lampen und Schalter per Klick bedienen. Grün heißt standardmäßig an. Die Farbe folgt dem gemeldeten Zustand; die App fragt nach dem Schalten nach und gleicht sich automatisch ab.
- Rollo-Kachel nach links oder rechts ziehen und loslassen. Leer heißt ganz offen, voll heißt ganz zu. Zwischenpositionen setzen Positionsunterstützung in Home Assistant voraus. Mit ↑ / ↓ ganz öffnen oder schließen. Dieselbe Taste stoppt die Fahrt, sofern das Gerät Stopp unterstützt.
- Unter **Farben anpassen** lassen sich An/Aus-Kacheln, Rollo-Füllung, Hintergrund, Menüs, Text und Akzente einstellen. **Standardfarben** ändert das Layout nicht.
- Beim ersten Start Englisch, Deutsch, Türkisch, Arabisch oder Russisch auswählen.

### Passt dieses Windows-Widget zu deinem Setup?

- **Dafür ist es da:** Eine kostenlose, portable Windows-Desktop-Leiste unter MIT-Lizenz, die auf Wunsch über anderen Fenstern bleibt. Lampen, Schalter und Rollos bleiben griffbereit.
- **Voraussetzungen:** Erreichbares Home Assistant und ein langlebiges Zugriffstoken. Die Demo läuft ohne Verbindung und ohne Token.
- **Grenzen:** Kein vollständiges Dashboard, kein HACS-Add-on und keine Windows-Sensoren für Home Assistant. Unterstützt Windows 10/11 x64; Zwischenpositionen für Rollos hängen vom Gerät ab.
- **Download:** [Aktuelle Windows-Version und Quellcode](https://github.com/rawpillath/fibonacci-home-assistant-leiste/releases/latest).

### So startest du

1. Die **Windows-ZIP** unter [Releases](https://github.com/rawpillath/fibonacci-home-assistant-leiste/releases/latest) herunterladen, entpacken und `Home-Assistant-Quick-Bar.exe` öffnen. Die EXE ist nicht digital signiert. Windows kann eine SmartScreen-Warnung anzeigen; bitte nicht umgehen.
2. **Demo** ausprobieren oder deine Home-Assistant-Adresse eintragen. Falls `homeassistant.local` nicht funktioniert, die lokale IP verwenden.
3. In Home Assistant unter **Profil → Sicherheit → Langlebige Zugriffstoken** einen Token erstellen und in der App einfügen. Er bleibt verschlüsselt in deinem Windows-Konto. Gib ihn nicht weiter.

Keine Telemetrie. Die App verbindet sich nur mit deiner eingegebenen Home-Assistant-Adresse. Für externe Adressen ist HTTPS nötig.

---

### Build / Bauen

Go 1.25 or newer / Go 1.25 oder neuer. The separate source ZIP in Releases includes dependencies for offline builds / Das separate Quellcode-ZIP unter Releases enthält die Abhängigkeit für Offline-Builds.

```sh
go test -mod=mod ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -mod=mod -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o Home-Assistant-Quick-Bar.exe .
```

**License / Lizenz:** [MIT](LICENSE), © 2026 Fibonacci. Not affiliated with Home Assistant / Nicht mit Home Assistant verbunden.
