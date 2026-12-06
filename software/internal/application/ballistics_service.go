package application

import (
	"fmt"
	"math"

	"metric-neo/internal/domain/valueobjects"

	bc "github.com/gehtsoft-usa/go_ballisticcalc"
	"github.com/gehtsoft-usa/go_ballisticcalc/bmath/unit"
)

// MRAD → MOA: 1 rad = 10800/π MOA, also 1 mrad = 10800/(π·1000) MOA.
const mradToMOA = 10800.0 / (math.Pi * 1000.0)

// BallisticsService berechnet Flugbahnen via go_ballisticcalc (LGPL-3.0, GPL-kompatibel).
// Dünne Schicht: DTOs → Lib → DTOs. ADR 004/005.
type BallisticsService struct {
	projectileService *ProjectileService
	sessionService    *SessionService
	profileService    *ProfileService
	opticService      *OpticService
	reticleService    *ReticleService
}

func NewBallisticsService(ps *ProjectileService, ss *SessionService, prs *ProfileService, os *OpticService, rs *ReticleService) *BallisticsService {
	return &BallisticsService{projectileService: ps, sessionService: ss, profileService: prs, opticService: os, reticleService: rs}
}

// Calculate führt die Trajektorien-Berechnung durch.
func (s *BallisticsService) Calculate(in BallisticInputDTO) Result[BallisticResultDTO] {
	if in.ProjectileID == "" {
		return FailWithMessage[BallisticResultDTO]("Kein Projektil gewählt")
	}
	projRes := s.projectileService.LoadProjectile(in.ProjectileID)
	if !projRes.Success {
		return FailWithMessage[BallisticResultDTO]("Projektil nicht gefunden")
	}
	proj := projRes.Data
	if proj.DiameterMM <= 0 {
		return FailWithMessage[BallisticResultDTO]("Kaliber (mm) fehlt am Projektil — bitte nachtragen")
	}

	// v0: manuell oder Ø gültiger Shots aus Session
	v0 := 0.0
	switch {
	case in.VelocityMPS != nil:
		v0 = *in.VelocityMPS
	case in.SessionID != "":
		st := s.sessionService.GetStatistics(in.SessionID)
		if !st.Success || st.Data.AvgVelocityMPS <= 0 {
			return FailWithMessage[BallisticResultDTO]("Session hat keine gültigen Schüsse für v0")
		}
		v0 = st.Data.AvgVelocityMPS
	default:
		return FailWithMessage[BallisticResultDTO]("v0 fehlt (manuell oder Session angeben)")
	}
	if v0 < valueobjects.MinVelocityMPS || v0 > valueobjects.MaxVelocityMPS {
		return FailWithMessage[BallisticResultDTO](fmt.Sprintf("v0 außerhalb gültigem Bereich: %.2f m/s", v0))
	}

	// Visierhöhe: OpticProfile hat Vorrang, sonst Waffen-Profil, sonst Fallback 50 mm
	sightHeightMM := 0.0
	var optic *OpticProfileDTO
	if in.OpticProfileID != "" {
		o := s.opticService.LoadOptic(in.OpticProfileID)
		if o.Success {
			optic = &o.Data
			sightHeightMM = o.Data.HeightOverBoreMM
		}
	}
	if sightHeightMM <= 0 && in.ProfileID != "" {
		if p := s.profileService.LoadProfile(in.ProfileID); p.Success {
			sightHeightMM = p.Data.SightHeightMM
		}
	}
	if sightHeightMM <= 0 {
		sightHeightMM = 50
	}

	zeroM := orDefault(in.ZeroDistanceM, 100)
	maxM := orDefault(in.MaxDistanceM, 500)
	stepM := orDefault(in.StepM, 10)

	// Lib-Objekte
	dragTable := byte(bc.DragTableG1)
	if proj.BCDragModel == "G7" {
		dragTable = bc.DragTableG7
	}
	bcv, err := bc.CreateBallisticCoefficient(proj.BC, dragTable)
	if err != nil {
		return Fail[BallisticResultDTO](err)
	}
	projectile := bc.CreateProjectileWithDimensions(bcv,
		unit.MustCreateDistance(proj.DiameterMM, unit.DistanceMillimeter),
		unit.MustCreateDistance(proj.DiameterMM*4, unit.DistanceMillimeter), // Länge geschätzt: 4× Kaliber
		unit.MustCreateWeight(proj.WeightGrams, unit.WeightGram))
	ammo := bc.CreateAmmunition(projectile, unit.MustCreateVelocity(v0, unit.VelocityMPS))

	weapon := bc.CreateWeapon(
		unit.MustCreateDistance(sightHeightMM, unit.DistanceMillimeter),
		bc.CreateZeroInfo(unit.MustCreateDistance(zeroM, unit.DistanceMeter)),
	)

	atmo := bc.CreateDefaultAtmosphere()
	if in.TemperatureC != nil {
		if a, err := bc.CreateAtmosphere(unit.MustCreateDistance(0, unit.DistanceMeter),
			unit.MustCreatePressure(760, unit.PressureMmHg),
			unit.MustCreateTemperature(*in.TemperatureC, unit.TemperatureCelsius), 0); err == nil {
			atmo = a
		}
	}

	calc := bc.CreateTrajectoryCalculator()
	sightAngle := calc.SightAngle(ammo, weapon, atmo)
	shot := bc.CreateShotParameters(sightAngle,
		unit.MustCreateDistance(maxM, unit.DistanceMeter),
		unit.MustCreateDistance(stepM, unit.DistanceMeter))

	var winds []bc.WindInfo
	if in.WindSpeedMPS > 0 {
		winds = bc.CreateOnlyWindInfo(
			unit.MustCreateVelocity(in.WindSpeedMPS, unit.VelocityMPS),
			unit.MustCreateAngular(in.WindDirectionDeg, unit.AngularDegree),
		)
	} else {
		winds = bc.CreateNoWind()
	}

	traj := calc.Trajectory(ammo, weapon, atmo, shot, winds)

	samples := make([]TrajectorySampleDTO, 0, len(traj))
	for _, t := range traj {
		samples = append(samples, TrajectorySampleDTO{
			DistanceM:             t.TravelledDistance().In(unit.DistanceMeter),
			TimeS:                 t.Time().Seconds(),
			VelocityMPS:           t.Velocity().In(unit.VelocityMPS),
			EnergyJ:               t.Energy().In(unit.EnergyJoule),
			DropCM:                t.Drop().In(unit.DistanceCentimeter),
			WindageCM:             t.Windage().In(unit.DistanceCentimeter),
			DropAdjustmentMRAD:    t.DropAdjustment().In(unit.AngularMRad),
			WindageAdjustmentMRAD: t.WindageAdjustment().In(unit.AngularMRad),
		})
	}

	result := BallisticResultDTO{
		Samples:        samples,
		SightAngleMRAD: sightAngle.In(unit.AngularMRad),
		ZeroDistanceM:  zeroM,
		VelocityMPS:    v0,
	}

	// Click-Tabelle + Reticle-Overlay aus der Optik-Mechanik (ADR 005)
	if optic != nil {
		cv, err := valueobjects.NewClickValue(optic.ClickValue, valueobjects.AngularUnitFromString(optic.ClickUnit))
		if err == nil {
			result.ClickUnit = optic.ClickUnit
			result.Clicks = make([]ClickEntryDTO, 0, len(samples))
			for _, smp := range samples {
				clicks := clickClicks(cv, optic.ClickUnit, smp.DropAdjustmentMRAD)
				result.Clicks = append(result.Clicks, ClickEntryDTO{DistanceM: smp.DistanceM, Clicks: clicks, Unit: optic.ClickUnit})
			}
		}

		if in.ReticleID != "" {
			if r := s.reticleService.LoadReticle(in.ReticleID); r.Success {
				retUnit := r.Data.Unit
				// SFP: Absehen-Markierungen skalieren mit referenceZoom/zoom
				scale := 1.0
				if optic.FocalPlane == "SFP" && in.Zoom > 0 && optic.ReferenceZoom > 0 {
					scale = optic.ReferenceZoom / in.Zoom
				}
				points := make([]OverlayPoint, 0, len(samples))
				for _, smp := range samples {
					x := smp.WindageAdjustmentMRAD * scale
					y := -smp.DropAdjustmentMRAD * scale
					if retUnit == "MOA" {
						x *= mradToMOA
						y *= mradToMOA
					}
					points = append(points, OverlayPoint{X: x, Y: y, DistanceM: smp.DistanceM})
				}
				result.Reticle = &ReticleOverlayDTO{Unit: retUnit, ScaleFactor: scale, Points: points}
			}
		}
	}

	return OK(result)
}

// clickClicks rechnet die Elevation-Korrektur (mrad) in Klicks der Optik um.
func clickClicks(cv valueobjects.ClickValue, unitStr string, mrad float64) float64 {
	switch valueobjects.AngularUnitFromString(unitStr) {
	case valueobjects.AngularUnitMOA:
		return (mrad * mradToMOA) / cv.Value
	case valueobjects.AngularUnitCm100M:
		return mrad / (cv.Value * 0.1) // 1 cm/100m = 0.1 mrad
	default: // MRAD
		return mrad / cv.Value
	}
}

func orDefault(v, def float64) float64 {
	if v <= 0 {
		return def
	}
	return v
}
