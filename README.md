# LaufStats

Selbst gehostete Web-App, die meine GPS-Laufdaten sammelt und alle Läufe auf einer Karte zeigt. Die Daten bleiben auf meinem eigenen Server statt in einer Fitness-Cloud.

![LaufStats auf Breitbild-Monitor, iPad und Handy](docs/geraete.jpg)

<details><summary>Großes Bild im Breitformat</summary>

![Karte im Breitformat](docs/breitbild.jpg)

</details>

*Bilder mit erfundenen Beispieldaten (zwei Runden um das Tempelhofer Feld), nicht mit meinen echten Läufen.*

## Wie es funktioniert

```
Handy (GPSLogger-App) ──GET /log?lat=..&lon=..──▶ Go-Backend ──▶ MariaDB/MySQL (track_points)
CSV-Datei  ───────────POST /api/upload─────────▶      │
Browser (Leaflet-Karte) ◀──GET /api/runs (JSON)───────┘
```

- **Backend (Go, `backend/main.go`)**: drei Endpunkte und ein Dateiserver für das Frontend.
  - `GET /log`: Live-Tracking, das Handy schickt alle paar Sekunden einen Punkt.
  - `POST /api/upload`: CSV-Import (`lat,lon,alt,speed,accuracy,time`) in einer Transaktion.
  - `GET /api/runs`: fasst die Punkte zu Läufen zusammen und liefert sie als JSON.
- **Läufe erkennen**: Liegen mehr als 5 Minuten zwischen zwei Punkten, beginnt ein neuer Lauf. GPS-Sprünge (über 500 m/s) und Rauschen (unter 3 m) werden herausgefiltert. Distanzen berechnet die Haversine-Formel.
- **Frontend**: eine HTML-Seite mit [Leaflet](https://leafletjs.com/) und OpenStreetMap. Läufe der letzten 48 Stunden werden hervorgehoben.
- **Geschichte**: Zuerst gab es ein PHP-Backend und ein Python-Importskript. Beides habe ich durch das Go-Backend ersetzt.

## Lokal ausprobieren

Voraussetzung: Docker mit Compose.

```bash
docker compose up -d --build
curl -F file=@beispiel/beispiel_laeufe.csv http://localhost:8081/api/upload
```

Danach http://localhost:8081 öffnen. Alternativ die CSV über das Upload-Feld unten links hochladen.

Ohne Docker: MySQL/MariaDB mit `scripts/db_init.sql` anlegen, `LAUFSTATS_DSN` setzen und `scripts/start.sh` ausführen.

## Bekannte Grenzen / nächste Schritte

- `/log` und `/api/upload` haben keine Anmeldung. Auf meinem Server sind sie nur im Heimnetz bzw. per VPN erreichbar.
- Die Tabelle `runs` ist angelegt, wird aber noch nicht gefüllt. Läufe werden bei jeder Anfrage neu berechnet.
- Geplant: Statistiken pro Lauf (Distanz, Pace, Höhenmeter).

## Tech-Stack

Go · MariaDB/MySQL · JavaScript · Leaflet · Docker
