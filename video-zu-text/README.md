# Video zu Text (TranscriptFlow) 0.5.0 beta

Aus Videos und Tonaufnahmen wird Text: Untertitel, Kapitel und Export. Programm für Windows 10 und 11.

**Herunterladen:** https://graetzl-haustechnik.at/werkzeuge/video-zu-text/

Kostenlos und Open Source (MIT-Lizenz). Ohne Gewährleistung, Nutzung auf eigene Verantwortung.

## Aufbau

- `app/`: Programm (Python, HTML, JavaScript), Anleitung in [app/README.md](app/README.md)
- `app/tests/` und `test_*.py`, `test_*.js`: Tests
- `builder/`: Bau des Windows-Installers mit NSIS
- `COMPONENTS.json`: Versionen und Prüfsummen der enthaltenen Bausteine

Tests (Python 3.14, `yt-dlp[default]`, `pypdf` und Deno):

```
cd app && python -m unittest discover -s tests
cd .. && python -m unittest test_work_049 test_translation
node test_creator.js
```

Bausteine anderer Projekte haben eigene Lizenzen: [app/THIRD_PARTY_NOTICES.md](app/THIRD_PARTY_NOTICES.md). Name und Logo von Grätzl Haustechnik gehören nicht zur MIT-Lizenz.

## English

Free, open-source Windows application that turns videos, captions and recordings into text. MIT licence for our own code, no warranty, use on your own responsibility.
