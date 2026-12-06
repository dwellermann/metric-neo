package application

import (
	"metric-neo/internal/domain/entities"
	"metric-neo/internal/domain/valueobjects"
	"metric-neo/internal/infrastructure/persistence"
	"path/filepath"
)

// DefaultReticleID ist das mitgelieferte Duplex-Absehen (wird beim Setup angelegt).
const DefaultReticleID = "reticle-default-duplex"

// OpticService verwaltet mechanische Optik-Profile (ADR 005).
type OpticService struct {
	repo *persistence.OpticRepository
}

func NewOpticService(dataDir string) *OpticService {
	return &OpticService{repo: persistence.NewOpticRepository(filepath.Join(dataDir, "inventory", "optics"))}
}

func (s *OpticService) CreateOptic(d OpticProfileDTO) Result[OpticProfileDTO] {
	o, err := DTOToOptic(d)
	if err != nil {
		return Fail[OpticProfileDTO](err)
	}
	o.TotalElevationTravelMRAD = d.TotalElevationTravelMRAD
	o.TotalWindageTravelMRAD = d.TotalWindageTravelMRAD
	o.HeightOverBoreMM = d.HeightOverBoreMM
	if err := s.repo.Save(o); err != nil {
		return Fail[OpticProfileDTO](err)
	}
	return OK(OpticToDTO(o))
}

func (s *OpticService) LoadOptic(id string) Result[OpticProfileDTO] {
	o, err := s.repo.Load(id)
	if err != nil {
		return FailWithMessage[OpticProfileDTO]("Optic nicht gefunden: " + id)
	}
	return OK(OpticToDTO(o))
}

func (s *OpticService) ListOptics() Result[[]OpticProfileDTO] {
	list, err := s.repo.List()
	if err != nil {
		return Fail[[]OpticProfileDTO](err)
	}
	dtos := make([]OpticProfileDTO, 0, len(list))
	for _, o := range list {
		dtos = append(dtos, OpticToDTO(o))
	}
	return OK(dtos)
}

func (s *OpticService) UpdateOptic(d OpticProfileDTO) Result[OpticProfileDTO] {
	o, err := s.repo.Load(d.ID)
	if err != nil {
		return FailWithMessage[OpticProfileDTO]("Optic nicht gefunden: " + d.ID)
	}
	updated, err := DTOToOptic(d)
	if err != nil {
		return Fail[OpticProfileDTO](err)
	}
	updated.ID = o.ID
	updated.TotalElevationTravelMRAD = d.TotalElevationTravelMRAD
	updated.TotalWindageTravelMRAD = d.TotalWindageTravelMRAD
	updated.HeightOverBoreMM = d.HeightOverBoreMM
	if err := s.repo.Save(updated); err != nil {
		return Fail[OpticProfileDTO](err)
	}
	return OK(OpticToDTO(updated))
}

func (s *OpticService) DeleteOptic(id string) Result[bool] {
	if err := s.repo.Delete(id); err != nil {
		return Fail[bool](err)
	}
	return OK(true)
}

// MigrateSightsToOptics wandelt Legacy-SightingSystem-JSONs (inventory/sights)
// in OpticProfiles (inventory/optics) um. Idempotent. ADR 005 Migration.
func (s *OpticService) MigrateSightsToOptics(dataDir string) Result[int] {
	sightRepo := persistence.NewSightRepository(filepath.Join(dataDir, "inventory", "sights"))
	sights, err := sightRepo.List()
	if err != nil {
		return Fail[int](err)
	}
	count := 0
	for _, sg := range sights {
		// nur migrieren, wenn noch kein OpticProfile mit gleicher ID existiert
		if _, err := s.repo.Load(sg.ID); err == nil {
			continue
		}
		cv, _ := valueobjects.NewClickValue(0.1, valueobjects.AngularUnitMRAD) // Default 0.1 MRAD
		minMag := sg.MinMagnification.Factor()
		maxMag := sg.MaxMagnification.Factor()
		o := &entities.OpticProfile{
			ID:             sg.ID, // ID bleibt → SightingSystem-Verknüpfung stabil
			ModelName:      sg.ModelName,
			Type:           sg.Type,
			WeightG:        sg.Weight.Grams(),
			ClickValue:     cv,
			FocalPlane:     entities.FocalPlaneFFP,
			MinZoom:        minMag,
			MaxZoom:        maxMag,
			ReferenceZoom:  maxMag,
			HeightOverBoreMM: 0,
		}
		if err := s.repo.Save(o); err != nil {
			return Fail[int](err)
		}
		// SightingSystem um Verknüpfung ergänzen
		sg.OpticProfileID = sg.ID
		if sg.ReticleID == "" {
			sg.ReticleID = DefaultReticleID
		}
		_ = sightRepo.Save(sg)
		count++
	}
	return OK(count)
}
