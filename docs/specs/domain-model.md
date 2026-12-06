    
# Fachliches Datenmodell (Domain Model)

**Status:** Draft / Phase 1  
**Kontext:** Metric Neo Core Domain

Dieses Dokument definiert die fachliche Architektur, die Entitäten und die physikalischen Regeln des Systems. Es dient als verbindliche Vorgabe für die Implementierung in Go.

## 1. Ubiquitous Language (Begriffsdefinitionen)

*   **Session (Sitzung):** Eine zusammenhängende Reihe von Messungen an einem Tag. Dient als Container für Statistik und Bedingungen.
*   **Shot (Schuss):** Ein einzelnes, unveränderliches Mess-Ereignis mit Zeitstempel und Messwert.
*   **Profile (Geräte-Profil):** Der "digitale Zwilling" des Sportgeräts. Es repräsentiert die Konfiguration aus Waffe, Zielvorrichtung und Einstellungen zum Zeitpunkt der Nutzung.
*   **Sighting System (Zielvorrichtung):** Die montierte Optik oder Visierung (z.B. Zielfernrohr, RedDot).
*   **Projectile (Projektil):** Die verwendete Munition (Diabolo, Pfeil).

## 2. Value Objects (Physikalische Einheiten)

Im System dürfen physikalische Werte niemals als primitive `float`-Zahlen behandelt werden. Sie müssen immer typisiert sein, um Konvertierungsfehler (z.B. Grain vs. Gramm) auszuschließen.

| Typ-Name | Basis-Einheit (Intern) | Verwendung | Beispiel-Werte |
| :--- | :--- | :--- | :--- |
| **Mass** | Gramm (g) | Projektilgewicht, Waffengewicht, Abzugsgewicht | 0.547g, 2500g |
| **Velocity** | Meter/Sekunde (m/s) | Mündungsgeschwindigkeit ($v_0$) | 175.5 m/s |
| **Length** | Millimeter (mm) | Lauflänge, Kaliber, Visierhöhe | 4.5mm, 450mm |
| **Energy** | Joule (J) | Kinetische Energie ($E_0$) | 7.5 J, 16.3 J |
| **Magnification**| Faktor (x) | Vergrößerung der Optik | 4x, 12.5x |
| **Temperature**| Celsius (°C) | Umgebungstemperatur | 21.5 °C |

## 3. Entitäten & Attribute

### 3.1 Session (Das Aggregate Root)
Die Session ist der Container für eine Messreihe. Hier wird der "Kontext" (Waffe & Munition) unveränderlich eingefroren.

| Attribut | Typ | Beschreibung |
| :--- | :--- | :--- |
| **ID** | UUID | Eindeutige Identifikation der Sitzung. |
| **CreatedAt** | DateTime | Startzeitpunkt der Messung. |
| **Note** | String | Freitext für Notizen (z.B. "Training vor Wettkampf"). |
| **Temperature**| Temperature | (Optional) Umgebungstemperatur während der Messung. |
| **Pressure** | Pressure | (Optional) Luftdruck. |
| **ProfileSnapshot** | *Profile* | **Deep Copy:** Eine vollständige Kopie des verwendeten Sportgeräte-Profils (inkl. Visierhöhe, Lauflänge) zum Zeitpunkt der Erstellung. Änderungen an den Stammdaten beeinflussen diese Session nicht. |
| **ProjectileSnapshot**| *Projectile* | **Deep Copy:** Eine vollständige Kopie der verwendeten Munition (Gewicht, BC). Dient als **Single Source of Truth** für die Energieberechnung aller Schüsse in dieser Session. |

### 3.2 Profile (Das Sportgerät)
Beschreibt die Hardware-Konfiguration. Dient der Inventarisierung und Wartung.

