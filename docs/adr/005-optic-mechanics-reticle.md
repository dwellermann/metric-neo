# ADR 005: Optik-Mechanik (OpticProfile) & Absehen (Reticle) als getrennte Objekte

* **Status:** Akzeptiert — Umsetzung v0.2.0
* **Datum:** 2026-12-06
* **Autor:** Daniel Wellermann
* **Bezug:** Erweitert ADR 004 (Ballistik-Rechner); ersetzt Teile von `SightingSystem` (domain-model §3.3)

## Kontext

Ein Zielfernrohr ist fachlich **zwei Dinge**: eine mechanische Einheit (Klickwert, Verstellbereich, Bauhöhe) und ein optisches Absehen (Vektor-Grafik). Für den Ballistik-Rechner braucht es beides: Klickwerte für Click-Tabellen, Absehen für das SVG-Overlay (Holdover/Windvorhalt in MRAD/MOA direkt auf dem Reticle).

Referenz für Reticle-Definitionen: `nikolaygekht/ballistic.calculator.app.avalonia` (`.reticle`-JSON mit Primitives in Winkelkoordinaten).

## Entscheidung

### 1. Zwei getrennte JSON-Objekte pro Zielfernrohr

```
inventory/optics/<uuid>.json     ← OpticProfile (mechanisch)
inventory/reticles/<uuid>.json   ← Reticle (Vektor/Absehen)
```

`SightingSystem` verweist per ID auf beide (`opticProfileId`, `reticleId`). Snapshot-Pattern (ADR 003) bleibt: Sessions frieren die damaligen IDs/Werte.

### 2. OpticProfile (mechanisch)

| Feld | Typ | Bedeutung |
|---|---|---|
| `modelName` | string | z. B. „Leupold Mark 5HD 5-25x56" |
| `type` | enum | scope / red_dot / diopter / open_sights |
| `weightG` | float | Gewicht |
| `clickValue` | `{ value: number, unit: "MRAD" \| "MOA" \| "CM100M" }` | z. B. 0.1 MRAD, 0.25 MOA, 0.5 cm/100 m, 1/8 MOA |
| `focalPlane` | `"FFP" \| "SFP"` | 1. vs 2. Bildebene |
| `minZoom`, `maxZoom` | float | Vergrößerungsbereich |
| `referenceZoom` | float | bei SFP: Zoom, bei dem die Absehen-Markierungen stimmen |
| `totalElevationTravelMRAD`, `totalWindageTravelMRAD` | float | Gesamt-Verstellbereich |
| `heightOverBoreMM` | float | Bauhöhe über Laufachse inkl. Montage |

### 3. Reticle (Absehen, Vektor → SVG)

```json
{
  "id": "…", "name": "Mil-Dot 12x12",
  "unit": "MRAD",                      // oder "MOA"
  "primitives": [
    { "type": "line",   "x1": -6, "y1": 0, "x2": 6, "y2": 0, "strokeWidth": 0.05 },
    { "type": "dot",    "x": 1, "y": 0, "r": 0.1 },
    { "type": "circle", "x": 0, "y": 0, "r": 2, "strokeWidth": 0.05 },
    { "type": "text",   "x": 3, "y": -3, "text": "3", "size": 0.5 },
    { "type": "chevron", "x": 0, "y": -2, "size": 0.4 },
    { "type": "hashLadder", "x": 0, "y": 1, "count": 5, "step": 1 }
  ]
}
```

Koordinaten sind **Winkelkoordinaten vom Zentrum (0,0)** in der Einheit `unit` (MRAD/MOA), y nach oben. Im Frontend direkt als crisp SVG (viewBox in mrad), Trajektorie als Polyline darüber.

**SFP-Skalierung:** Bei 2. Bildebene skalieren sich Absehen-Markierungen mit `zoom / referenceZoom`. Im Ballistik-Rechner: effektive Winkel = berechnete MRAD × (referenceZoom / aktuellerZoom) — nur wenn SFP und aktueller Zoom ≠ referenceZoom.

### 4. Migration

Bestehende `inventory/sights/*.json` → `optics/*.json` (Defaults: FFP, referenceZoom = maxZoom, clickValue 0.1 MRAD, heightOverBore aus Profile.SightHeightMM). Default-Reticle „Duplex" wird als eingebautes JSON mitgeliefert.

## Konsequenzen

- Positiv: Mechanik und Absehen unabhängig verwaltbar/tauschbar; Reticle als JSON editierbar und als SVG rendert; Click-Tabellen in echten Klick-Einheiten.
- Negativ: zwei Repos + Migration; SFP-Skalierung muss in UI und Berechnung konsistent sein (einzige Quelle: `referenceZoom`).
- Lizenz: Reticle-Format angelehnt an nikolaygekht/ballistic.calculator.app.avalonia (Apache-2.0/MIT-kompatibel), eigene Definitionen sind eigene Daten.
