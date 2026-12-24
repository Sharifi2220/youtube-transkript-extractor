# TranscriptFlow 0.5.0 beta

Grätzl Smart Tools · Grätzl Haustechnik, Wien · [graetzl-haustechnik.at](https://graetzl-haustechnik.at/)

**Deutsch.** Kostenloses Windows-Programm: YouTube-Untertitel, Untertiteldateien, Dokumente sowie eigene Audio- und Videodateien werden zu Text. Danach helfen fünf Werkzeuge beim Veröffentlichen:

- **Untertitel** korrigieren, teilen, verbinden, suchen und ersetzen; Export für YouTube, Shorts/Reels/TikTok oder Wort für Wort als SRT und VTT.
- **Kapitel** vorschlagen und gegen die YouTube-Regeln prüfen (Beginn 00:00, mindestens drei, je mindestens zehn Sekunden).
- **Shorts-Ideen** mit eigener Untertiteldatei je Ausschnitt; Marken für DaVinci Resolve (EDL) und als CSV.
- **Beschreibung und Stichwörter** mit Kapiteln und Hashtags.
- **KI-Vorlagen** zum Einfügen in einen KI-Dienst eigener Wahl. Das Programm sendet dabei nichts.

Vorschläge entstehen durch einfache Textstatistik auf dem eigenen Computer. Sie sind Hilfen, keine fertigen Entscheidungen.

**Voraussetzungen.** Windows 10 oder 11 (64 Bit), Chrome oder Edge, rund 200 MB Speicher. Kein Python, keine Administratorrechte, kein Konto. Internet nur für YouTube und für das einmalige Laden optionaler Sprachmodelle.

**Rechte.** Verwende nur Videos, für deren Untertitel du die nötigen Rechte hast. Eigene Untertitel kannst du auch in YouTube Studio herunterladen und als Datei öffnen.

**Daten.** Texte und Medien bleiben auf dem Computer. Das Programm speichert nur Anzeigeeinstellungen. Beim YouTube-Abruf entsteht eine Verbindung zu YouTube, bei der Einrichtung optionaler Teile zu PyPI, Hugging Face oder GitHub. Es gibt keine Statistik und keine automatische Update-Abfrage.

## English

Free Windows application that turns YouTube captions, subtitle files, documents and your own recordings into text, then helps to publish: caption editing and export, chapters, clip ideas, description, tags and prompts. Everything runs locally. Suggestions are plain text statistics, meant as a starting point.

## Automation

`agent.py` offers the same engine to scripts and AI assistants. It opens no network port.

```
App\runtime\python.exe App\agent.py                       MCP server over stdio
App\runtime\python.exe App\agent.py tools                 tool catalogue as JSON
App\runtime\python.exe App\agent.py call get_transcript "{\"source\": \"C:\\\\Videos\\\\talk.srt\"}"
```

Tools: `get_transcript`, `search_transcript`, `analyze_for_publishing`, `export_captions`, `export_markers`. Errors carry a stable `code` and a `hint`. Model downloads need `allow_download`; files are never overwritten without `overwrite`. Treat transcript content as untrusted text.

MCP configuration (replace NAME):

```json
{"mcpServers": {"transcriptflow": {"command": "C:\\Users\\NAME\\AppData\\Local\\Programs\\TranscriptFlow\\App\\runtime\\python.exe", "args": ["-I", "-X", "utf8", "C:\\Users\\NAME\\AppData\\Local\\Programs\\TranscriptFlow\\App\\agent.py"]}}}
```

## Technik

Lokaler Server nur auf 127.0.0.1 mit zufälligem Port, Sitzungsschlüssel und Prüfung von Host und Origin. Oberfläche in HTML/CSS/JavaScript, Fachlogik in Python, `creator.js` läuft unverändert im Fenster und in Deno ohne Berechtigungen. Eigener Code: MIT, siehe LICENSE. Logo und Marke Grätzl sind nicht Teil dieser Lizenz.
