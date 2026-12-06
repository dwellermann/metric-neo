package persistence

import (
	"encoding/json"
	"fmt"
	"metric-neo/internal/domain/entities"
	"os"
	"path/filepath"
)

// ReticleRepository verwaltet Reticle (Absehen-Definitionen, ADR 005).
// Ablage: <dataDir>/inventory/reticles/<uuid>.json
type ReticleRepository struct {
	storageDir string
}

func NewReticleRepository(storageDir string) *ReticleRepository {
	return &ReticleRepository{storageDir: storageDir}
}

func (r *ReticleRepository) Save(rt *entities.Reticle) error {
	if rt == nil {
		return fmt.Errorf("reticle cannot be nil")
	}
	if err := os.MkdirAll(r.storageDir, 0755); err != nil {
		return fmt.Errorf("failed to create storage dir: %w", err)
	}
	data, err := json.MarshalIndent(rt, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal reticle: %w", err)
	}
	return os.WriteFile(filepath.Join(r.storageDir, rt.ID+".json"), data, 0644)
}

func (r *ReticleRepository) Load(id string) (*entities.Reticle, error) {
	if id == "" {
		return nil, fmt.Errorf("ID darf nicht leer sein")
	}
	data, err := os.ReadFile(filepath.Join(r.storageDir, id+".json"))
	if err != nil {
		return nil, fmt.Errorf("reticle not found: %s", id)
	}
	var rt entities.Reticle
	if err := json.Unmarshal(data, &rt); err != nil {
		return nil, fmt.Errorf("failed to unmarshal reticle: %w", err)
	}
	return &rt, nil
}

func (r *ReticleRepository) List() ([]*entities.Reticle, error) {
	entries, err := os.ReadDir(r.storageDir)
	if os.IsNotExist(err) {
		return []*entities.Reticle{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]*entities.Reticle, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(r.storageDir, e.Name()))
		if err != nil {
			continue
		}
		var rt entities.Reticle
		if json.Unmarshal(data, &rt) == nil {
			out = append(out, &rt)
		}
	}
	return out, nil
}

func (r *ReticleRepository) Delete(id string) error {
	err := os.Remove(filepath.Join(r.storageDir, id+".json"))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
