# TranscriptFlow 0.4.5-dev

**Public source preview / Öffentliche Quellcode-Vorschau — 14 December 2026. Not a stable release.**

Grätzl Smart Tools — Technik, die hält.

TranscriptFlow is a local-first Windows-oriented application for retrieving available, authorized YouTube captions, transcribing locally selected audio/video, extracting text from documents and optionally translating text. The application does not operate a hosted transcription service.

## Funktionen / Features

- Eine Hauptaktion für YouTube-Untertitel; lokale Untertiteldateien bleiben unabhängig nutzbar.
- Lokale Audio-/Videotranskription mit optionalem Faster-Whisper-Setup nach ausdrücklicher Bestätigung. Das Sprachmodell wird erst bei Bedarf heruntergeladen; keine manuelle Auswahl einer Whisper-Python-Umgebung nötig.
- TXT, Markdown, DOCX-Haupttext und PDF-Textschichten lokal einlesen (keine OCR, keine Layout-Reproduktion).
- Original und optionale Übersetzung getrennt anzeigen, kopieren und gemeinsam exportieren; Sprachverfügbarkeit und Qualität hängen vom Gerät und Modell ab.
- PDF über den Druckdialog, TXT/MD und bei echten Zeitmarken SRT/VTT; grafisches Windows-Setup und Reparatur der Desktop-Verknüpfung.

## Source and build

The versioned [app](app/) and [builder](builder/) directories contain the 45 unchanged source/build files of the development candidate. [SHA-256 source manifest](SOURCE_SHA256SUMS.txt) covers these files. The original candidate documentation in those directories is retained verbatim; references to a private EXE are historical instructions for the separately tested build, **not an EXE offered by this public branch**.

For developers: consult [application notes](app/README.md) and [Windows setup](app/WINDOWS_SETUP.md). From a source checkout, Python is needed for the build scripts. Run `python builder/build_payload.py` and `python builder/make_resources.py` before compiling the Windows GUI bootstrapper in `builder/` with the Go toolchain; use a supported toolchain, review dependencies and signing before distribution. The generated payload/resource files are not tracked here. No compiled installer, model weights, user recordings, private logs, external dependency binaries or credentials are provided.

## Verification and limitations

The candidate's recorded development checks: 149 Python tests, 58 Chromium checks and 7 Go tests passed; the x64 GUI build was reproducible and 21 payload files matched. These are development results, not an independent public Windows acceptance. Provider/model download, translation, clipboard/share and native shell scenarios were partly simulated; PDF extraction used pypdf 5.9.0 in the test environment, not the pinned target 7.3.1. Real Windows install/upgrade/uninstall, shortcuts, model download and inference, language quality, accessibility, dependency/model licensing and security review, and code signing remain open.

Use only media and documents you are authorized to process. Respect provider terms and rate limits. Do not bypass Windows security warnings. This preview is intended for code review and development, not as a recommended general-user installer.

## License and brand

Original project code is provided under the [MIT license](app/LICENSE). Grätzl logos, signet, claim and associated brand assets remain owner-controlled; their inclusion for display in this authorized source preview is not a grant of trademark or asset reuse rights. See [third-party notices](app/THIRD_PARTY_NOTICES.md). Third-party libraries and models remain subject to their own terms. No new license is granted for those components.

The repository's main branch and earlier releases are unchanged.
