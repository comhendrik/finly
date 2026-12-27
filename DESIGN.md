# Finly Designsystem

Dieses Dokument hält die visuelle Sprache und die UI-Regeln von Finly fest. Es dient als Grundlage, wenn bestehende Ansichten erweitert oder neue Screens gestaltet werden. Die produktive Oberfläche liegt in `frontend/templates/`; die Styles stehen in `frontend/static/app.css`.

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

Die CSS-Variablen in `:root` sind die maßgebliche Basis. Bestehende Komponenten verwenden zusätzlich die hier aufgeführten abgestuften Farben.

| Rolle | Wert | Verwendung |
| --- | --- | --- |
| Tinte | `#202a34` (`--ink`) | Primärer Text und Überschriften |
| Gedämpfter Text | `#87929e` (`--muted`) | Hinweise, Metadaten und sekundäre Beschriftungen |
| Petrol | `#14a487` (`--teal`) | Primärer Markenakzent |
| Dunkles Petrol | `#087a66` (`--teal-dark`) | Dunklere Akzent- und Hoverzustände |
| Helles Mint | `#e6f6f2` (`--mint`) | Aktive Navigation und leichte Akzentflächen |
| Leinwand | `#f7f8f8` (`--canvas`) | Seitenhintergrund |
| Trennlinie | `#edf0f2` (`--line`) | Kartenränder und Abschnittstrenner |
| Orange | `#edaa62` (`--orange`) | Fixkosten und ergänzende Finanzmarkierung |
| Violett | `#9983e6` (`--purple`) | Budget- und Kategorieakzent |
| Erfolg | `#52c49b` | Statusanzeigen und bestätigte Zustände |
| Gefahr | `#b63d49` | Löschen und destruktive Aktionen |

Farbflächen bleiben überwiegend weiß oder sehr hell. Petrol wird gezielt für den Fokus und die primäre Aktion eingesetzt. Orange und Violett dienen als unterstützende Kategorienfarben und sollen nicht mit Erfolg oder Fehler verwechselt werden. Fehler erhalten eine blassrote Fläche und dunklen Rottext.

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
2. **Auswertung:** Zeitraumfilter, Summen und kategorisierte Fortschrittsanzeigen.
3. **Einstellungen:** gestapelte Karten für Monat, Einkommen, Fixkosten, Kategorien und API-Mappings.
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

1. Verwende zuerst die vorhandenen Tokens und Komponenten aus `frontend/static/app.css`.
2. Ordne Inhalte nach Aufgaben und Informationshierarchie, nicht nach dekorativer Symmetrie.
3. Zeige die wichtigste Zahl oder nächste Aktion früh und gut lesbar.
4. Verwende Petrol für primäre Aktionen und aktive Zustände; reserviere Rot für Fehler und destruktive Aktionen.
5. Nutze Karten nur, wenn sie Inhalte sinnvoll gruppieren.
6. Halte Beschriftungen kurz und verwende die bestehende deutsche Produktterminologie.
7. Plane Lade-, Leer-, Erfolgs- und Fehlerzustände gemeinsam mit dem Normalzustand.
8. Berücksichtige schmale Viewports, Tastaturbedienung und lange Inhalte bereits beim Layout.

## Referenzen im Repository

- Gemeinsame Styles und responsive Regeln: [`frontend/static/app.css`](frontend/static/app.css)
- Hauptnavigation und Finanzansichten: [`frontend/templates/index.html`](frontend/templates/index.html)
- Anmeldung: [`frontend/templates/login.html`](frontend/templates/login.html)
- Registrierung: [`frontend/templates/signup.html`](frontend/templates/signup.html)
- Konto-Einrichtung: [`frontend/templates/setup.html`](frontend/templates/setup.html)
