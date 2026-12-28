# Finly Designsystem

Dieses Dokument hält die visuelle Sprache und die UI-Regeln von Finly fest. Es dient als Grundlage, wenn bestehende Ansichten erweitert oder neue Screens gestaltet werden. Die produktive Oberfläche liegt in `frontend/templates/`; die gemeinsamen Styles kommen als `/ui/kit.css` aus [`appkit`](https://github.com/comhendrik/appkit), eigene Ergänzungen stehen in `frontend/static/app.css`.

## Gestaltungsziel

Finly soll private Finanzplanung ruhig, verständlich und überschaubar wirken lassen. Zahlen und nächste Schritte stehen im Vordergrund. Die Oberfläche bleibt freundlich und leicht, ohne Finanzdaten durch Dekoration zu überdecken.

- Helle, neutrale Flächen bilden die ruhige Basis.
- Petrol markiert Navigation, Aktionen, positive Werte und aktive Zustände.
- Informationen sind in klar abgegrenzte Karten und kurze Abschnitte gegliedert.
- Zahlen sind gut scannbar und stehen typografisch stärker da als erklärende Texte.
- Die Sprache der Oberfläche ist knapp, direkt und deutsch.

## Markenbild

Der Schriftzug lautet `finly.` in Kleinbuchstaben. Der Punkt ist petrolfarben. In der Hauptnavigation steht vor dem Wortzeichen ein quadratisches, abgerundetes Petrol-Icon mit Wallet-Symbol. Das Wortzeichen verwendet Manrope in kräftigem Schnitt und mit enger Laufweite.

Für Navigation und Aktionen werden einfache Linienicons im Lucide-Stil verwendet. Icons unterstützen Beschriftungen; sie ersetzen sichtbare Beschriftungen nicht, außer bei platzsparenden Navigationsvarianten. Dekorative Finanzillustrationen bleiben auf hervorgehobene Zusammenfassungen beschränkt.

## Farbpalette

Die Farben sind CSS-Variablen, je einmal für das helle und das dunkle Design. Gemeinsame Farben und Grundfarben stehen in `kit.css` von `appkit`, `--label`, `--faint`, `--danger-wash` und die Diagrammfarben am Anfang von `frontend/static/app.css`. Komponenten verwenden nur diese Variablen, keine festen Farbwerte. Ausnahmen sind Weiß auf gefüllten Farbflächen und Schatten.

| Rolle | Variable | Hell | Dunkel |
| --- | --- | --- | --- |
| Primärer Text | `--ink` | `#202a34` | `#e8edf0` |
| Sekundärer Text, Beschriftungen | `--ink-soft`, `--label` | `#53616a`, `#64717c` | `#c5cfd6`, `#a3b0ba` |
| Hinweise, Metadaten | `--muted`, `--faint` | `#64717c`, `#a0aab1` | `#a3b0ba`, `#8b99a4` |
| Seitenhintergrund | `--canvas` | `#f7f8f8` | `#12181d` |
| Karten und Eingaben | `--surface` | `#ffffff` | `#1b232a` |
| Abgesetzte Flächen, Leisten | `--sunken`, `--track` | `#f5f8f7`, `#edf3f1` | `#232d35`, `#2c3741` |
| Ränder und Trennlinien | `--line` | `#e6ebed` | `#323e48` |
| Fixkosten | `--orange-text`, `--orange-soft` | `#8a5514`, `#fcf3e8` | `#f3c48c`, `#3a2a17` |
| Budgets und Kategorien | `--purple-text`, `--purple-soft` | `#6a54b8`, `#f0edfc` | `#c4b5fd`, `#2b2547` |
| Fehler und Löschen | `--danger-text`, `--danger-soft`, `--danger-fill` | `#9a2e38`, `#fff5f5`, `#b63d49` | `#ffb3b9`, `#36191d`, `#b63d49` |

### Grundfarbe

Nutzer wählen in den Einstellungen Petrol (Standard), Blau, Türkis, Indigo, Violett, Pink, Orange oder Grau. Wo dieses Dokument von Petrol oder Mint spricht, ist die gewählte Grundfarbe gemeint. `--brand` ist der Akzent, `--brand-fill` und `--brand-deep` tragen weißen Text, `--brand-text` und `--brand-strong` stehen auf Flächen, `--brand-soft` und `--brand-line` sind helle Fläche und Rand. Statusfarben hängen nicht von der Grundfarbe ab.

Im hellen Design bleiben Farbflächen überwiegend weiß oder sehr hell. Petrol wird gezielt für den Fokus und die primäre Aktion eingesetzt. Orange und Violett dienen als unterstützende Kategorienfarben und sollen nicht mit Erfolg oder Fehler verwechselt werden. Fehler erhalten eine blassrote Fläche und dunklen Rottext.

## Typografie

Finly nutzt zwei Schriftfamilien:

- **DM Sans** für Fließtext, Navigation, Formulare, Tabellenwerte und Beschriftungen.
- **Manrope** für Wortzeichen, Seitentitel, Kartenüberschriften und wichtige Finanzwerte.

Die Hierarchie entsteht vor allem durch Schriftgewicht, Größe und Farbe. Hilfstexte und Metadaten sind kleiner und gedämpfter; wichtige Summen sind kräftig und kontrastreich. Geldbeträge behalten ihre Währungseinheit, Datumsangaben bleiben knapp. Neue Ansichten sollen sich an den vorhandenen Größen und Gewichten der jeweiligen Komponente orientieren, statt zusätzliche Typografieskalen einzuführen.

## Layout und Abstände

Die Desktop-App verwendet eine weiße, horizontale Navigationsleiste am oberen Rand. Darunter liegt der Hauptinhalt auf einer hellgrauen Leinwand. Der Inhaltsbereich ist zentriert und auf ungefähr `1250px` begrenzt. Seiten beginnen mit einem klaren Titel und ordnen Inhalte in Karten, Raster oder Listen.

- Karten haben weiße Flächen, feine graue Ränder und weiche Ecken.
- Zusammengehörige Informationen stehen innerhalb derselben Karte.
- Zwischen Karten gilt ein gleichmäßiger Abstand; innerhalb von Karten sind Abstände kompakter.
- Listen verwenden feine horizontale Trennlinien statt schwerer Rahmen.
- Formulareingaben und Buttons sind ausreichend hoch, damit sie auch auf Touchgeräten bedienbar bleiben.
- Horizontales Scrollen der gesamten Seite ist zu vermeiden.

Die wichtigsten Seitenmuster sind:

1. **Übersicht:** Kennzahlen, Fixkosten und Ausgaben beziehungsweise Kategorien.
2. **Statistik:** Zeitraumfilter, Kennzahlen und Diagramme. Jedes Diagramm hat eine Tabellenansicht. Einzelne Datenreihen tragen die Grundfarbe; nur mehrere Kategorien nebeneinander verwenden die festen Farben `--chart-1` bis `--chart-6`, deren Reihenfolge für Farbfehlsichtige geprüft ist.
   - **Monatsabschluss:** eine schmale Spalte mit Bilanz, Budgets, offenen Ausgaben und einer Entscheidung.
3. **Einstellungen:** gestapelte Karten für Darstellung, Monat, Einkommen, Fixkosten, Kategorien und API-Mappings.
4. **Konto:** Kontozusammenfassung und eigenständige Karten für Zugang, Schlüssel und Datenverwaltung.
5. **Anmeldung:** zentrierte, schmale Formularfläche ohne die Hauptnavigation.

## Komponenten

### Navigation

Die Navigation nutzt das Finly-Wortzeichen, klar beschriftete Ziele und einen deutlich markierten aktiven Eintrag. Der aktive Eintrag erhält eine helle Mintfläche und petrolfarbenen Text. Der ausgewählte Monat ist in der Leiste sichtbar. Auf kleinen Bildschirmen werden Navigation und Marke platzsparend dargestellt, ohne die Ziele unbedienbar zu machen.

### Kennzahlen und Zusammenfassungen

Kennzahlenkarten kombinieren ein kleines thematisches Icon, eine knappe Beschriftung und einen prominenten Wert. Zusätzliche Erläuterungen bleiben sekundär. Ein besonders wichtiger verfügbarer Betrag kann in einer kontrastreichen Petrolfläche hervorgehoben werden; diese Fläche ist für den zentralen Monatswert reserviert.

### Karten, Listen und Kategorien

Kartenüberschriften stehen links; optionale Summen, Status-Chips oder Aktionen rechts. Listenzeilen richten Namen und Werte sauber aus. Kategorien können mit einem kleinen farbigen Punkt markiert werden. Fortschrittsleisten verwenden eine helle neutrale Basis und einen petrolfarbenen Füllstand.

### Formulare und Aktionen

Primäre Aktionen verwenden einen petrolfarbenen Hintergrund mit weißer Schrift. Sekundäre Aktionen sind zurückhaltend und können als Textbutton oder helle Akzentfläche erscheinen. Eingaben haben einen feinen Rand und abgerundete Ecken. Beim Fokus wird der Rand petrolfarben hervorgehoben; der Fokus muss zusätzlich als sichtbarer Ring erkennbar sein.

Destruktive Aktionen sind eindeutig beschriftet und rot markiert. Sie stehen getrennt von normalen Speichervorgängen. Ein Löschen darf nicht allein durch Farbe kommuniziert werden.

### Zustände und Rückmeldungen

- Aktive Navigation und Auswahl erhalten eine helle Mintfläche.
- Erfolgsmeldungen erscheinen als ruhige, helle Rückmeldung mit erkennbarem Statusicon.
- Fehler erscheinen mit `role="alert"`, blassroter Fläche und verständlichem Text.
- Leere Zustände erklären kurz, was fehlt, und nennen den nächsten sinnvollen Schritt.
- Deaktivierte oder zum Löschen markierte Zeilen müssen visuell von aktiven Einträgen unterscheidbar bleiben.
- Hoverzustände ergänzen den sichtbaren Fokuszustand, ersetzen ihn aber nicht.

## Responsive Verhalten

Die Oberfläche passt sich an schmalere Viewports an. In `app.css` liegen die wesentlichen Umschaltpunkte bei `1050px`, `900px`, `700px`, `600px` und `360px`; einzelne Bereiche haben eigene Breakpoints.

- Breite Kennzahlenraster werden auf kleineren Screens reduziert.
- Mehrspaltige Kartenlayouts werden zu einer Spalte, wenn der Inhalt sonst zu eng wird.
- Die Navigation darf auf kleinen Geräten Icons ohne Text zeigen, solange zugängliche Namen erhalten bleiben.
- Formulare dürfen umbrechen und Buttons bei Bedarf die verfügbare Breite nutzen.
- Kategorie- und Ausgabenlisten bleiben innerhalb des Viewports; lange Namen dürfen den Betrag oder die Aktion nicht verdrängen.
- Auf sehr kleinen Screens wird die Navigation in zwei Reihen angeordnet.

Neue Komponenten sollen anhand des tatsächlichen Platzbedarfs umbrechen und dürfen sich nicht ausschließlich auf einen bestimmten Gerätenamen oder eine feste Bildschirmgröße verlassen.

## Barrierefreiheit

- Jedes Eingabefeld hat ein sichtbares, verknüpftes Label.
- Icon-Buttons erhalten einen zugänglichen Namen, etwa über `aria-label` oder einen sichtbaren Titel.
- Der aktive Navigationspunkt und Umschalter exponieren ihren Zustand semantisch, beispielsweise mit `aria-current` oder `aria-pressed`.
- Text und interaktive Elemente müssen ausreichenden Kontrast behalten.
- Tastaturfokus bleibt sichtbar und folgt der visuellen Reihenfolge.
- Fehlermeldungen werden mit dem betroffenen Feld in Beziehung gesetzt, wo das möglich ist.
- Status und Kategorien werden nie nur über Farbe vermittelt.
- Bei kleinen Touchzielen sind ausreichend große Klickflächen zu verwenden.

## Gestaltungsregeln für neue Ansichten

1. Verwende zuerst die vorhandenen Tokens und Komponenten aus `appkit`, dann die aus `frontend/static/app.css`.
2. Ordne Inhalte nach Aufgaben und Informationshierarchie, nicht nach dekorativer Symmetrie.
3. Zeige die wichtigste Zahl oder nächste Aktion früh und gut lesbar.
4. Verwende Petrol für primäre Aktionen und aktive Zustände; reserviere Rot für Fehler und destruktive Aktionen.
5. Nutze Karten nur, wenn sie Inhalte sinnvoll gruppieren.
6. Halte Beschriftungen kurz und verwende die bestehende deutsche Produktterminologie.
7. Plane Lade-, Leer-, Erfolgs- und Fehlerzustände gemeinsam mit dem Normalzustand.
8. Berücksichtige schmale Viewports, Tastaturbedienung und lange Inhalte bereits beim Layout.

## Referenzen im Repository

- Gemeinsames Design, Navigation und Anmeldung: [`appkit`](https://github.com/comhendrik/appkit)
- Eigene Styles und responsive Regeln: [`frontend/static/app.css`](frontend/static/app.css)
- Seitenrahmen: [`frontend/templates/index.html`](frontend/templates/index.html)
- Übersicht: [`frontend/templates/overview.html`](frontend/templates/overview.html)
- Statistik: [`frontend/templates/analytics.html`](frontend/templates/analytics.html)
- Monatsabschluss: [`frontend/templates/closing.html`](frontend/templates/closing.html)
- Einstellungen: [`frontend/templates/settings.html`](frontend/templates/settings.html)
- Konto: [`frontend/templates/account.html`](frontend/templates/account.html)
- Gemeinsame Bausteine: [`frontend/templates/partials.html`](frontend/templates/partials.html)
- Verhalten der Oberfläche: [`frontend/static/app.js`](frontend/static/app.js)
