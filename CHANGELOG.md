# Changelog / Änderungen

## 1.5.4

- Device sorting has its own clearly named menu entry, Up/Down buttons and a translucent drag preview.
- Added a persistent color palette for device tiles, shutter fill, text, menus, background, and accents. Restore defaults at any time.

## 1.5.3 (Test)

- Separate up and down buttons for full shutter travel. Press the same button again to stop when supported. The original drag control and confirmed light-status synchronization are preserved.

## 1.5.2 (Test)

- EN: A slow command response no longer prevents a confirmed bulb state from reaching the tile. The Windows bar combines live Home Assistant updates with a short, read-only follow-up after a click and automatic background reconciliation.
- DE: Tastenfarbe folgt dem von Home Assistant gemeldeten Zustand. Die App liest nach dem Klick direkt nach und gleicht sich auch im Hintergrund ab. Schaltbefehle werden nicht wiederholt.

## 1.5.1

- Lights and switches only activate after pressing and releasing on the same tile. Moving away, scrolling, losing focus or changing the tile cancels the click.
- Cover positions are only sent when the drag ends inside the tile.
- Run with `--demo` for example devices without loading or storing a Home Assistant login.
- Added regression tests for cancelled clicks, changing targets, and duplicate releases.

## 1.5.0

- English: Window-cover tiles, drag-to-position controls and a new Fi application icon. The project is now called Home Assistant Quick Bar.
- Deutsch: Rollo-Kacheln mit Positionssteuerung per Ziehen und neues Fi-App-Symbol. Der neue App-Name ist Home Assistant Quick Bar.

## 1.4.0
- Einstellbare Breite und horizontale Ansicht. Die bisherige vertikale Größe bleibt Standard.
 
## 1.3.1
- Geräte durch Ziehen sortieren; eingeblendete Geräte lassen sich gesammelt nach oben verschieben.
 
## 1.3.0
- Erster Start auf Englisch mit Sprachauswahl vor dem Login. Die gewählte Sprache bleibt gespeichert.
 
## 1.2.2
- „Oben fixieren“ überprüft den tatsächlichen Windows-Fensterstatus. Eine Raute zeigt die aktive Fixierung an.

## 1.2.1
- Untermenüs haben eine klar beschriftete Schaltfläche „Zurück“.
- Das Menü bleibt beim Wechsel zwischen Durchsichtig und Deckend offen.
- Sichtbare Geräte lassen sich sortieren; die Reihenfolge bleibt gespeichert.

## 1.2
- Kompakte Farbtasten, auswählbare Geräte und fünf Sprachen.
- Schnellere Zustandsaktualisierung und überarbeiteter Login mit Hilfe.