| Attribut | Typ | Beschreibung / Relevanz |
| :--- | :--- | :--- |
| **Name** | String | Anzeigename (z.B. "Steyr Challenge E"). |
| **Category** | Enum | `AirRifle`, `AirPistol`, `Bow`, `Firearm`. |
| **BarrelLength** | Length | Lauflänge (relevant für Innenballistik/Beschleunigung). |
| **TwistRate** | Length | Dralllänge (optional, für Stabilisierungs-Check). |
| **TriggerWeight**| Mass | Abzugsgewicht (Wartungs-Indikator für Verschleiß). |
| **SightHeight** | Length | Visierhöhe (Abstand Laufseelenachse <-> Optische Achse). |
| **Optic** | *SightingSystem* | (Optional) Die montierte Zieleinrichtung (siehe 3.3). |
| **DefaultAmmo** | *Projectile* | Referenz auf die Standard-Munition für dieses Profil. |

### 3.3 Sighting System (Zielvorrichtung)
Modelliert die Optik für Inventar und Gewichtskontrolle.

| Attribut | Typ | Beschreibung |
| :--- | :--- | :--- |
| **Type** | Enum | `Scope` (Glas), `RedDot`, `Diopter`, `OpenSights`. |
| **ModelName** | String | Hersteller/Modell (z.B. "Schmidt & Bender PM II"). |
| **Weight** | Mass | Gewicht der Optik (beeinflusst Gesamtbalance). |
| **MinMagnification**| Magnification | Kleinste Vergrößerung (z.B. 3x). Bei Festbrennweite: Min = Max. |
| **MaxMagnification**| Magnification | Größte Vergrößerung (z.B. 12x). |

### 3.4 Projectile (Munition - Stammdaten)
Die Vorlage für die ballistische Berechnung.

| Attribut | Typ | Beschreibung |
| :--- | :--- | :--- |
| **Name** | String | Hersteller/Produktname (z.B. "JSB Exact 4.52"). |
| **Charge** | String | **Kritisch:** Chargen-/Losnummer für Rückverfolgbarkeit und Qualitätskontrolle (z.B. "LOT-2023-11-A"). Munition aus unterschiedlichen Chargen kann abweichende Gewichte haben. |
| **Weight** | Mass | **Kritisch:** Basis für Energieberechnung. |
| **BC** | Float | Ballistischer Koeffizient (Zukunftssicherheit). |

### 3.5 Shot (Das Ereignis)
Ein unveränderlicher Messpunkt. Er bezieht sein Gewicht aus dem `ProjectileSnapshot` der Session.

| Attribut | Typ | Beschreibung |
| :--- | :--- | :--- |
| **Timestamp** | DateTime | Exakter Zeitpunkt des Schusses. |
| **Velocity** | Velocity | Der gemessene Wert (vom Chrono). |
| **Valid** | Boolean | Markierung, ob Messung gültig ist (Fehlmessung/Error). |
| **Energy** | *Calculated* | Wird zur Laufzeit berechnet: $E(Shot.Velocity, Session.ProjectileSnapshot.Weight)$ |

## 4. Beziehungen (Visualisierung)

