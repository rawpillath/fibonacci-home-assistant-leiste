HOME ASSISTANT QUICK BAR | 1.5.1 | KLICKSCHUTZ
Windows 10/11, x64 • portable • kein Installer, kein Browser

1. ZIP entpacken und Home-Assistant-Quick-Bar.exe öffnen. Läuft die alte Leiste
   noch, zuerst schließen. Unter demselben Windows-Konto werden ihre
   gespeicherten Zugangsdaten übernommen.
2. Beim ersten Start zuerst die Sprache auswählen. Die Auswahl erscheint
   auf Englisch und wird gespeichert. Dann die Home-Assistant-Adresse
   eintragen. Im Heimnetz
   z. B. http://homeassistant.local:8123. Wenn der Name nicht funktioniert,
   direkt die lokale IP eingeben. Port 8123 wird bei
   alleiniger IP ergänzt. Für einen anderen Port die vollständige URL angeben.
   Kein Port-Forwarding nötig. Externe Adressen benötigen HTTPS.
3. Home Assistant im Browser öffnen: Profil → Sicherheit → Langlebige
   Zugriffstoken → Token erstellen. Den einmalig angezeigten Token direkt
   in der Leiste einfügen, nicht teilen. Die Hilfe steht auch beim Login.
4. Eine Kachel klicken: Grün bedeutet EIN, Dunkelviolett AUS. Die Kachel
   ist der Knopf, kein separater Regler. Für Rollos ziehst du den Füllstand
   auf der Kachel: links/leer = ganz offen, rechts/voll = ganz zu. Erst
   beim Loslassen fährt das Rollo. Geräte ohne Positionsfunktion bieten
   per Klick nur Öffnen oder Schließen, soweit unterstützt.
5. Menü → Geräte sortieren und auswählen: mit ↑ / ↓ oder Ziehen sortieren.
   Beim Ziehen folgt eine halbtransparente Kopie der Zeile dem Mauszeiger.
   „Eingeblendete nach oben“ verschiebt sichtbare Geräte gesammelt nach oben.
   Unter „Farben anpassen“ stellst du die Farben separat ein.
6. Menü → Layout und Breite: Vertikal bleibt Standard. Horizontal,
   Schmaler und Breiter werden je Ausrichtung gespeichert.
7. „Oben fixieren“ hält die Leiste über normalen Fenstern. Verschieben
   bleibt möglich; exklusiver Vollbildmodus kann die Leiste verdecken.
   Eine kleine Raute zeigt an, dass Windows die Fixierung gesetzt hat.
   An der Kopfzeile ziehen, Pfeile oder Mausrad für weitere Geräte.
   „Zurück“ schließt das Untermenü. Das X der Leiste beendet das Programm.

NORMALER BETRIEB
Wenn Home Assistant die Ereignisverbindung annimmt, aktualisiert sich die
Leiste bei Zustandsänderungen direkt. Wenn das nicht geht, fragt sie etwa
alle vier Sekunden nach. Die Menüoption Aktualisieren lädt sofort neu.
Die Demo ist vollständig lokal und schaltet nur Beispielgeräte.
Verfügbare Sprachen: Deutsch, English, Türkçe, العربية, Русский.
Gerätenamen bleiben in der Sprache, in der sie in Home Assistant heißen.

DATENSCHUTZ UND WEITERGABE
Die App hat keine Telemetrie. Sie verbindet sich nur mit der eingegebenen
Home-Assistant-Adresse. HTTP im vertrauenswürdigen Heimnetz ist
unverschlüsselt; sonst HTTPS verwenden.
Token: lokal mit Windows DPAPI verschlüsselt, nie in der EXE. Ein Token
erlaubt Aktionen mit den Rechten des HA-Kontos. Bei Verdacht auf Missbrauch
oder wenn du die App entfernst, den Token in Home Assistant widerrufen.
Einstellungen: %APPDATA%\HomeAssistantLeiste\config.json.

Copyright © 2026 Fibonacci. Frei nutzbar, änderbar und weitergebbar
unter MIT-Lizenz. Die ZIP enthält keine Zugangsdaten. Die EXE ist nicht
digital signiert. Lizenz und Drittanbieterhinweise liegen bei. Quellcode und frühere
Versionen findest du auf der öffentlichen GitHub-Releases-Seite.
Keine offizielle App des Home-Assistant-Projekts.

Klickschutz: Auf derselben Kachel drücken und loslassen. Außerhalb wird
kein Schaltbefehl gesendet. Auch Rollo-Ziehen außerhalb der Kachel beenden
sendet keinen Befehl. Mit --demo startet die App ohne gespeicherten Login.

Version 1.5.4: Der von Home Assistant gemeldete Zustand aktualisiert die
Kachelfarbe automatisch. Rollopfeile fahren bis zur Endlage; derselbe Knopf
stoppt während der Fahrt, sofern unterstützt. Der Schieberegler bleibt.
Die EXE ist nicht digital signiert. Windows-Sicherheitswarnungen nicht umgehen.
