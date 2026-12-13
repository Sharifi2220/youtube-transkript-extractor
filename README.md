# TranscriptFlow — public development preview

**v0.2.0-dev — experimental source preview, not a production release.** Windows setup script included; no built, signed or Windows-tested Setup.exe. The web preview supports local text/subtitle import and a demo; pasted YouTube links are validated but not fetched by the web preview.

[Prime Discovery Lab — separate experimental research](https://github.com/Sharifi2220/youtube-transkript-extractor/tree/research/prime-discovery-lab/research/prime-discovery-lab) · [Earlier stable-source line](https://github.com/Sharifi2220/youtube-transkript-extractor/tree/main)

Part of the proposed Grätzl Smart Tools family alongside ErbFlow (inheritance simulator, still in review). No hosted transcription service or ErbFlow public release is claimed.

# TranscriptFlow — v0.2.0-dev (private design candidate)

Working name, not a cleared trademark. Based on the archived v0.1.7-dev test candidate; no changes to the installed or released version. Design reference: ErbFlow WORK 0.15 (13 December 2026), Sand & Graphite, simple guided flow, readable controls and discreet Grätzl Smart Tools branding. Original new icon, SVG/PNG/ICO, no bundled third-party font.

## Try it
- Windows: extract the ZIP, double-click `SETUP_WINDOWS.cmd` (Python/Tk and pinned dependencies required). See WINDOWS_SETUP.md. Compiled Setup.exe recipe only; not built or signed.
- Browser: open `TranscriptFlow_WEB_WORK.html`. Four UI languages (DE/EN/FA/AR), responsive layout, local text/subtitle import and demo, copy/export, size control. No server, no account, no online caption retrieval. The link field validates a single YouTube video and offers a link to YouTube; no pretend transcript. Native file dialog language follows browser/OS. Use own or authorized files.
- Desktop: keeps previous caption and optional local Whisper core, new theme, simplified main workflow, advanced controls folded away. Desktop interface German; Tk can display RTL incorrectly even when copied text is preserved. Browser prototype handles mixed direction better; not a full replacement for desktop yet.

See QA_V020.md for limits and test results. Older QA and code are historical only. Existing requirements pin unchanged. No public deployment or repository release.

---

# YouTube Transkript Extractor — v0.1.7-dev (test candidate)

**Unveröffentlichter Teststand vom 13.12.2026.** Der bisherige veröffentlichte Stand bleibt unverändert. Dieses Paket wurde aus dem aktuellen Drive-UX-Testarchiv v0.1.6 entwickelt; der öffentliche GitHub-Hauptzweig wurde nicht überschrieben.

## Neu in v0.1.7-dev
- Windows-orientierte Clipboard-Bindings mit eigenem Bindtag, Unicode-Auswahl, Ersatz markierter Links, Rechtsklick und sichtbarem Paste-Knopf. Windows-VK-Fallback für nichtlateinische Tastaturlayouts, AltGr wird nicht absichtlich abgefangen.
- Lokale Untertitel: UTF-8/16/32 sowie explizite Auswahl verbreiteter Legacy-Codierungen; keine Einschränkung auf Deutsch/Englisch bei verfügbaren YouTube-Spuren. Oberfläche weiterhin Deutsch; visuelle RTL-Darstellung und echte Windows-Eingabe offen.
- Versionsgetrennte Installation pro Windows-Benutzer mit `SETUP_WINDOWS.cmd`, Desktop-/Startmenü-Verknüpfungen, optionalen interaktiven Python-/Deno-Installationswegen. Siehe [WINDOWS_SETUP.md](WINDOWS_SETUP.md). Keine bestehende Installation wird ersetzt. Kein fertig kompiliertes oder signiertes Setup.exe; Entwicklerrezept in `installer/`.
- Offline-Tests: siehe `QA_V017.md` und `TEST_RESULTS.txt`. Kein YouTube-Livetest, keine Windows-Abnahme, kein echtes ASR/Modelltest. Die bestehende yt-dlp-Pin bleibt bewusst erhalten, weil kein Live-Installationsvergleich möglich war.

Start: ZIP vollständig entpacken und `SETUP_WINDOWS.cmd` doppelklicken. Alternative: vorhandenes Python 3.11+ mit Tk nutzen und `INSTALL_WINDOWS.bat` / `START_WINDOWS.bat` im entpackten Ordner ausführen.

---

## Historische Dokumentation des v0.1.6-dev Testpakets (nicht aktueller Teststatus)
### YouTube Transkript Extractor v0.1.6-dev

**Open-Source-Vorabversion v0.1.5-dev · Windows-first · lokal · kein Abo / keine Registrierung**

Ein kleines Desktop-Programm, das vorhandene YouTube-Untertitel abruft, anzeigt, kopiert und als **TXT, SRT oder VTT** speichert. Als **separate optionale Funktion** lassen sich bereits rechtmäßig vorhandene lokale Audio-/Videodateien mit einer eigenen Whisper-Installation transkribieren. Die Verarbeitung läuft auf deinem PC – es gibt keinen Projekt-Cloudserver.

**English:** A small, local-first Windows desktop app for retrieving available YouTube captions, copying text and exporting TXT/SRT/VTT. Optional, user-selected local audio/video transcription using an existing OpenAI Whisper installation (CPU or GPU). No bundled AI model, account, subscription or cloud service.

## Schnellstart auf Windows

1. Unter **Code → Download ZIP** den Quellcode herunterladen und entpacken. Python **3.11+** mit `tkinter` muss installiert sein. Das Programm ist derzeit **Quellcode, keine `.exe`**.
2. `INSTALL_WINDOWS.bat` ausführen. Die Datei legt eine lokale `.venv` an und installiert `yt-dlp[default]` aus `requirements.txt` – mit Internetverbindung und nur nach deiner Entscheidung.
3. Für zuverlässigen YouTube-Abruf eine unterstützte JavaScript-Laufzeit bereitstellen, vorzugsweise **Deno** (Versionsempfehlung und aktuelle Installation siehe [yt-dlp EJS](https://github.com/yt-dlp/yt-dlp/wiki/EJS)). `deno.exe` kann neben `app.py` liegen oder Deno ist bereits auf dem Rechner verfügbar. **Deno wird nicht mitgeliefert.**
4. `START_WINDOWS.bat` doppelklicken, einen YouTube-Videolink einfügen und **„Link → Transkript kopieren“** auswählen. Für Sprache/Spurwahl gibt es den manuellen Ablauf. Über **Speichern** TXT/SRT/VTT erzeugen.

Du kannst zu `START_WINDOWS.bat` eine Desktop-Verknüpfung erstellen. Es gibt keinen automatischen Systemstart, keine Adminpflicht und kein automatisches Softwareupdate.

## Lokale Audio-/Videotranskription (optional)

Die Taste **„Lokale Audiodatei → Whisper-Transkript“** verarbeitet **eine ausdrücklich gewählte lokale Datei**. Unterstützt werden WAV, MP3, M4A, MP4, WEBM, FLAC, OGG, OPUS, AAC, WMA, MKV und MOV (Decodierung über eine kompatible `ffmpeg`-Installation).

Benötigt werden ein bereits installiertes **`openai-whisper`**-Paket, PyTorch und ein **bereits gecachtes Modell `base.pt`** in `~/.cache/whisper/base.pt`. Das Programm lädt nicht eigenständig Modelle nach und installiert weder PyTorch noch GPU-Treiber. Mit **„Whisper-Python wählen …“** kann ein separat installierter Python-Interpreter ausgewählt werden, der Whisper/PyTorch bereits besitzt; alternativ ist `YTX_ASR_PYTHON` möglich. CUDA wird verwendet, wenn es verfügbar ist, sonst CPU.

Die Ergebnisse heißen `<Dateiname>.asr.txt`, `.asr.srt`, `.asr.vtt` und `.asr.json` und werden standardmäßig im Ordner `TRANSKRIPTE_TESTAUSGABEN` gespeichert. Bestehende Dateien werden nicht überschrieben; die Quelldatei wird vor und nach dem Lauf über SHA-256 geprüft.

**Wichtig:** Bei YouTube-Videos **ohne zugängliche Untertitel** gibt es keinen automatischen Audio-Download oder YouTube-ASR-Fallback. Die lokale Mediendatei muss separat rechtmäßig vorliegen. Die Spracherkennung kann Wörter, Sprachen und Zeitmarken falsch erkennen.

## Qualität und Datenschutz

- Bevorzugt werden Originaluntertitel, soweit sie über die Metadaten eindeutig erkennbar sind. Automatische Untertitel und maschinelle Übersetzungen werden gekennzeichnet. Keine Zusage für alle Videos oder Sprachen.
- Die TXT-Ausgabe bereinigt überlappende automatisch erzeugte Untertitel konservativ; **TXT ist keine garantiert wortgetreue Abschrift**. SRT/VTT behalten die erkannten Cues und Zeitmarken.
- Der YouTube-Pfad fragt Metadaten und Untertitel ab, **kein Audio/Video**. Dabei findet zwangsläufig eine Verbindung zu YouTube statt. Es werden keine Nutzer-Cookies automatisiert ausgelesen.
- Der optionale lokale Whisper-Pfad wählt Dateien per Dialog, lädt keine Modelle selbst herunter und sendet die Medien nicht an einen eigenen Server.
- Keine Zuordnung zu YouTube oder dessen Eigentümern. Urheberrecht, Berechtigungen und [YouTube-Nutzungsbedingungen](https://www.youtube.com/t/terms) müssen eingehalten werden; die Möglichkeit des Abrufs ist keine Erlaubnis zum Weiterveröffentlichen fremder Texte.

## Entwickler und Tests

```powershell
python -m unittest discover -s tests -v
python -m compileall -q app.py transcript_core.py local_asr.py tests
```

GUI-Smokes (`python gui_smoke_v014.py` und `python gui_smoke_v015.py`) brauchen eine grafische Windows-/Tk-Umgebung. Es gibt keinen automatisierten YouTube-Livezugriff in Tests oder CI. Der GitHub-Workflow führt nur Unit-Tests und Syntaxprüfungen aus.

**Prüfstand vor Veröffentlichung:** 60 lokale Unit-Tests unter Linux bestanden, 30 synthetische GUI-Smokes bestanden. Auf Windows dokumentierte zusätzliche Praxisprüfungen: YouTube-Untertitelabruf für **ein** zugängliches Video, Start über Desktop-Verknüpfung und GPU-Whisper mit einer **synthetischen** WAV-Datei. Unter Windows wurde ein Symlink-Test übersprungen; ein Test mit realem gesprochenem Material und breiter Videoabdeckung bleibt aus. Die frei verfügbare Fassung unterscheidet sich vom ursprünglichen Prüfpaket nur durch Dokumentation und harmlose Texte zum Projektnamen.

## Lizenzen

**Eigener Quellcode: MIT-Lizenz** (siehe `LICENSE`). Fremde Abhängigkeiten werden **nicht** in diesem Repository gebündelt; sie behalten ihre eigenen Lizenzen. Details in `THIRD_PARTY_NOTICES.md`. Bitte keine fremden Videos/Transkripte, Passwörter, privaten Pfade oder große Modelle in Issues/Commits hochladen.

Beiträge und Fehlermeldungen sind willkommen – siehe `CONTRIBUTING.md` und `SECURITY.md`.
