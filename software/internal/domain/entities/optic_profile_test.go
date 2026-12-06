package entities

import (
	"testing"

	"metric-neo/internal/domain/valueobjects"
)

func TestOpticProfile_SFPScaleFactor(t *testing.T) {
	cv, _ := valueobjects.NewClickValue(0.1, valueobjects.AngularUnitMRAD)
	ffp, err := NewOpticProfile("FFP Scope", SightingTypeScope, 600, cv, FocalPlaneFFP, 5, 25, 25)
	if err != nil {
		t.Fatal(err)
	}
	if ffp.SFPScaleFactor(10) != 1.0 {
		t.Error("FFP scale must always be 1")
	}

	sfp, err := NewOpticProfile("SFP Scope", SightingTypeScope, 600, cv, FocalPlaneSFP, 3, 12, 12)
	if err != nil {
		t.Fatal(err)
	}
	// bei referenceZoom 12 und zoom 6 → Faktor 2 (Absehen doppelt so groß)
	if got := sfp.SFPScaleFactor(6); got != 2.0 {
		t.Errorf("SFP scale at zoom 6: got %.2f want 2.0", got)
	}
	if got := sfp.SFPScaleFactor(12); got != 1.0 {
		t.Errorf("SFP scale at referenceZoom: got %.2f want 1.0", got)
	}
}

func TestNewOpticProfile_InvalidZoom(t *testing.T) {
	cv, _ := valueobjects.NewClickValue(0.1, valueobjects.AngularUnitMRAD)
	if _, err := NewOpticProfile("X", SightingTypeScope, 1, cv, FocalPlaneSFP, 10, 5, 5); err == nil {
		t.Error("maxZoom < minZoom must fail")
	}
	if _, err := NewOpticProfile("X", SightingTypeScope, 1, cv, FocalPlaneSFP, 3, 12, 20); err == nil {
		t.Error("referenceZoom outside range must fail for SFP")
	}
}

func TestReticle_Validate(t *testing.T) {
	if _, err := NewReticle("Bad", valueobjects.AngularUnitMRAD, []ReticlePrimitive{{Type: "dot", X: 1, Y: 0}}); err == nil {
		t.Error("dot without r must fail")
	}
	if _, err := NewReticle("Bad2", valueobjects.AngularUnitMRAD, []ReticlePrimitive{{Type: "unknown"}}); err == nil {
		t.Error("unknown primitive type must fail")
	}
	r, err := NewReticle("MilDot", valueobjects.AngularUnitMRAD, []ReticlePrimitive{
		{Type: "line", X1: -6, Y1: 0, X2: 6, Y2: 0, StrokeWidth: 0.05},
		{Type: "dot", X: 1, Y: 0, R: 0.1},
	})
	if err != nil || len(r.Primitives) != 2 {
		t.Errorf("valid reticle failed: %v", err)
	}
}
