# ADR 004: Externer Ballistik-Rechner (Trajektorie, Wind, Zeroing)

* **Status:** Akzeptiert (Konzept) — Implementierung folgt
* **Datum:** 2026-12-04
* **Autor:** Daniel Wellermann
* **Projekt:** Metric Neo
* **Bezug:** Erweitert ADR 001 (Stack) und ADR 003 (Snapshot/Audit-Trail); ergänzt `docs/specs/domain-model.md` Abschnitt 5

## Kontext und Problemstellung

Metric Neo erfasst heute Mündungsgeschwindigkeiten (v0) und berechnet daraus Energie und Session-Statistiken. Es fehlt aber die **Vorhersage der Flugbahn**: Wo trifft das Projektil bei gegebener Entfernung? Wie groß sind Drop, Winddrift und die nötigen Click-Korrekturen?

Anwender erwarten einen Rechner, der:

1. Aus einer **gemessenen Session (v0)** oder manueller Eingabe die **Trajektorie** berechnet.
2. **Zeroing** unterstützt: Visierhöhe und Einschießentfernung bestimmen die Anfangsgeometrie.
3. **Wind** (Geschwindigkeit + Richtung) als Seitenkraft berücksichtigt.
4. **Click-Werte** ausgibt (MOA und cm auf 100 m), passend zu den gängigen Verstellrädern.

## Entscheidung

### 1. Physikalisches Modell: Punkt-Masse-Modell (3 DOF)

Das Projektil wird als Punktmasse mit konstantem Gewicht modelliert. Bewegungsgleichung:

```
dv/dt = -(ρ · v² · C_D(M) · A / (2 · m)) · v_rel + g + Wind
```

* Drag-Kraft über den **ballistischen Koeffizienten (BC)** des Projektils (bereits in `Projectile.BC` vorhanden).
* **Drag-Modell:** G1 oder G7 (wählbar), umgerechnet über Standard-Atmosphäre (ICAO: ρ₀ = 1.225 kg/m³, 15 °C, 1013.25 hPa). Das Projektil-Querschnitts-/Formfaktor wird über das Gx-Referenzprojektil normiert: `C_D = (m / (BC · d²)) · C_D,ref(M)` mit Kaliber d.
* **Mach-Abhängigkeit:** C_D ist machzahlabhängig (transschalliger Bereich ist kritisch) — G1/G7-Tabellen werden interpoliert.
* **Numerische Integration:** RK4 mit festem Schritt (z. B. dt = 0.0001 s) bis zur Zielentfernung; Sample-Rate für die Ausgabe: alle 10 m (bzw. konfigurierbar).

### 2. Eingaben (Input-DTO)

| Eingabe | Quelle | Pflicht |
|---|---|---|
| Mündungsgeschwindigkeit v0 (m/s) | manuell **oder** Ø gültiger Shots einer Session (`Session.CalculateAverageVelocity`) | ja |
| Projektilgewicht (g) | aus `Projectile.Weight` (Snapshot) oder manuell | ja |
| Ballistischer Koeffizient BC + Modell (G1/G7) | aus `Projectile.BC`, Modell wählbar | ja |
| Kaliber (mm) | neu im Projectile-Stammdaten (Pflichtfeld für Rechner) | ja |
| Visierhöhe über Laufseele (mm) | aus `Profile.SightHeightMM` oder manuell | ja |
| Einschießentfernung / Zero (m) | manuell (Default 100 m) | nein |
| Mündungswinkel | aus Zero-Berechnung (Gleichung für „line of sight = bore line at zero") | auto |
| Wind: Geschwindigkeit (m/s) + Richtung (° relativ zur Schusslinie) | manuell | nein (Default 0) |
| Temperatur (°C), Luftdruck, Höhe | optional; Default ICAO | nein |

### 3. Ausgaben (Output-DTO)

Pro Sample (alle 10 m bis max. Entfernung, Default 500 m):

* Entfernung (m), Flugzeit ToF (s)
* Drop relativ zur Visierlinie (cm), Winddrift (cm)
* Restgeschwindigkeit (m/s), Restenergie (J)
* Transschall-Grenze (Mach 1) markieren

Aggregiert:

* **Click-Tabelle:** Korrektur in MOA und cm auf 100 m für wählbare Distanzen
* **Zero-Vorschlag:** empfohlener Mündungswinkel für gegebene Zero-Entfernung
* Optional: Vergleich Ist-Trajektorie vs. theoretisch bei v0 (Abweichungsanalyse)

### 4. Architektur (DDD-konform)

```
internal/domain/ballistics/        ← reine Physik, keine I/O, eigene Tests
  drag.go          G1/G7-Tabellen, Mach-Interpolation
  atmosphere.go    ICAO-Modell, Dichte aus Temperatur/Druck/Höhe
  trajectory.go    RK4-Integration, Punkt-Masse-Modell
  calculator.go    Calculate(input BallisticInput) → TrajectoryResult
internal/application/ballistics_service.go + ballistics_dto.go
  BallisticsCalculate(input) Result[TrajectoryDTO]   ← Wails-Binding in app.go
  BallisticsFromSession(sessionID, ...)               ← v0 aus Session-Statistik
frontend: BallisticsView.vue + Route /ballistics + Sidebar-Eintrag
  Eingabe-Formular (WForm) + Trajektorie-Tabelle (WTable) + SVG-Chart (Drop/Drift)
```

Wichtig: Der Rechner arbeitet mit **Snapshot-Werten** (ADR 003) — historische Sessions bleiben konsistent, auch wenn Stammdaten später geändert werden.

## Konsequenzen

### Positiv
* Physikalisch nachvollziehbares, testbares Modell (Domain-Tests gegen Referenzwerte, z. B. JBM/G7-Vergleichstabellen mit Toleranz).
* Nahtlose Verzahnung mit Sessions: „Rechne mit meiner gemessenen v0“.
* BC/Kaliber als Stammdaten fördern saubere Munitionspflege (vgl. `dirty-notes.md` Chargennummer).

### Negativ / Risiken
* **Genauigkeit:** Punkt-Masse-Modell mit G1/G7 ist eine Näherung (±5–10 % Drop bei 300 m+ typisch). Keine Spin-Drift (Magnus), kein Coriolis — bewusst **nicht** modelliert (Dokumentation der Grenzen!).
* **BC-Qualität:** Hersteller-BCs sind oft optimistisch. Der Rechner soll optional einen „gemessenen BC“ aus zwei v0-Messungen ( Nah-/Fernschuss-Drop) ableiten können — spätere Erweiterung.
* **Kaliber als neues Pflichtfeld** in Projectile: Migration bestehender JSON-Daten (Default 4.5 mm Diabolo / Pfeil-Durchmesser manuell).

### Offene Punkte
- [ ] G7 bevorzugt für moderne Long-Range-Geschosse, G1 für Diabolos/Pfeile — Default je nach Kategorie aus `Profile.Category` vorschlagen.
- [ ] Chart: leichtes SVG ohne zusätzliche Dependency (Air-Gap-freundlich).
