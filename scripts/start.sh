#!/bin/bash
cd "$(dirname "$0")/.." || exit 1

echo "=== LaufStats Startup ==="

# 1. Alte Prozesse sauber beenden
if [ -f run/backend.pid ]; then
    echo "Stoppe laufenden Server..."
    kill $(cat run/backend.pid) 2>/dev/null
    rm run/backend.pid
fi

mkdir -p logs run

# 2. Alte Logs leeren (optional, hält die Datei klein)
> logs/backend.log

# 3. Backend neu kompilieren
echo "Kompiliere Go-Backend..."
cd backend
command -v go >/dev/null && go build -o LaufStats main.go || echo "(go fehlt, nutze vorhandenes Binary)"
cd ..

# 4. Server im Hintergrund starten
echo "Starte Go-Server..."
# Frontend wird relativ als ../frontend geladen -> aus backend/ starten
(cd backend && exec nohup ./LaufStats >> ../logs/backend.log 2>&1) &
echo $! > run/backend.pid

echo "✅ Alles online! LaufStats ist erreichbar unter: http://localhost:8081"
