package application

import (
	"math"
	"testing"
)

// TestBallistics_ServiceSmoke: realer Lauf durch go_ballisticcalc.
// Referenz: .308, 168gr, BC G1 0.462, v0 800 m/s, Visierhöhe 50mm, Zero 100m.
// Erwartung: bei 100 m Drop ≈ 0 (Zero), bei 300 m deutlich negativer Drop.
func TestBallistics_ServiceSmoke(t *testing.T) {
	dir := t.TempDir()
	ps := NewProjectileService(dir)
	ss := NewSessionService(dir)
	prs := NewProfileService(dir)
	os := NewOpticService(dir)
	rs := NewReticleService(dir)
	bs := NewBallisticsService(ps, ss, prs, os, rs)

	pr := ps.CreateProjectile(".308 168gr", 10.886, 0.462, 7.82, "G1")
	if !pr.Success {
		t.Fatalf("create projectile: %s", pr.Error)
	}
	v0 := 800.0
	temp := 15.0
	res := bs.Calculate(BallisticInputDTO{
		ProjectileID:     pr.Data.ID,
		VelocityMPS:      &v0,
		ZeroDistanceM:    100,
		MaxDistanceM:     300,
		StepM:            100,
		TemperatureC:     &temp,
	})
	if !res.Success {
		t.Fatalf("calculate failed: %s", res.Error)
	}
	samples := res.Data.Samples
	if len(samples) < 3 {
		t.Fatalf("want >=3 samples, got %d", len(samples))
	}
	// Sample bei 100 m: Drop nahe 0 (Zero)
	for _, s := range samples {
		t.Logf("d=%.0fm drop=%.2fcm wind=%.2fcm v=%.1fm/s E=%.1fJ dropAdj=%.3fmrad", s.DistanceM, s.DropCM, s.WindageCM, s.VelocityMPS, s.EnergyJ, s.DropAdjustmentMRAD)
		if math.Abs(s.DistanceM-100) < 1 && math.Abs(s.DropCM) > 5 {
			t.Errorf("at zero distance 100m drop should be ~0, got %.2f cm", s.DropCM)
		}
		if s.DistanceM == 300 && s.DropCM > -5 {
			t.Errorf("at 300m drop should be clearly negative, got %.2f cm", s.DropCM)
		}
	}
	// Energie: 0.5 * 0.010886 kg * 800² ≈ 3486 J
	if res.Data.Samples[0].EnergyJ < 3000 || res.Data.Samples[0].EnergyJ > 4000 {
		t.Errorf("E0 out of expected range: %.0f J", res.Data.Samples[0].EnergyJ)
	}
}

// TestBallistics_Wind: Seitenwind von links (90°) muss Drift nach rechts erzeugen.
func TestBallistics_Wind(t *testing.T) {
	dir := t.TempDir()
	ps := NewProjectileService(dir)
	bs := NewBallisticsService(ps, NewSessionService(dir), NewProfileService(dir), NewOpticService(dir), NewReticleService(dir))
	pr := ps.CreateProjectile("Test", 10, 0.4, 7.82, "G1")
	v0 := 800.0
	res := bs.Calculate(BallisticInputDTO{
		ProjectileID: pr.Data.ID, VelocityMPS: &v0,
		ZeroDistanceM: 100, MaxDistanceM: 300, StepM: 100,
		WindSpeedMPS: 5, WindDirectionDeg: 90,
	})
	if !res.Success {
		t.Fatalf("calc: %s", res.Error)
	}
	last := res.Data.Samples[len(res.Data.Samples)-1]
	if last.WindageCM <= 0 {
		t.Errorf("wind from left (90°) should drift right (>0), got %.2f cm", last.WindageCM)
	}
}

// TestBallistics_MissingDiameter: ohne Kaliber muss der Service fehlschlagen.
func TestBallistics_MissingDiameter(t *testing.T) {
	dir := t.TempDir()
	ps := NewProjectileService(dir)
	bs := NewBallisticsService(ps, NewSessionService(dir), NewProfileService(dir), NewOpticService(dir), NewReticleService(dir))
	// Alt-Daten ohne diameterMM: direkt über DTO anlegen (Migration-Pfad)
	pr := ps.CreateProjectile("Alt", 10, 0.4, 0, "G1")
	v0 := 800.0
	res := bs.Calculate(BallisticInputDTO{ProjectileID: pr.Data.ID, VelocityMPS: &v0, ZeroDistanceM: 100})
	if res.Success {
		t.Error("should fail without diameterMM")
	}
}

// TestBallistics_ClickUnit: Klicks in MOA umgerechnet.
func TestBallistics_ClickUnit(t *testing.T) {
	dir := t.TempDir()
	ps := NewProjectileService(dir)
	os := NewOpticService(dir)
	rs := NewReticleService(dir)
	bs := NewBallisticsService(ps, NewSessionService(dir), NewProfileService(dir), os, rs)
	pr := ps.CreateProjectile("Test", 10, 0.4, 7.82, "G1")
	oc := os.CreateOptic(OpticProfileDTO{
		ModelName: "MOA Scope", Type: "scope", WeightG: 500,
		ClickValue: 0.25, ClickUnit: "MOA", FocalPlane: "FFP",
		MinZoom: 4, MaxZoom: 16, ReferenceZoom: 16,
	})
	if !oc.Success {
		t.Fatalf("optic: %s", oc.Error)
	}
	v0 := 800.0
	res := bs.Calculate(BallisticInputDTO{
		ProjectileID: pr.Data.ID, VelocityMPS: &v0,
		ZeroDistanceM: 100, MaxDistanceM: 300, StepM: 100,
		OpticProfileID: oc.Data.ID,
	})
	if !res.Success {
		t.Fatalf("calc: %s", res.Error)
	}
	if res.Data.ClickUnit != "MOA" || len(res.Data.Clicks) == 0 {
		t.Fatalf("clicks missing: unit=%s len=%d", res.Data.ClickUnit, len(res.Data.Clicks))
	}
	for _, c := range res.Data.Clicks {
		t.Logf("d=%.0fm clicks=%.2f MOA", c.DistanceM, c.Clicks)
	}
}
