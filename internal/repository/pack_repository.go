package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"sigame/internal/pack"
)

// PackRepository отвечает за загрузку паков вопросов с диска.
type PackRepository interface {
	// Load читает pack.json из подкаталога baseDir/name (например "halloween").
	Load(name string) (*pack.Package, error)
	// List возвращает имена подкаталогов baseDir, в которых есть pack.json.
	List() ([]string, error)
}

type filePackRepository struct {
	baseDir string
}

func NewFilePackRepository(baseDir string) PackRepository {
	return &filePackRepository{baseDir: baseDir}
}

func (r *filePackRepository) Load(name string) (*pack.Package, error) {
	dir := filepath.Join(r.baseDir, name)
	jsonPath := filepath.Join(dir, "pack.json")

	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", jsonPath, err)
	}

	var p pack.Package
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("parse %s: %w", jsonPath, err)
	}

	if err := validateMedia(dir, &p); err != nil {
		return nil, err
	}

	return &p, nil
}

// validateMedia проверяет, что все файлы, на которые ссылаются сцены типа
// image/audio/video, существуют на диске рядом с pack.json.
func validateMedia(dir string, p *pack.Package) error {
	for ri, round := range p.Rounds {
		for ti, theme := range round.Themes {
			for qi, question := range theme.Questions {
				for si, scene := range question.Scenes {
					if scene.Type == pack.SceneText {
						continue
					}
					mediaPath := filepath.Join(dir, scene.Content)
					if _, err := os.Stat(mediaPath); err != nil {
						return fmt.Errorf(
							"round %d theme %d question %d scene %d: media file %q not found: %w",
							ri, ti, qi, si, mediaPath, err,
						)
					}
				}
			}
		}
	}
	return nil
}

func (r *filePackRepository) List() ([]string, error) {
	entries, err := os.ReadDir(r.baseDir)
	if err != nil {
		return nil, fmt.Errorf("read dir %s: %w", r.baseDir, err)
	}

	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		jsonPath := filepath.Join(r.baseDir, e.Name(), "pack.json")
		if _, err := os.Stat(jsonPath); err == nil {
			names = append(names, e.Name())
		}
	}
	return names, nil
}
