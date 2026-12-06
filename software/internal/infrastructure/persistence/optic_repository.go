package persistence

import (
	"encoding/json"
	"fmt"
	"metric-neo/internal/domain/entities"
	"os"
	"path/filepath"
)

// OpticRepository verwaltet OpticProfile (mechanische Optik-Daten, ADR 005).
// Ablage: <dataDir>/inventory/optics/<uuid>.json
type OpticRepository struct {
	storageDir string
}

func NewOpticRepository(storageDir string) *OpticRepository {
	return &OpticRepository{storageDir: storageDir}
}

func (r *OpticRepository) Save(o *entities.OpticProfile) error {
	if o == nil {
		return fmt.Errorf("optic profile cannot be nil")
	}
	if err := os.MkdirAll(r.storageDir, 0755); err != nil {
		return fmt.Errorf("failed to create storage dir: %w", err)
	}
	data, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal optic profile: %w", err)
	}
	return os.WriteFile(filepath.Join(r.storageDir, o.ID+".json"), data, 0644)
}

func (r *OpticRepository) Load(id string) (*entities.OpticProfile, error) {
	if id == "" {
		return nil, fmt.Errorf("ID darf nicht leer sein")
	}
	data, err := os.ReadFile(filepath.Join(r.storageDir, id+".json"))
	if err != nil {
		return nil, fmt.Errorf("optic profile not found: %s", id)
	}
	var o entities.OpticProfile
	if err := json.Unmarshal(data, &o); err != nil {
		return nil, fmt.Errorf("failed to unmarshal optic profile: %w", err)
	}
	return &o, nil
}

func (r *OpticRepository) List() ([]*entities.OpticProfile, error) {
	entries, err := os.ReadDir(r.storageDir)
	if os.IsNotExist(err) {
		return []*entities.OpticProfile{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]*entities.OpticProfile, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(r.storageDir, e.Name()))
		if err != nil {
			continue
		}
		var o entities.OpticProfile
		if json.Unmarshal(data, &o) == nil {
			out = append(out, &o)
		}
	}
	return out, nil
}

func (r *OpticRepository) Delete(id string) error {
	err := os.Remove(filepath.Join(r.storageDir, id+".json"))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
