package entities

import (
	"fmt"
	"metric-neo/internal/domain/valueobjects"

	"github.com/google/uuid"
)

// FocalPlane: Bildebene des Zielfernrohrs.
type FocalPlane string

const (
	FocalPlaneFFP FocalPlane = "FFP" // 1. Bildebene — Absehen skaliert mit Zoom
	FocalPlaneSFP FocalPlane = "SFP" // 2. Bildebene — Markierungen nur bei referenceZoom korrekt
)

// OpticProfile ist das mechanische Profil einer Optik (Zielfernrohr).
// Siehe ADR 005. Wird als eigenes JSON unter inventory/optics/ gespeichert.
type OpticProfile struct {
	ID       string              `json:"id"`
	ModelName string             `json:"modelName"`
	Type     SightingSystemType  `json:"type"`
	WeightG  float64             `json:"weightG"`

	// Mechanik
	ClickValue              valueobjects.ClickValue `json:"clickValue"` // z. B. 0.1 MRAD
	FocalPlane              FocalPlane               `json:"focalPlane"` // FFP | SFP
	MinZoom                 float64                  `json:"minZoom"`
	MaxZoom                 float64                  `json:"maxZoom"`
	ReferenceZoom           float64                  `json:"referenceZoom"` // bei SFP entscheidend
	TotalElevationTravelMRAD float64                 `json:"totalElevationTravelMRAD"`
	TotalWindageTravelMRAD   float64                 `json:"totalWindageTravelMRAD"`
	HeightOverBoreMM        float64                  `json:"heightOverBoreMM"` // inkl. Montage
}

// NewOpticProfile erstellt ein neues mechanisches Optik-Profil.
func NewOpticProfile(modelName string, typ SightingSystemType, weightG float64, click valueobjects.ClickValue, fp FocalPlane, minZoom, maxZoom, refZoom float64) (*OpticProfile, error) {
	if modelName == "" {
		return nil, fmt.Errorf("optic model name cannot be empty")
	}
	if minZoom <= 0 || maxZoom < minZoom {
		return nil, fmt.Errorf("invalid zoom range: min=%.1f max=%.1f", minZoom, maxZoom)
	}
	if fp == FocalPlaneSFP && (refZoom < minZoom || refZoom > maxZoom) {
		return nil, fmt.Errorf("referenceZoom %.1f outside zoom range %.1f–%.1f", refZoom, minZoom, maxZoom)
	}
	return &OpticProfile{
		ID:             uuid.New().String(),
		ModelName:      modelName,
		Type:           typ,
		WeightG:        weightG,
		ClickValue:     click,
		FocalPlane:     fp,
		MinZoom:        minZoom,
		MaxZoom:        maxZoom,
		ReferenceZoom:  refZoom,
		HeightOverBoreMM: 0,
	}, nil
}

// SFPScaleFactor gibt den Skalierungsfaktor des Absehens bei gegebenem Zoom
// zurück (nur relevant bei SFP; bei FFP immer 1).
// Bei 2. Bildebene erscheinen die Markierungen bei Zoom z um den Faktor
// referenceZoom/z verkleinert/gedehnt.
func (o *OpticProfile) SFPScaleFactor(zoom float64) float64 {
	if o.FocalPlane != FocalPlaneSFP || o.ReferenceZoom <= 0 || zoom <= 0 {
		return 1.0
	}
	return o.ReferenceZoom / zoom
}

func (o *OpticProfile) String() string {
	return fmt.Sprintf("%s (%s, Klick %.3g %s, %s %.1f–%.1fx)", o.ModelName, o.Type, o.ClickValue.Value, o.ClickValue.Unit, o.FocalPlane, o.MinZoom, o.MaxZoom)
}
