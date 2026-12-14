# TranscriptFlow 0.4.6-dev – multilingual source preview

**Grätzl Smart Tools · Grätzl Haustechnik, Wien · Technik, die hält.**

[Windows download 0.4.5 (owner-tested)](https://github.com/Sharifi2220/youtube-transkript-extractor/tree/download/transcriptflow-v0.4.5) · [Grätzl Haustechnik](https://graetzl-haustechnik.at/)

## For users / Für Anwender

Free, local-first Windows tool for available authorized YouTube captions, local audio/video transcription, TXT/Markdown/DOCX/PDF text import, optional translation, and export. No project account or subscription. Internet is needed for YouTube and initial dependency/model installation; local files stay on the device. The interface language menu supports Deutsch, English, فارسی, العربية, Türkçe, Español, Français, Italiano, Português, Polski, Українська and हिन्दी. The browser locale is used initially (English fallback); a chosen language is stored locally. The interface language is separate from the source and translation language. Existing texts and selections remain intact. Some uncommon error messages use English fallback; native Windows setup/system buttons follow the existing German/OS-language behavior. The Grätzl brand and format/technology names are retained.

Kostenloses Windows-Werkzeug für verfügbare berechtigte YouTube-Untertitel, lokale Audio-/Videotranskription, Dokumenttext, optionale Übersetzung und Export. Zwölf Oberflächensprachen über ein Menü; Persisch und Arabisch rechts nach links. Keine neuen Sprachmodelle für die Oberfläche. Die Sprachauswahl bleibt lokal gespeichert. Einzelne seltene Fehlermeldungen nutzen englischen Rückfalltext. Der Windows-Setup-Dialog ist weiterhin deutsch; native Systemtasten richten sich nach Windows. Die Version 0.4.6 ist ein neuer Entwicklungs- und Teststand, keine stabile Freigabe. Die auf dem Nutzer-PC erfolgreich erprobte Version 0.4.5 bleibt separat verfügbar.

## For developers / Für Entwickler

The 0.4.6 source builds on the verified 0.4.5 preview. The main HTML/JavaScript controls are localized using `app/locales.json`, `app/i18n.js` and `app/ui_preferences.py`; no new network service or translation package is needed. The Python backend stores only a validated interface-language preference. The app retains the original processing engines, export formats, and installer recovery behavior. Existing embedded application documentation is historical; references to a German-only interface are superseded by this README.

Build: `python builder/build_payload.py`, then `python builder/make_resources.py`, then from `builder/` use Go to build the Windows x64 GUI bootstrapper. From `app/`, run `python -m unittest discover -s tests -v` and `python browser_check.py` (Chromium/Playwright). From `builder/`, run `go test -v ./...`. See [Windows setup](app/WINDOWS_SETUP.md) and [third-party notices](app/THIRD_PARTY_NOTICES.md). The source integrity manifest covers all 49 source/build files; generated payload and installer are not in the source branch.

## Verification and limitations

152 Python tests, 130 Chromium checks and 7 Go tests passed in the development environment. The browser checks used the actual local UI and document import, with external providers, optional models, native sharing and shortcut handling simulated. All 12 language selections preserve existing original/translated text, export selection and target language; layout widths 320, 768 and 1366 pixels checked for each. The 24 payload files matched the built installer. Real Windows acceptance, native OS dialogs, screen-reader use, model/language quality, optional dependency/model licence and security review and signing remain open. The 0.4.6 installer is intended for private Windows testing, not public general-user distribution. No digital signature. Do not bypass security warnings.

Original code MIT; brand and third-party assets retain their own rights/terms. No user media, transcript outputs, credentials, or model weights are included.