```mermaid
classDiagram
    direction TD

    %% ============================================
    %% MASTER DATA LAYER (Inventar-Verwaltung)
    %% ============================================
    
    %% --- PRIMARY AGGREGATE ROOT: Das Sportgerät ---
    class Profile {
        <<Entity - Primary Aggregate>>
        +UUID ID
        +String Name
        +Category Category
        +Length BarrelLength
        +Length TwistRate
        +Mass TriggerWeight
        +Length SightHeight
        +SightingSystem Optic
        +Projectile DefaultAmmo
        +listSessions()
        +analyzePerformanceTrend()
    }
    
    %% --- SUPPORTING ENTITIES (Zubehör & Verbrauchsmaterial) ---
    class SightingSystem {
        <<Entity>>
        +UUID ID
        +Enum Type
        +String ModelName
        +Mass Weight
        +Magnification MinMag
        +Magnification MaxMag
    }
    
    class Projectile {
        <<Entity>>
        +UUID ID
        +String Name
        +String Charge
        +Mass Weight
        +Float BC
    }

    %% ============================================
    %% TRANSACTION DATA LAYER (Analyse & Historie)
    %% ============================================
    
    %% --- SECONDARY AGGREGATE ROOT: Die Messung ---
    class Session {
        <<Aggregate Root - Analytics>>
        +UUID ID
        +DateTime CreatedAt
        +String Note
        +Temperature Temperature
        +Pressure Pressure
        +calculateAverage()
        +calculateSD()
        +detectPerformanceDrop()
    }

    %% --- SNAPSHOTS (Eingefrorener Zustand zum Messzeitpunkt) ---
    class ProfileSnapshot {
        <<Value Object - Frozen State>>
        +UUID OriginalID
        +String Name
        +Category Category
        +Length BarrelLength
        +Length TwistRate
        +Length SightHeight
        +Mass TriggerWeight
    }

    class ProjectileSnapshot {
        <<Value Object - Frozen State>>
        +UUID OriginalID
        +String Name
        +String Charge
        +Mass Weight
        +Float BC
    }

    class SightingSystemSnapshot {
        <<Value Object - Frozen State>>
        +Enum Type
        +String ModelName
        +Mass Weight
        +Magnification MinMag
        +Magnification MaxMag
    }

    %% --- RAW MEASUREMENT DATA ---
    class Shot {
        <<Event>>
        +DateTime Timestamp
        +Velocity MeasuredValue
        +Boolean Valid
        +Energy calculateEnergy(weight)
    }

    %% ============================================
    %% RELATIONSHIPS
    %% ============================================

    %% 1. Master Data Layer: Inventar-Beziehungen (Composition/Reference)
    Profile "1" *-- "0..1" SightingSystem : equips (Optic)
    Profile "1" --> "0..1" Projectile : uses (DefaultAmmo)

    %% 2. Profile erzeugt Sessions über Zeit (1:n Lifecycle)
    Profile "1" --> "0..*" Session : generates over time

    %% 3. Session enthält Snapshots (Composition - Unveränderlich)
    Session "1" *-- "1" ProfileSnapshot : contains frozen copy
    Session "1" *-- "1" ProjectileSnapshot : contains frozen copy
    Session "1" *-- "n" Shot : contains measurements

    %% 4. Snapshot-Struktur: Eingebettete Optik
    ProfileSnapshot *-- "0..1" SightingSystemSnapshot : embedded copy

    %% 5. Audit-Trail: Snapshots verweisen auf Originale (via OriginalID)
    ProfileSnapshot ..> Profile : references via OriginalID
    ProjectileSnapshot ..> Projectile : references via OriginalID

    %% 6. Berechnungspfad: Shot nutzt Projektil-Snapshot
    Shot ..> ProjectileSnapshot : uses weight for energy calc
```
  

# 5. Berechnungs-Logik & Anzeige-Standards

### 5.1 Kinetische Energie ($E_0$)
Die Energie wird "On-The-Fly" berechnet und nicht persistiert.
$$ E = \frac{1}{2} \cdot m \cdot v^2 $$
*   $m$ in Kilogramm ($kg$)
*   $v$ in Meter pro Sekunde ($m/s$)
*   Ergebnis ist immer in **Joule ($J$)**.

### 5.2 Daten-Integrität (Audit Trail)
* **Problem:** Stammdaten (Profile/Projektile) können sich ändern (z.B. neue Waage, Tippfehler korrigiert).
*   **Lösung:** Historische Sessions dürfen sich dadurch nicht verändern. Beim Erzeugen einer Session werden die aktuellen Werte von Profil und Projektil als **Snapshot** (Deep Copy) in die Session kopiert. Die Berechnung der Schüsse erfolgt ausschließlich auf Basis dieses Snapshots.

