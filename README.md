# Finly

Finly ist eine lokal betriebene Web-App für die monatliche Budgetplanung. Einkommen und monatliche Fixkosten bilden den Betrag, der nach festen Ausgaben übrig bleibt. Für jeden Monat lassen sich daraus Budgets anlegen und einzelne Ausgaben erfassen. Monate werden ausschließlich manuell über die Pfeile gewechselt; es gibt keine automatischen Abbuchungen.

## Start mit Docker Compose

Die Anmeldung läuft ausschließlich über [Pocket ID](https://pocket-id.org). Lege dort zuerst einen eigenen Client für Finly an:

1. Vertraulicher Client (mit Client-Secret), PKCE aktiviert.
2. Callback-URL exakt `http://localhost:8080/auth/callback`, für eine veröffentlichte Instanz `https://<deine-domain>/auth/callback`.
3. Die Benutzergruppen eintragen, die Finly nutzen dürfen. Finly prüft Gruppen nicht selbst; wen Pocket ID durchlässt, der bekommt ein Konto.

Kopiere `.env.example` nach `.env` und trage Issuer-URL, Client-ID, Client-Secret und Callback-URL ein. Ohne diese Werte startet Finly nicht. Lokal ist `COOKIE_SECURE=false` nötig, weil `localhost:8080` ohne TLS läuft.

```sh
docker compose up --build -d
```

Danach ist Finly unter [http://localhost:8080](http://localhost:8080) erreichbar. Docker Compose startet einen Container: den Go-Server, der Oberfläche und API ausliefert und alle Daten in einer SQLite-Datei speichert. Sie liegt im Docker-Volume `finly_data` und bleibt bei `docker compose down` erhalten. Für ein Backup hältst du den Server kurz an und kopierst das ganze Datenverzeichnis, denn neben `finly.db` können noch nicht übernommene Änderungen in `finly.db-wal` stehen:

```sh
docker compose stop server
docker compose cp server:/data ./finly-backup
docker compose start server
```

Vorhandene `data/finly.json`-Dateien werden beim Start nicht eingelesen. Daten werden ausschließlich über **Konto → Daten importieren** aus einem benutzerunabhängigen Finly-JSON-Export übernommen. Im Konto-Menü kannst du auch einen Export für eine inklusive Von-bis-Monatsspanne erstellen.

Unter **Konto** kannst du dein Konto samt zugehörigen Finanzdaten löschen oder einen JSON-Export in ein anderes Finly-Konto importieren. Im Export sind keine Kontodaten enthalten; beim Import werden nur die Monate aus der Datei ersetzt. Die auswählbare Exportspanne umfasst höchstens 240 Monate.

### Lokaler Start mit Go, ohne Docker Compose

Du brauchst nur Go 1.26. Mit einer ausgefüllten `.env` (siehe oben) startest du Finly aus dem Projektverzeichnis:

```sh
go run ./backend/cmd/finly
```

Finly liest `.env` selbst ein; bereits gesetzte Umgebungsvariablen haben Vorrang. Die Datenbank wird beim ersten Start unter `data/finly.db` angelegt. Einen anderen Ort legst du mit `DATABASE_PATH` fest.

### Umstieg von PostgreSQL

Finly liest vorhandene PostgreSQL-Datenbanken nicht mehr ein. Erstelle **vor dem Update** in der alten Version unter **Konto** einen JSON-Export und importiere ihn nach der ersten Anmeldung in der neuen Version. Nicht im Export enthalten sind API-Key, API-Mappings und aktiver Monat; diese richtest du danach neu ein.

### Datenbank neu aufsetzen

**Das löscht alle bisherigen Finly-Daten:**

```sh
docker compose down -v
docker compose up --build -d
```

Beim lokalen Start ohne Docker beendest du Finly und löschst das Verzeichnis `data/`.

### Anmeldung und Sitzung

Bei der ersten Anmeldung legt Finly ein leeres Konto an, benannt nach dem Pocket-ID-Benutzernamen. Die Zuordnung erfolgt über die feste Pocket-ID-Kennung, spätere Umbenennungen sind unproblematisch.

Eine Sitzung gilt 12 Stunden und wird beim Abmelden auf dem Server widerrufen. Die Sitzung bei Pocket ID bleibt bestehen.

## Deployment auf Railway

Railway baut aus dem vorhandenen Dockerfile einen Go-App-Service; ein separater Nginx-Service ist nicht nötig. Die App bindet an Railways `PORT` und prüft über `/health`, ob die Datenbank verfügbar ist. Trage `/health` in den Service-Einstellungen als Healthcheck-Pfad ein.

1. Erstelle in Railway ein Projekt und füge das Repository als App-Service hinzu.
2. Füge dem App-Service ein Volume mit dem Mount-Pfad `/data` hinzu. Ohne Volume gehen die Daten bei jedem Deployment verloren.
3. Setze im App-Service die Variablen `COOKIE_SECURE=true`, `OIDC_ISSUER_URL`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET` und `OIDC_REDIRECT_URI`. Railway bindet Volumes als root ein, der Container läuft aber als Benutzer 1000; setze deshalb zusätzlich `RAILWAY_RUN_UID=0` ([Volumes auf Railway](https://docs.railway.com/volumes)).
4. Deploye den App-Service und erzeuge in dessen Networking-Einstellungen eine öffentliche Domain.

Railway startet den Build automatisch aus dem Dockerfile. Betreibe nur eine Instanz, da die SQLite-Datei zu genau einem Server gehört, und sichere das Volume regelmäßig.

### Veröffentlichung im Internet

Wer sich anmelden darf, legst du in Pocket ID fest. Für eine Veröffentlichung außerhalb von Railway betreibst du Finly hinter einem Reverse Proxy mit gültigem TLS-Zertifikat (zum Beispiel Caddy oder nginx), leitest nur HTTPS an den Server-Container weiter und setzt `COOKIE_SECURE=true` in der Compose-Umgebung (etwa in einer privaten `.env`-Datei). Öffne Port 8080 nicht direkt ins Internet. Sichere die Datenbank regelmäßig.

### API zum Erfassen von Ausgaben

Die API braucht keine Pocket-ID-Anmeldung, aber immer einen API-Key. Unter **Konto → API-Zugriff** kannst du ihn erstellen. Er wird als JWT Bearer-Token genau einmal angezeigt, gilt ein Jahr und kann dort erneuert oder widerrufen werden. Finly speichert nur den Token-Hash. Sende den Token im `Authorization: Bearer <token>`-Header.

Die öffentliche API hat derzeit genau einen Endpunkt:

#### `POST /api/v1/expenses`

Fügt eine Ausgabe hinzu. Der Aufruf muss JSON mit `Content-Type: application/json` senden.

| Feld | Typ | Pflicht | Beschreibung |
| --- | --- | --- | --- |
| `month` | String | Nein | Wird ignoriert. Finly ordnet die Ausgabe immer dem in den Einstellungen gewählten aktiven Monat zu. |
| `name` | String | Ja | Bezeichnung der Ausgabe; darf nicht leer sein. |
| `amount` | String | Ja | Betrag als Text. Der Server entfernt alle Zeichen außer Ziffern und Kommas und verarbeitet das Komma als Dezimaltrennzeichen. |
| `budget_id` | String | Nein | Wird für die Zuordnung per API-Mapping nicht verwendet. |
| `date` | String | Nein | Ausgabedatum im Format `YYYY-MM-DD`. Ohne Angabe verwendet Finly das aktuelle Serverdatum. |
| `category` | String | Nein | Wird für die Zuordnung per API-Mapping nicht verwendet. Ohne passendes Mapping wird die Ausgabe ohne Kategorie gespeichert. |

Beispiel für eine API-Ausgabe (wird nur mit passendem Mapping kategorisiert):

```sh
curl -X POST http://localhost:8080/api/v1/expenses \
  -H "Authorization: Bearer $FINLY_API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Edeka","amount":"12,50"}'
```

Zusätzliche Zeichen im Betragstext werden serverseitig ignoriert. So wird zum Beispiel `"amount":"2,49B B-y"` als `2,49` verarbeitet.

Um API-Ausgaben einer Kategorie zuzuordnen, lege dafür ein passendes API-Mapping an. Der aktive Monat wird unter **Einstellungen → Aktiver Monat** festgelegt.

Unter **Einstellungen → API-Mapping** kannst du pro Kategorie ein Regex-Muster hinterlegen. Das Muster wird ohne Beachtung der Groß- und Kleinschreibung auf den vollständigen Ausgabennamen angewendet und muss nicht den gesamten Namen umfassen. `CITTI` ordnet also zum Beispiel `Citti Markt` der gewählten Kategorie zu. Gibt es keinen Treffer oder die Zielkategorie nicht im aktiven Monat, wird die Ausgabe ohne Kategorie gespeichert. `budget_id` und `category` aus dem API-Aufruf werden für die Zuordnung nicht verwendet.

Erfolgreich angelegte Ausgaben liefern HTTP `201 Created` und ein JSON-Objekt mit ID, Monat, Typ und Ausgabe:

```json
{
  "id": "1792841831877942486",
  "month": "2026-10",
  "type": "standard",
  "expense": {
    "id": "1792841831877942486",
    "name": "Mittagessen",
    "amount": 12.5,
    "date": "2026-10-26",
    "category": "Essen"
  }
}
```

Fehlerantworten sind JSON mit einem `error`-Feld:

| HTTP-Status | Bedeutung |
| --- | --- |
| `400 Bad Request` | Ungültiges JSON, fehlende Pflichtfelder oder ungültiges Datum. |
| `401 Unauthorized` | Bearer-Token fehlt, ist ungültig, abgelaufen oder wurde widerrufen. |
| `404 Not Found` | Die angegebene Budget-ID wurde im aktiven Monat nicht gefunden. |
| `500 Internal Server Error` | Finly konnte die Ausgabe nicht speichern. |

Der API-Key kann nur Ausgaben hinzufügen. Es gibt keine API-Endpunkte zum Lesen, Ändern oder Löschen von Daten oder zum Verwalten von Budgets. Die API-Key-Erstellung und der Widerruf sind geschützte Formulare in der Weboberfläche, keine öffentlichen API-Endpunkte. Bei Veröffentlichung verwende für API-Aufrufe ausschließlich HTTPS und halte den Bearer-Token geheim.

Die Anmeldung ersetzt keine TLS-Terminierung, Firewall, sichere Host-Konfiguration oder Backups.

Einkommen, Fixkosten, Kategorien und Ausgaben sind je Monat gespeichert. In den Einstellungen wählst du unter **Darstellung** das Design (hell, dunkel oder wie das Gerät) und die Grundfarbe; beides gilt für das ganze Konto, wird sofort gespeichert und ist nicht Teil des Datenexports. Außerdem lassen sich dort Einkommen, Fixkosten und Kategorien für den ausgewählten Monat ändern. Ausgaben erscheinen in ihrer Kategorie; beim Erfassen kann die Kategorie auch leer bleiben. Der Restbetrag berücksichtigt die Limits von Kategorien mit Obergrenze sowie die Ausgaben in Kategorien ohne Obergrenze und ohne Kategorie. Beim ersten Speichern eines Monats werden Einkommen und Fixkosten aus dem nächstliegenden gespeicherten Monat übernommen. Aktivierst du einen neuen Monat, übernimmt Finly außerdem die Kategorien mit ihren Obergrenzen aus dem bisher aktiven Monat, aber ohne deren Ausgaben. Über **Bearbeiten** in der Übersicht änderst du Bezeichnung, Betrag, Datum und Kategorie einer Ausgabe; das Datum ändert nicht, zu welchem Monat sie zählt.

**Monatsabschluss:** Wechselst du in einen späteren Monat, zeigt Finly zuerst die Bilanz des bisherigen. Dort ordnest du Ausgaben ohne Kategorie zu und entscheidest, ob der Rest in den neuen Monat übertragen, als gespart zurückgelegt oder nicht weiter berücksichtigt wird. Ein Übertrag erscheint getrennt vom Einkommen und zählt zum verfügbaren Geld des neuen Monats. Änderst du einen abgeschlossenen Monat nachträglich, fragt Finly beim nächsten Wechsel erneut; bis dahin gilt der bisherige Betrag. Der Abschluss gehört zu den Monatsdaten und ist im Datenexport enthalten.

**Statistik:** Für die letzten zwölf Monate, ein Jahr oder den gesamten Zeitraum zeigt Finly Einkommen und Ausgaben, den Überschuss und die Kategorien im Zeitverlauf. Für einen einzelnen Monat zeigt es den Verlauf der Ausgaben im Vergleich zum Vormonat und die Budgets. Überträge zählen dort nicht als Einkommen, weil das Geld sonst doppelt vorkäme.

 Liegt der Monat vor allen gespeicherten Monaten, dienen die Werte des ältesten bekannten Monats als Vorlage; für spätere Monate gelten die Werte des letzten bekannten Monats. Bereits gespeicherte Monatswerte bleiben unverändert. Der Go-Dienst speichert den Zustand in einer SQLite-Datei.

## Projektstruktur

- `frontend/` enthält HTML-Templates und statische Styles, die der Go-Server ausliefert.
- `backend/cmd/finly/` ist der Programmeinstieg.
- `backend/` enthält HTTP-Routen, Handler, Authentifizierung, Speicherung und Hilfsfunktionen.
- `backend/domain/` enthält die Datenmodelle.
- `backend/services/` enthält Geschäftsregeln, die von Weboberfläche und API gemeinsam genutzt werden.
