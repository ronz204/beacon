package spider

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"os"
	"slices"

	"github.com/ronz204/beacon/source/kernel"
	"github.com/ronz204/beacon/source/spider/internal/driver/commit"
	"github.com/ronz204/beacon/source/spider/internal/driver/record"
)

func (p Project) Runners() ([]RunnerConfig, []Finding) {
	config, failures := p.store.LoadConfig()

	return runnersOf(config), p.findings(failures)
}

func (p Project) RunnersAt(
	ctx context.Context,
	revision string,
) ([]RunnerConfig, error) {
	data, found, err := commit.NewRepository(p.root).ConfigAt(ctx, revision)
	if err != nil || !found {
		return []RunnerConfig{}, err
	}

	config, failures := record.ParseConfig(p.store.ConfigFile(), data)
	if len(failures) > 0 {
		return nil, failures[0]
	}

	return runnersOf(config), nil
}

func runnersOf(config record.Config) []RunnerConfig {
	runners := make([]RunnerConfig, 0, len(config.Runners))

	for _, name := range slices.Sorted(maps.Keys(config.Runners)) {
		runner := config.Runners[name]
		view := RunnerConfig{
			Name:     name,
			Run:      slices.Clone(runner.Run),
			Baseline: make([]string, 0, len(runner.Baseline)),
		}
		for _, glob := range runner.Baseline {
			view.Baseline = append(view.Baseline, glob.String())
		}

		runners = append(runners, view)
	}

	return runners
}

func (p Project) HasConfig() bool {
	_, err := os.Stat(p.store.ConfigFile())

	return err == nil
}

func (p Project) Config() (StoredRecord, error) {
	file := p.store.ConfigFile()

	data, err := os.ReadFile(file)
	if err != nil {
		return StoredRecord{}, kernel.NewRecordFailure(p.relative(file), 0, err)
	}

	document, err := record.ReadDocument(file, data)
	if err != nil {
		return StoredRecord{}, err
	}

	return StoredRecord{
		Type: document.Kind, Data: document.JSON,
		File: p.relative(file),
	}, nil
}

func (p Project) Catalog() (CatalogConfig, []Finding) {
	if !p.HasConfig() {
		return CatalogConfig{}, nil
	}

	config, failures := p.store.LoadConfig()
	catalog := config.Catalog

	return CatalogConfig{
		Present:  catalog.Present,
		Skip:     catalog.Skip,
		Language: CatalogLanguage(catalog.Language),
		Paths:    CatalogPaths(catalog.Paths),
	}, p.findings(failures)
}

func (p Project) CatalogPayload(next CatalogConfig) ([]byte, error) {
	values, err := p.configValues()
	if err != nil {
		return nil, err
	}

	values["catalog"] = next

	return configPayload(values)
}

func (p Project) RunnersToAdd(
	found []ScanRunner,
) ([]ScanRunner, []byte, error) {
	values, err := p.configValues()
	if err != nil {
		return nil, nil, err
	}

	runners, _ := values["runners"].(map[string]any)
	if runners == nil {
		runners = map[string]any{}
	}

	added := []ScanRunner{}
	for _, runner := range found {
		if _, known := runners[runner.Name]; known {
			continue
		}

		runners[runner.Name] = map[string]any{"run": runner.Run}
		added = append(added, runner)
	}

	if len(added) == 0 {
		return added, nil, nil
	}

	values["runners"] = runners
	payload, err := configPayload(values)

	return added, payload, err
}

func (p Project) configValues() (map[string]any, error) {
	stored, err := p.Config()
	if err != nil {
		return nil, err
	}

	values := map[string]any{}
	decoder := json.NewDecoder(bytes.NewReader(stored.Data))
	decoder.UseNumber()

	if err := decoder.Decode(&values); err != nil {
		return nil, err
	}

	return values, nil
}

func configPayload(values map[string]any) ([]byte, error) {
	return json.Marshal(map[string]any{
		"type":   record.ConfigKind,
		"record": values,
	})
}