### 5.3 Validierung
*   `Velocity` < 0 ist technisch unmöglich -> Error.
*   `Velocity` = 0 ist **gültig** und bedeutet Fehlmessung (Schuss nicht abgefeuert); der Shot wird als `Valid=false` markiert und fließt nicht in Statistiken ein.
*   `Mass` <= 0 ist physikalisch unmöglich -> Error.
*   `Magnification`: Min darf nicht größer als Max sein.

### 5.4 Anzeige-Policy (Display Standards)
Aus Sicherheitsgründen und zur Vermeidung von Interpretationsfehlern erzwingt das System eine strikte Darstellung in SI-Einheiten.

*   **Geschwindigkeit:** Muss **immer** in **Meter pro Sekunde (m/s)** angezeigt werden.
    *   *Hinweis:* Sendet die Hardware (LMBR) Werte in `fps`, werden diese sofort intern in `m/s` konvertiert. Es gibt keine Option, die UI auf `fps` umzustellen.
*   **Energie:** Muss **immer** in **Joule (J)** angezeigt werden.
    *   Die Anzeige von `ft-lbs` ist deaktiviert, um Verwechslungen im DACH-Raum auszuschließen.
### 5.5 Externer Ballistik-Rechner (siehe ADR 004)

Zusätzlich zur reinen v0-Messung kann die **Flugbahn vorhergesagt** werden (Punkt-Masse-Modell, 3 DOF, Drag über BC mit G1/G7):

*   **Eingaben:** v0 (manuell oder Ø gültiger Shots einer Session), Projektilgewicht, BC + Modell, Kaliber, Visierhöhe (`Profile.SightHeightMM`), Zero-Entfernung, Wind (m/s + Richtung), optional Temperatur/Luftdruck (Default ICAO).
*   **Ausgaben je 10 m:** Drop (cm, relativ zur Visierlinie), Winddrift (cm), Restgeschwindigkeit (m/s), Restenergie (J), Flugzeit (s); aggregiert Click-Werte in **MOA und cm auf 100 m**.
*   **Konsistenz:** Berechnungen nutzen ausschließlich die **Snapshots** der Session (ADR 003) — nachträgliche Stammdaten-Änderungen verfälschen keine historischen Vorhersagen.
*   **Grenzen (dokumentiert):** kein Spin-Drift/Coriolis, G1/G7-Näherung typisch ±5–10 % Drop ab 300 m; transschalliger Bereich wird über Mach-Interpolation der Drag-Tabelle abgedeckt.

### 3.6 OpticProfile (Zielfernrohr-Mechanik) & Reticle (Absehen) — siehe ADR 005

Zielfernrohre sind **zwei getrennte JSON-Objekte**: `inventory/optics/<id>.json` (mechanisch: Klickwert, Bildebene FFP/SFP, Zoom-Bereich + referenceZoom, Verstellbereich, Bauhöhe über Laufachse) und `inventory/reticles/<id>.json` (Vektor-Absehen in MRAD/MOA ab Zentrum, Primitives line/dot/circle/text/chevron/hashLadder → rendert als SVG). SightingSystem verweist per ID auf beide.

### 5.6 Ballistik-Rechner (ADR 004, Physik via go_ballisticcalc LGPL-3.0)

- **Berechnung:** `externalballistics` (G1/G7, ICAO-Atmosphäre, Windvektor, Zero via SightAngle der Lib). SightAngle aus Zero-Entfernung + Visierhöhe (`OpticProfile.heightOverBoreMM` oder Profil-Feld).
- **Ausgabe:** Trajektorie-Samples alle 10 m (Distanz, Drop, Windage/Drift, Rest-v, Rest-E, ToF, DropAdjustment/WindageAdjustment in Winkel) + Click-Tabelle in **Klick-Einheiten der Optik** (`clickValue`).
- **Reticle-Overlay:** Holdover/Windvorhalt in MRAD/MOA als SVG-Linie über dem Reticle; bei SFP Skalierung mit `referenceZoom / aktueller Zoom`.
- **Session-Quelle:** v0 = Ø gültiger Shots (`Session.CalculateAverageVelocity`), Snapshot-Werte (ADR 003).
