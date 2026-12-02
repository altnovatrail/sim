package pack

import (
	"fmt"
	"io/fs"
	"sync"

	"github.com/altnovatrail/engine"
	"github.com/altnovatrail/spec"
	"github.com/altnovatrail/spec/types/formatv0"
	"go.yaml.in/yaml/v4"
)

// fallbacks reads the fallback area of each subject from areas.yaml of the format at the tag of the
// Go module spec, once: the area of a skill that names none.
var fallbacks = sync.OnceValues(func() (map[formatv0.Subject]formatv0.Area, error) {
	data, err := fs.ReadFile(spec.Format, "areas.yaml")
	if err != nil {
		return nil, err
	}
	var areas struct {
		Subjects map[formatv0.Subject]formatv0.Area `yaml:"subjects"`
	}
	if err := yaml.Unmarshal(data, &areas); err != nil {
		return nil, fmt.Errorf("pack: areas.yaml: %w", err)
	}
	return areas.Subjects, nil
})

// areasOf gives the area of every skill of a canonical view, by full ID in the order of IDs:
// skill_areas, where the package holds them, and else the fallback area of the manifest's subject,
// as the format puts a skill that names no area.
func areasOf(cv *formatv0.CanonicalView, full func(kind, id string) string) ([]engine.SkillArea, error) {
	fb, err := fallbacks()
	if err != nil {
		return nil, err
	}
	var out []engine.SkillArea
	for _, id := range sortedKeys(cv.SkillGraph.Skills) {
		area, ok := cv.SkillAreas[id]
		if !ok {
			if area, ok = fb[cv.Manifest.Subject]; !ok {
				return nil, fmt.Errorf("%w: %s, skill %s has no area, and the subject %q no fallback area", ErrTranslate, cv.Manifest.ID, id, cv.Manifest.Subject)
			}
		}
		out = append(out, engine.SkillArea{Skill: full("skill", string(id)), Area: string(area)})
	}
	return out, nil
}
