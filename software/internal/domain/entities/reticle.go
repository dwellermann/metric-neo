package entities

import (
	"encoding/json"
	"fmt"
	"metric-neo/internal/domain/valueobjects"

	"github.com/google/uuid"
)

// ReticlePrimitive ist ein Vektor-Element des Absehens in Winkelkoordinaten
// vom Zentrum (0,0), y nach oben, Einheit = Reticle.Unit (MRAD/MOA).
// Rendert im Frontend als SVG.
type ReticlePrimitive struct {
	Type string `json:"type"` // line | dot | circle | text | chevron | hashLadder

	// line: x1,y1,x2,y2 ; dot/circle: x,y,r ; text: x,y,text,size ; chevron: x,y,size ; hashLadder: x,y,count,step
	X1 float64 `json:"x1,omitempty"`
	Y1 float64 `json:"y1,omitempty"`
	X2 float64 `json:"x2,omitempty"`
	Y2 float64 `json:"y2,omitempty"`
	X  float64 `json:"x,omitempty"`
	Y  float64 `json:"y,omitempty"`
	R  float64 `json:"r,omitempty"`
	Text           string  `json:"text,omitempty"`
	Size           float64 `json:"size,omitempty"`
	Count          int     `json:"count,omitempty"`
	Step           float64 `json:"step,omitempty"`

	StrokeWidth float64 `json:"strokeWidth,omitempty"` // in Reticle-Einheiten
}

// Reticle ist die Absehen-Definition (Vektor/JSON → SVG). ADR 005.
// Wird als eigenes JSON unter inventory/reticles/ gespeichert.
type Reticle struct {
	ID         string                `json:"id"`
	Name       string                `json:"name"`
	Unit       valueobjects.AngularUnit `json:"unit"` // MRAD | MOA
	Primitives []ReticlePrimitive    `json:"primitives"`
}

// NewReticle erstellt ein neues Absehen.
func NewReticle(name string, unit valueobjects.AngularUnit, primitives []ReticlePrimitive) (*Reticle, error) {
	if name == "" {
		return nil, fmt.Errorf("reticle name cannot be empty")
	}
	if err := ValidateReticle(primitives); err != nil {
		return nil, err
	}
	return &Reticle{
		ID:         uuid.New().String(),
		Name:       name,
		Unit:       unit,
		Primitives: primitives,
	}, nil
}

// ValidateReticle prüft die Primitives (Typ + Pflichtfelder).
func ValidateReticle(primitives []ReticlePrimitive) error {
	for i, p := range primitives {
		switch p.Type {
		case "line":
			// ok
		case "dot":
			if p.R <= 0 {
				return fmt.Errorf("primitive %d: dot needs r > 0", i)
			}
		case "circle":
			if p.R <= 0 {
				return fmt.Errorf("primitive %d: circle needs r > 0", i)
			}
		case "text":
			if p.Text == "" {
				return fmt.Errorf("primitive %d: text needs text", i)
			}
		case "chevron":
			if p.Size <= 0 {
				return fmt.Errorf("primitive %d: chevron needs size > 0", i)
			}
		case "hashLadder":
			if p.Count <= 0 || p.Step <= 0 {
				return fmt.Errorf("primitive %d: hashLadder needs count>0, step>0", i)
			}
		default:
			return fmt.Errorf("primitive %d: unknown type %q", i, p.Type)
		}
	}
	return nil
}

// MarshalJSON für ReticlePrimitive mit flachen Feldern (lesbares JSON).
func (p ReticlePrimitive) MarshalJSON() ([]byte, error) {
	type Alias ReticlePrimitive
	return json.Marshal(Alias(p))
}

func (r *Reticle) String() string {
	return fmt.Sprintf("%s (%s, %d primitives)", r.Name, r.Unit, len(r.Primitives))
}
