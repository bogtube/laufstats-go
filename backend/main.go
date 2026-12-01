package main

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

// Struktur für das Frontend
type Run struct {
	Path   [][2]float64 `json:"path"`
	Recent bool         `json:"recent"`
}

func main() {
	var err error
	// 1. Effizienter MySQL Connection Pool
	// Zugangsdaten kommen aus der Umgebung (siehe docker-compose.yml), nie aus dem Code
	dsn := os.Getenv("LAUFSTATS_DSN")
	if dsn == "" {
		dsn = "laufstats:laufstats@tcp(127.0.0.1:3306)/laufstats?parseTime=true"
	}
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Datenbank-Fehler:", err)
	}
	// Verhindert die "broken pipe" und "connection reset" Fehler
	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	// 2. API Endpunkte
	http.HandleFunc("/api/runs", handleGetRuns)     // Liefert Daten an die Karte
	http.HandleFunc("/api/upload", handleCSVUpload) // Ersetzt import_csv.py
	http.HandleFunc("/log", handleLogPoint)         // Für Live-Tracking per Handy-App

	// 3. Statischen FileServer für das Frontend einrichten (ersetzt den PHP-Server)
	fs := http.FileServer(http.Dir("../frontend"))
	http.Handle("/", fs)

	log.Println("LaufStats Go-Server (API & Frontend) läuft auf Port 8081...")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

// Haversine-Formel (von PHP nach Go umgezogen für viel bessere Performance)
func getDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371000 // in Metern
	rad := math.Pi / 180

	dLat := (lat2 - lat1) * rad
	dLon := (lon2 - lon1) * rad

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*rad)*math.Cos(lat2*rad)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

// Liefert die fertigen Läufe als JSON an das Frontend
func handleGetRuns(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT lat, lon, timestamp FROM track_points WHERE lat != 0 AND lon != 0 ORDER BY timestamp ASC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var runs []Run
	var currentRun [][2]float64
	var lastTime time.Time
	var lastLat, lastLon float64
	twoDaysAgo := time.Now().Add(-48 * time.Hour)

	for rows.Next() {
		var lat, lon float64
		var t time.Time
		if err := rows.Scan(&lat, &lon, &t); err != nil {
			continue
		}

		if !lastTime.IsZero() {
			dist := getDistance(lastLat, lastLon, lat, lon)
			timeDiff := t.Sub(lastTime).Seconds()

			if timeDiff > 300 {
				if len(currentRun) > 1 {
					runs = append(runs, Run{Path: currentRun, Recent: lastTime.After(twoDaysAgo)})
				}
				currentRun = [][2]float64{}
			} else {
				if timeDiff > 0 && (dist/timeDiff) > 500 {
					continue // Unlogische Geschwindigkeit filtern
				}
				if dist < 3 {
					lastTime = t
					continue // Rauschen filtern
				}
			}
		}

		currentRun = append(currentRun, [2]float64{lat, lon})
		lastLat, lastLon = lat, lon
		lastTime = t
	}

	if len(currentRun) > 1 {
		runs = append(runs, Run{Path: currentRun, Recent: lastTime.After(twoDaysAgo)})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(runs)
}

// Direkter CSV Import über Go (Macht das extra Python-Skript überflüssig)
func handleCSVUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Nur POST erlaubt", http.StatusMethodNotAllowed)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Fehler beim Lesen der Datei", http.StatusBadRequest)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	_, _ = reader.Read() // Header überspringen

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Datenbankfehler", http.StatusInternalServerError)
		return
	}

	stmt, err := tx.Prepare("INSERT INTO track_points (lat, lon, alt, speed, accuracy, timestamp) VALUES (?, ?, ?, ?, ?, ?)")
	if err != nil {
		http.Error(w, "Datenbankfehler", http.StatusInternalServerError)
		return
	}
	defer stmt.Close()

	count := 0
	for {
		record, err := reader.Read()
		if err != nil {
			break // EOF oder Fehler
		}
		if len(record) >= 6 {
			lat, _ := strconv.ParseFloat(record[0], 64)
			lon, _ := strconv.ParseFloat(record[1], 64)
			alt, _ := strconv.ParseFloat(record[2], 64)
			speed, _ := strconv.ParseFloat(record[3], 64)
			acc, _ := strconv.ParseFloat(record[4], 64)
			t, _ := time.Parse(time.RFC3339, record[5])

			_, err = stmt.Exec(lat, lon, alt, speed, acc, t)
			if err == nil {
				count++
			}
		}
	}

	tx.Commit()
	fmt.Fprintf(w, "Erfolgreich %d Punkte importiert.", count)
}
// Live-Tracking Endpunkt für die GPSLogger App
func handleLogPoint(w http.ResponseWriter, r *http.Request) {
	lat := r.URL.Query().Get("lat")
	lon := r.URL.Query().Get("lon")

	if lat == "" || lon == "" {
		http.Error(w, "Fehlende Koordinaten", http.StatusBadRequest)
		return
	}

	// Hilfsfunktion: Wandelt leere Parameter in "0" um, damit MySQL nicht abstürzt
	getOrDefault := func(val string) string {
		if val == "" {
			return "0"
		}
		return val
	}

	alt := getOrDefault(r.URL.Query().Get("alt"))
	speed := getOrDefault(r.URL.Query().Get("speed"))
	acc := getOrDefault(r.URL.Query().Get("acc"))
	tStr := r.URL.Query().Get("time")

	t, err := time.Parse(time.RFC3339, tStr)
	if err != nil {
		t = time.Now()
	}

	_, err = db.Exec("INSERT INTO track_points (lat, lon, alt, speed, accuracy, timestamp) VALUES (?, ?, ?, ?, ?, ?)",
		lat, lon, alt, speed, acc, t)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
