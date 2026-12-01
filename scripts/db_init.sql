CREATE DATABASE IF NOT EXISTS laufstats;
USE laufstats;

-- Einzelne Läufe (für spätere Auswertungen)
CREATE TABLE IF NOT EXISTS runs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    start_time DATETIME,
    end_time DATETIME,
    distance_meters FLOAT DEFAULT 0,
    is_recent BOOLEAN DEFAULT 0
);

-- Rohe GPS-Punkte vom Handy (Live-Tracking oder CSV-Import)
CREATE TABLE IF NOT EXISTS track_points (
    id INT AUTO_INCREMENT PRIMARY KEY,
    lat DECIMAL(9,6) NOT NULL,
    lon DECIMAL(9,6) NOT NULL,
    speed DECIMAL(6,2) DEFAULT 0,
    alt DECIMAL(8,2) DEFAULT 0,
    accuracy DECIMAL(6,2) DEFAULT 0,
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    run_id INT NULL,
    CONSTRAINT fk_run FOREIGN KEY (run_id) REFERENCES runs(id) ON DELETE CASCADE,
    INDEX idx_zeit (timestamp)
);
