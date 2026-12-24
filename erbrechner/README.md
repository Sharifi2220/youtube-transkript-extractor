# Erbrechner für Österreich

Wer erbt wie viel? Ein paar einfache Fragen, dann zeigt der Erbrechner die Aufteilung als Bild. Auf Deutsch, Englisch und Farsi.

**Online verwenden:** https://graetzl-haustechnik.at/erbrechner/

Kostenlos und Open Source (MIT-Lizenz). Ohne Gewährleistung, Nutzung auf eigene Verantwortung.

## Selbst starten

```
npm install
npm run dev
npm test
```

Node.js 22.18 oder neuer. Alle Angaben bleiben im Browser, es gibt keinen Server und keine Datenspeicherung.

## Aufbau

- `src/engine.ts`: Erbrecht und Rechnung (ABGB, ohne Abhängigkeiten)
- `src/ui.ts`, `src/pictures.ts`: Oberfläche, Familienbaum und Diagramme
- `src/i18n.ts`, `src/people.ts`: Texte in drei Sprachen
- `test/`: Rechentests

Die Schrift Vazirmatn steht unter der SIL Open Font License 1.1. Name und Logo von Grätzl Haustechnik gehören nicht zur MIT-Lizenz.

## English

Free, open-source inheritance calculator for Austrian law. Runs entirely in the browser. MIT licence, no warranty, use on your own responsibility.
