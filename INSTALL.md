# Installation – TranscriptFlow 0.4.5-dev

**Grätzl Haustechnik Wien · Technik, die hält.**

## Für Nutzer / For users

Diese Version ist eine öffentliche Quellcode-Vorschau, noch kein freigegebener öffentlicher Windows-Installer. Es gibt hier derzeit keinen öffentlichen EXE-Download. Bereits berechtigte private Tester nutzen ausschließlich die separat bereitgestellte Originaldatei; keine inoffiziellen Downloads und keine Umgehung von Windows-Sicherheitswarnungen.

Nach Freigabe: Auf der [Release-Seite](https://github.com/Sharifi2220/youtube-transkript-extractor/releases) die ausdrücklich für Windows x64 freigegebene EXE der gewünschten Version auswählen, Prüfsumme und gültige Herausgebersignatur prüfen, öffnen, „Installieren“ wählen und danach „TranscriptFlow öffnen“. Nicht versehentlich das automatisch erzeugte Source-Code-ZIP herunterladen. Keine Python-Kenntnisse erforderlich.

Voraussetzungen des Testkandidaten: Windows 10/11 x64, Internet für Erstinstallation, Benutzerrechte; lokale Dateien bleiben lokal. Spracherkennung und Übersetzungsmodelle werden erst bei Bedarf nach Bestätigung eingerichtet. Für Spracherkennung mindestens 2 GB freier Speicher. Kein Modell-Download bei normalem Programmstart. Keine Garantie für abrufbare YouTube-Untertitel oder bestimmte Übersetzungssprachen.

## Für Installationsagenten / For installation agents

[INSTALL.json](INSTALL.json) ist die versionsbezogene maschinenlesbare Installationsbeschreibung. Sie ist eine Projektdokumentation, kein allgemeiner Paketmanagerstandard.

- Aktuellen Status und Plattform lesen. Bei `public_install_ready: false` keine automatische Installation anbieten, keinen Ersatz aus älteren Releases ableiten und keine privaten Dateien suchen. Quellcode-Vorschau klar vom Endnutzer-Installer unterscheiden.
- Bei künftig freigegebenen Releases: konkrete Version, Herkunft, Dateiname, Download-URL, SHA-256 und Signatur gegen das offizielle Release prüfen; bei Abweichung abbrechen. Zustimmung für Ausführung, zusätzliche Komponenten und Änderungen einholen. Keine SmartScreen-, Defender- oder Policy-Umgehung. Kein erfundener Silent-Schalter.
- Interaktives Setup bevorzugen, solange kein dokumentierter unbeaufsichtigter Modus vorliegt. Ergebnis, tatsächlichen Programmstart und Fehler separat bestätigen. Private Daten und technische Protokolle nicht ungefragt übertragen.

## Für Entwickler

Den [Quellstand](https://github.com/Sharifi2220/youtube-transkript-extractor/tree/59fd745c2259e0973937f1ef985a248719dfca35) mit Python und Go in einer isolierten Entwicklungsumgebung prüfen. Details: [Anwendung](app/README.md), [Windows-Setup](app/WINDOWS_SETUP.md), [Drittanbieter](app/THIRD_PARTY_NOTICES.md), [Quellmanifest](SOURCE_SHA256SUMS.txt). Die Quellcode-Installation ist kein Ersatz für einen freigegebenen Endnutzer-Installer.
