package valueobjects

import (
	"encoding/json"
	"fmt"
	"math"
)

// AngularUnit ist die Einheit eines Winkels/Absehen-Werts.
type AngularUnit string

const (
	AngularUnitMRAD    AngularUnit = "MRAD"    // Milliradiant
	AngularUnitMOA     AngularUnit = "MOA"     // Minute of Angle
	AngularUnitCm100M  AngularUnit = "CM100M"  // cm auf 100 m (linearer "Winkel")
)

// ClickValue ist der Wert EINES Klicks am Verstellturm.
type ClickValue struct {
	Value float64     `json:"value"`
	Unit  AngularUnit `json:"unit"`
}

// NewClickValue validiert einen Klickwert.
func NewClickValue(value float64, unit AngularUnit) (ClickValue, error) {
	if value <= 0 {
		return ClickValue{}, fmt.Errorf("click value must be > 0, got %.4f", value)
	}
	switch unit {
	case AngularUnitMRAD, AngularUnitMOA, AngularUnitCm100M:
		return ClickValue{Value: value, Unit: unit}, nil
	default:
		return ClickValue{}, fmt.Errorf("unsupported angular unit: %q", unit)
	}
}

// InMRAD rechnet den Klickwert nach Milliradiant um (für Berechnungen).
// 1 MOA ≈ 0.290888 mrad; 1 cm/100 m = 0.1 mrad.
func (c ClickValue) InMRAD() float64 {
	switch c.Unit {
	case AngularUnitMRAD:
		return c.Value
	case AngularUnitMOA:
		return c.Value * (math.Pi / 10800) // 1 MOA = 1/60 Grad = π/10800 rad
	case AngularUnitCm100M:
		return c.Value * 0.1
	}
	return c.Value
}

// ClicksForMRAD gibt die nötigen Klicks für einen Winkel in mrad zurück.
func (c ClickValue) ClicksForMRAD(mrad float64) float64 {
	return mrad / c.InMRAD()
}

// MarshalJSON/UnmarshalJSON für ClickValue (Basis ist das Struct selbst).
func (c ClickValue) MarshalJSON() ([]byte, error)   { return json.Marshal(struct{ Value float64 `json:"value"`; Unit AngularUnit `json:"unit"` }{c.Value, c.Unit}) }
func (c *ClickValue) UnmarshalJSON(b []byte) error {
	var raw struct {
		Value float64     `json:"value"`
		Unit  AngularUnit `json:"unit"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	cv, err := NewClickValue(raw.Value, raw.Unit)
	if err != nil {
		return err
	}
	*c = cv
	return nil
}

// AngularUnitFromString parst eine Einheit, Default MRAD.
func AngularUnitFromString(s string) AngularUnit {
	switch AngularUnit(s) {
	case AngularUnitMOA, AngularUnitCm100M:
		return AngularUnit(s)
	default:
		return AngularUnitMRAD
	}
}
