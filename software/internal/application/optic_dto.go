package application

import (
	"metric-neo/internal/domain/entities"
	"metric-neo/internal/domain/valueobjects"
)

// OpticProfileDTO — Wails-kompatibel (ADR 005).
type OpticProfileDTO struct {
	ID                       string  `json:"id"`
	ModelName                string  `json:"modelName"`
	Type                     string  `json:"type"`
	WeightG                  float64 `json:"weightG"`
	ClickValue               float64 `json:"clickValue"`
	ClickUnit                string  `json:"clickUnit"` // MRAD | MOA | CM100M
	FocalPlane               string  `json:"focalPlane"` // FFP | SFP
	MinZoom                  float64 `json:"minZoom"`
	MaxZoom                  float64 `json:"maxZoom"`
	ReferenceZoom            float64 `json:"referenceZoom"`
	TotalElevationTravelMRAD float64 `json:"totalElevationTravelMRAD"`
	TotalWindageTravelMRAD   float64 `json:"totalWindageTravelMRAD"`
	HeightOverBoreMM         float64 `json:"heightOverBoreMM"`
}

func OpticToDTO(o *entities.OpticProfile) OpticProfileDTO {
	return OpticProfileDTO{
		ID:                       o.ID,
		ModelName:                o.ModelName,
		Type:                     string(o.Type),
		WeightG:                  o.WeightG,
		ClickValue:               o.ClickValue.Value,
		ClickUnit:                string(o.ClickValue.Unit),
		FocalPlane:               string(o.FocalPlane),
		MinZoom:                  o.MinZoom,
		MaxZoom:                  o.MaxZoom,
		ReferenceZoom:            o.ReferenceZoom,
		TotalElevationTravelMRAD: o.TotalElevationTravelMRAD,
		TotalWindageTravelMRAD:   o.TotalWindageTravelMRAD,
		HeightOverBoreMM:         o.HeightOverBoreMM,
	}
}

func DTOToOptic(d OpticProfileDTO) (*entities.OpticProfile, error) {
	click, err := valueobjects.NewClickValue(d.ClickValue, valueobjects.AngularUnitFromString(d.ClickUnit))
	if err != nil {
		return nil, err
	}
	return entities.NewOpticProfile(d.ModelName, entities.SightingSystemType(d.Type), d.WeightG, click,
		entities.FocalPlane(d.FocalPlane), d.MinZoom, d.MaxZoom, d.ReferenceZoom)
}

// ReticleDTO — Wails-kompatibel. Primitives als rohes JSON (flexibel).
type ReticleDTO struct {
	ID         string                   `json:"id"`
	Name       string                   `json:"name"`
	Unit       string                   `json:"unit"`
	Primitives []entities.ReticlePrimitive `json:"primitives"`
}

func ReticleToDTO(r *entities.Reticle) ReticleDTO {
	return ReticleDTO{ID: r.ID, Name: r.Name, Unit: string(r.Unit), Primitives: r.Primitives}
}

func DTOToReticle(d ReticleDTO) (*entities.Reticle, error) {
	return entities.NewReticle(d.Name, valueobjects.AngularUnitFromString(d.Unit), d.Primitives)
}
