package application

// BallisticInputDTO — Eingabe für den Ballistik-Rechner (ADR 004/005).
type BallisticInputDTO struct {
	ProjectileID  string   `json:"projectileId"`           // Gewicht, BC, Kaliber
	ProfileID     string   `json:"profileId"`              // Visierhöhe (Fallback), optional wenn opticProfile gesetzt
	VelocityMPS   *float64 `json:"velocityMPS,omitempty"`  // manuell; wenn nil → SessionID nutzen
	SessionID     string   `json:"sessionId,omitempty"`    // v0 = Ø gültiger Shots dieser Session
	ZeroDistanceM float64  `json:"zeroDistanceM"`          // Einschießentfernung
	WindSpeedMPS  float64  `json:"windSpeedMPS"`           // 0 = kein Wind
	WindDirectionDeg float64 `json:"windDirectionDeg"`    // 0 = von vorn, 90 = von links
	MaxDistanceM  float64  `json:"maxDistanceM"`           // default 500
	StepM         float64  `json:"stepM"`                  // default 10
	OpticProfileID string  `json:"opticProfileId,omitempty"` // Klickwert + SFP/FFP
	ReticleID     string   `json:"reticleId,omitempty"`     // Absehen fürs Overlay
	Zoom          float64  `json:"zoom,omitempty"`         // aktueller Zoom (SFP-Skalierung)
	TemperatureC  *float64 `json:"temperatureC,omitempty"` // optional, sonst ICAO
}

// TrajectorySampleDTO — ein Sample der Flugbahn.
type TrajectorySampleDTO struct {
	DistanceM         float64 `json:"distanceM"`
	TimeS             float64 `json:"timeS"`
	VelocityMPS       float64 `json:"velocityMPS"`
	EnergyJ           float64 `json:"energyJ"`
	DropCM            float64 `json:"dropCM"`            // relativ Visierlinie
	WindageCM         float64 `json:"windageCM"`         // Drift
	DropAdjustmentMRAD   float64 `json:"dropAdjustmentMRAD"`   // Winkel-Korrektur Elevation
	WindageAdjustmentMRAD float64 `json:"windageAdjustmentMRAD"` // Winkel-Korrektur Windage
}

// ClickEntryDTO — Klick-Tabelle in Einheiten der Optik.
type ClickEntryDTO struct {
	DistanceM float64 `json:"distanceM"`
	Clicks    float64 `json:"clicks"`    // in Klick-Einheiten (positiv = hoch)
	Unit      string  `json:"unit"`      // MRAD | MOA | CM100M (von clickValue)
}

// ReticleOverlayDTO — Daten fürs SVG-Overlay (Winkelkoordinaten in Reticle-Einheit).
type ReticleOverlayDTO struct {
	Unit      string          `json:"unit"`      // MRAD | MOA
	ScaleFactor float64       `json:"scaleFactor"` // SFP-Skalierung (1 bei FFP)
	Points    []OverlayPoint  `json:"points"`    // Flugbahn relativ Zentrum (x=Windage, y=-Drop), in Reticle-Einheit
}

type OverlayPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	DistanceM float64 `json:"distanceM"`
}

// BallisticResultDTO — Gesamtergebnis.
type BallisticResultDTO struct {
	Samples       []TrajectorySampleDTO `json:"samples"`
	Clicks        []ClickEntryDTO       `json:"clicks"`
	ClickUnit     string                `json:"clickUnit"`
	SightAngleMRAD float64              `json:"sightAngleMRAD"`
	ZeroDistanceM float64               `json:"zeroDistanceM"`
	VelocityMPS   float64               `json:"velocityMPS"`
	Reticle       *ReticleOverlayDTO    `json:"reticle,omitempty"`
}
