package valueobjects

import (
	"math"
	"testing"
)

func TestClickValue_InMRAD(t *testing.T) {
	// 1 MOA = π/10800 rad ≈ 0.290888 mrad
	moa, _ := NewClickValue(0.25, AngularUnitMOA)
	if diff := math.Abs(moa.InMRAD() - 0.25*math.Pi/10800); diff > 1e-9 {
		t.Errorf("MOA→MRAD wrong: got %.6f", moa.InMRAD())
	}
	cm, _ := NewClickValue(0.5, AngularUnitCm100M)
	if cm.InMRAD() != 0.05 {
		t.Errorf("CM100M→MRAD wrong: got %.4f want 0.05", cm.InMRAD())
	}
	mrad, _ := NewClickValue(0.1, AngularUnitMRAD)
	if mrad.ClicksForMRAD(1.0) != 10 {
		t.Errorf("clicks wrong: got %.2f want 10", mrad.ClicksForMRAD(1.0))
	}
}

func TestNewClickValue_Invalid(t *testing.T) {
	if _, err := NewClickValue(0, AngularUnitMRAD); err == nil {
		t.Error("value 0 should fail")
	}
	if _, err := NewClickValue(0.1, "FOO"); err == nil {
		t.Error("unknown unit should fail")
	}
}

func TestSFPScaleFactor(t *testing.T) {
	// im entities-Paket getestet; hier nur Unit-Parsing
	if AngularUnitFromString("MOA") != AngularUnitMOA {
		t.Error("parse MOA failed")
	}
	if AngularUnitFromString("xxx") != AngularUnitMRAD {
		t.Error("default should be MRAD")
	}
}
