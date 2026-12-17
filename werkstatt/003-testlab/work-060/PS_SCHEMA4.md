# TestLab 0.6.0 WORK – PowerShell-Aufträge (Vertrag für Agenten)

Schema 4 ergänzt die Schemas 1–3. Datei `JOB_<job_id>.json` in den Austauschordner `GRAETZL_TESTLAB_EXCHANGE` legen. Ergebnis: `RESULT_<job_id>.json`, lesbare Ausgabe: `OUTPUT_<job_id>.txt`.

## Auftrag

Pflichtfelder, keine weiteren (außer `session`, wird ignoriert):

| Feld | Inhalt |
|---|---|
| schema_version | 4 |
| project_id | `GRAETZL_TESTLAB` |
| job_id | UUID, Kleinbuchstaben, je Auftrag neu |
| operation | `POWERSHELL` |
| nonce | 64 Hex-Zeichen, Kleinbuchstaben |
| input_sha256 | SHA-256 des nonce-Textes |
| created_at_utc, expires_at_utc | RFC 3339; höchstens 7 Tage Abstand |
| timeout_seconds | 1–3600 |
| script | UTF-8, höchstens 6000 Bytes; ganze Auftragsdatei höchstens 8192 Bytes; Zeilenende LF oder CRLF, kein einzelnes CR, keine unsichtbaren Steuerzeichen |
| administrator | true oder false |
| return_output | true = Ausgabe nach Drive |

Es läuft Windows PowerShell 5.1, ohne Profil, ohne Eingaben (`-NonInteractive`). Keine Befehlsliste, keine Filter; Windows-Rechte und Richtlinien gelten.

## Ausführung

- Häkchen **PowerShell automatisch ausführen**: Aufträge mit `administrator:false` laufen ohne Nachfrage.
- Häkchen **Auch als Administrator automatisch**: Aufträge mit `administrator:true` laufen ohne Nachfrage. Windows fragt einmal je Programmstart (UAC).
- Beide sind nach der Installation aus und bleiben nach einem Neustart gesetzt. »Freigaben widerrufen« entfernt sie.
- Ohne Häkchen: »Auftrag prüfen« zeigt das Skript, ein zweiter Klick fragt Ja (ausführen), Nein (ablehnen), Abbrechen (später).

## Ergebnis

| status | Bedeutung |
|---|---|
| PASSED | Exitcode 0 (kein Beweis, dass die Diagnose stimmt) |
| FAILED | Exitcode ungleich 0, Startfehler oder `INTERRUPTED` |
| TIMEOUT / CANCELLED | Zeitlimit / Stopp |
| REJECTED | am PC abgelehnt oder nicht zugelassen |

`details`: `output_file` (ganze Ausgabe als Text), `output_base64` (höchstens 24000 Bytes, Anfang und Ende), `export_truncated`, `output_bytes`, `output_truncated` (über 1 MiB: Anfang 768 KiB und Ende 256 KiB), `reason`.

**INTERRUPTED:** TestLab oder Windows wurde während des Auftrags beendet. Der Auftrag wird nicht wiederholt; `OUTPUT_…` enthält, was bis dahin ausgegeben war (`output_partial`). Zum Wiederholen neue `job_id` verwenden.

## Installationsdiagnose

`DIAGNOSE_INSTALLATION.ps1` nur lesend: System und Speicherplatz, ausstehender Neustart, installierte Einträge samt Ordner, Programmordner, Dienste und Pfade, Installer-Ereignisse, Abstürze, Installer-Protokolle (MSI »Return value 3«, winget), winget-Liste.

Verwendung: Text der Datei als `script` senden, vorher `$Name = 'Programmname'` (leer = Überblick) und bei Bedarf `$Days` ändern. `administrator:false` genügt meist; `true`, wenn Ordner oder Protokolle fehlen. `timeout_seconds` 300.

Vorgehen, wenn eine Installation scheitert: 1. Diagnose mit dem Programmnamen. 2. Gemeldete Protokolldatei gezielt nachlesen (`Get-Content -Tail 100`). 3. Erst dann reparieren, als eigener Auftrag.
