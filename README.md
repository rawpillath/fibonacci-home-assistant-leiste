# Fibonacci Home Assistant Leiste

Eine portable Windows-Leiste für Home Assistant. Sie zeigt ausgewählte Lampen
und Schalter als kompakte Farbtasten. Kein Browser, kein Installer.

## Funktionen

- Verschiebbare Leiste mit einstellbarer Breite. Vertikal ist Standard; horizontal ist optional.
- An- und Ausschalten mit einem Klick. Grün = an, Dunkelviolett = aus.
- Geräte ein- und ausblenden, per Maus sortieren und sichtbare Geräte gesammelt nach oben schieben.
- Fenster auf Wunsch im Vordergrund lassen; Transparenz ohne Menüsprung umschalten.
- Live-Status über Home-Assistant-WebSocket, mit REST-Abfrage etwa alle vier
  Sekunden als Rückfall.
- Lokaler Demo-Modus, Token-Hilfe und Oberfläche in Deutsch, Englisch, Türkisch,
  Arabisch und Russisch.

## Start

1. Die Windows-ZIP unter **Releases** herunterladen und entpacken.
2. **Home-Assistant-Leiste.exe** öffnen. Windows 10/11 x64 erforderlich.
3. Beim ersten Start die Sprache auswählen. Danach Demo ausprobieren oder die eigene Home-Assistant-Adresse eingeben.
   Falls `homeassistant.local` nicht funktioniert, die lokale IP verwenden.
   Ein Token lässt sich in Home Assistant unter **Profil → Sicherheit →
   Langlebige Zugriffstoken** erstellen.
4. Über **Menü ≡ → Sichtbare Geräte** auswählen, was auf der Leiste steht.
   Ziehe Geräte an die gewünschte Position. „Eingeblendete nach oben“ sortiert sichtbare Geräte gesammelt nach oben.

Ein vorhandener Login der Vorversion bleibt im gleichen Windows-Konto nutzbar.
Die EXE ist nicht digital signiert. Verteile keine Datei mit deinen Einstellungen
und teile den Token nicht.

## Datenschutz

Keine Telemetrie. REST und WebSocket verbinden sich nur mit der vom Nutzer
eingegebenen Home-Assistant-Instanz. Weiterleitungen werden nicht verfolgt.
Der Zugriffstoken wird lokal für das Windows-Konto mit DPAPI verschlüsselt.
Die Konfiguration ist nicht Teil dieses Repositories oder der Release-Datei.
HTTP ist für vertrauenswürdige lokale Netze gedacht; externe Adressen brauchen HTTPS.

## Bauen und testen

Go 1.25+ (aktuelle Patchversion empfohlen). Der Quellcode liegt hier im Repository.
Das Quellcode-ZIP unter Releases enthält zusätzlich die WebSocket-Abhängigkeit
für einen Build ohne Modul-Download.

```sh
go test -mod=mod ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -mod=mod -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o Home-Assistant-Leiste.exe .
```

Unter Windows die Variablen entsprechend setzen oder auf Windows x64 ohne
GOOS/GOARCH bauen. Die automatisierten Tests verwenden eine simulierte API.
Geräte anderer Home-Assistant-Typen als `light.*` und `switch.*` werden nicht angezeigt.

## Lizenz

Copyright © 2026 Fibonacci. Frei nutzbar, änderbar und weitergebbar unter der
[MIT-Lizenz](LICENSE). Hinweise zu Drittcode liegen ebenfalls bei. Nicht mit
Home Assistant oder der Open Home Foundation verbunden.
