package application

import (
	"metric-neo/internal/domain/entities"
	"metric-neo/internal/domain/valueobjects"
	"metric-neo/internal/infrastructure/persistence"
	"path/filepath"
)

// ReticleService verwaltet Absehen-Definitionen (ADR 005).
type ReticleService struct {
	repo *persistence.ReticleRepository
}

func NewReticleService(dataDir string) *ReticleService {
	return &ReticleService{repo: persistence.NewReticleRepository(filepath.Join(dataDir, "inventory", "reticles"))}
}

// EnsureDefaultReticle legt das eingebaute Duplex-Absehen an, falls fehlt.
func (s *ReticleService) EnsureDefaultReticle() error {
	if _, err := s.repo.Load(DefaultReticleID); err == nil {
		return nil
	}
	prims := []entities.ReticlePrimitive{
		{Type: "line", X1: -6, Y1: 0, X2: 6, Y2: 0, StrokeWidth: 0.04},
		{Type: "line", X1: 0, Y1: -6, X2: 0, Y2: 6, StrokeWidth: 0.04},
		{Type: "line", X1: -0.6, Y1: 0, X2: -0.15, Y2: 0, StrokeWidth: 0.08},
		{Type: "line", X1: 0.15, Y1: 0, X2: 0.6, Y2: 0, StrokeWidth: 0.08},
		{Type: "line", X1: 0, Y1: -0.6, X2: 0, Y2: -0.15, StrokeWidth: 0.08},
		{Type: "line", X1: 0, Y1: 0.15, X2: 0, Y2: 0.6, StrokeWidth: 0.08},
	}
	r := &entities.Reticle{
		ID:         DefaultReticleID,
		Name:       "Duplex (Default)",
		Unit:       valueobjects.AngularUnitMRAD,
		Primitives: prims,
	}
	return s.repo.Save(r)
}

func (s *ReticleService) CreateReticle(d ReticleDTO) Result[ReticleDTO] {
	r, err := DTOToReticle(d)
	if err != nil {
		return Fail[ReticleDTO](err)
	}
	if err := s.repo.Save(r); err != nil {
		return Fail[ReticleDTO](err)
	}
	return OK(ReticleToDTO(r))
}

func (s *ReticleService) LoadReticle(id string) Result[ReticleDTO] {
	r, err := s.repo.Load(id)
	if err != nil {
		return FailWithMessage[ReticleDTO]("Reticle nicht gefunden: " + id)
	}
	return OK(ReticleToDTO(r))
}

func (s *ReticleService) ListReticles() Result[[]ReticleDTO] {
	list, err := s.repo.List()
	if err != nil {
		return Fail[[]ReticleDTO](err)
	}
	dtos := make([]ReticleDTO, 0, len(list))
	for _, r := range list {
		dtos = append(dtos, ReticleToDTO(r))
	}
	return OK(dtos)
}

func (s *ReticleService) UpdateReticle(d ReticleDTO) Result[ReticleDTO] {
	if _, err := s.repo.Load(d.ID); err != nil {
		return FailWithMessage[ReticleDTO]("Reticle nicht gefunden: " + d.ID)
	}
	r, err := DTOToReticle(d)
	if err != nil {
		return Fail[ReticleDTO](err)
	}
	r.ID = d.ID
	if err := s.repo.Save(r); err != nil {
		return Fail[ReticleDTO](err)
	}
	return OK(ReticleToDTO(r))
}

func (s *ReticleService) DeleteReticle(id string) Result[bool] {
	if id == DefaultReticleID {
		return FailWithMessage[bool]("Default-Reticle darf nicht gelöscht werden")
	}
	if err := s.repo.Delete(id); err != nil {
		return Fail[bool](err)
	}
	return OK(true)
}
