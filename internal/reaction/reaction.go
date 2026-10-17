// Package reaction хранит реакции, которые ведущий загружает сам (GIF и
// картинки): игроки показывают их вместо аватарки так же, как эмодзи.
// Файлы лежат на диске как есть (GIF остаются анимированными), поэтому
// переживают перезапуск сервера.
package reaction

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	_ "image/gif"  // регистрируем декодер для проверки размеров
	_ "image/jpeg" // регистрируем декодер
	_ "image/png"  // регистрируем декодер
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const (
	// MaxUploadBytes — лимит на один файл (GIF бывают тяжёлыми).
	MaxUploadBytes = 8 << 20
	// MaxSide — максимальная сторона картинки в пикселях.
	MaxSide = 2048
	// MaxCount — сколько реакций можно загрузить всего.
	MaxCount = 60
	// Prefix — с него начинается ID реакции в эмоции игрока ("r:<id>"),
	// чтобы не путать со встроенными эмодзи.
	Prefix = "r:"
)

var (
	ErrNotImage = errors.New("нужна картинка: GIF, PNG, JPEG или WebP")
	ErrTooLarge = errors.New("картинка слишком большая (до 8 МБ и 2048 px по стороне)")
	ErrFull     = errors.New("реакций уже слишком много — удали ненужные")
	ErrNotFound = errors.New("реакция не найдена")
)

// Типы файлов, которые принимаем, и их расширения на диске. Тип определяется
// по содержимому, а не по имени файла, и с ним же файл потом отдаётся.
var exts = map[string]string{
	"image/gif":  ".gif",
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
}

// Reaction — одна загруженная реакция.
type Reaction struct {
	ID          string `json:"id"`  // вместе с Prefix — то, что шлёт игрок
	URL         string `json:"url"` // откуда её грузить
	contentType string
	path        string
	modTime     int64
}

// Store — реакции в каталоге dir, в порядке загрузки.
type Store struct {
	dir string

	mu   sync.Mutex
	list []*Reaction
}

// Open загружает реакции из каталога dir (создаёт его, если нет).
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{dir: dir}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		ct := typeForExt(ext)
		id := strings.TrimSuffix(e.Name(), ext)
		if e.IsDir() || ct == "" || !validID(id) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		s.list = append(s.list, s.newReaction(id, ct, info.ModTime().UnixNano()))
	}
	sort.SliceStable(s.list, func(i, j int) bool { return s.list[i].modTime < s.list[j].modTime })
	return s, nil
}

// Add проверяет и сохраняет новую реакцию.
func (s *Store) Add(data []byte) (*Reaction, error) {
	if len(data) > MaxUploadBytes {
		return nil, ErrTooLarge
	}
	ct := http.DetectContentType(data)
	ext, ok := exts[ct]
	if !ok {
		return nil, ErrNotImage
	}
	if ct != "image/webp" { // для WebP в стандартной библиотеке декодера нет
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, ErrNotImage
		}
		if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxSide || cfg.Height > MaxSide {
			return nil, ErrTooLarge
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.list) >= MaxCount {
		return nil, ErrFull
	}
	id := randomID()
	r := s.newReaction(id, ct, 0)
	if err := os.WriteFile(filepath.Join(s.dir, id+ext), data, 0o644); err != nil {
		return nil, err
	}
	s.list = append(s.list, r)
	return r, nil
}

// Delete удаляет реакцию.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, r := range s.list {
		if r.ID == id {
			if err := os.Remove(r.path); err != nil && !os.IsNotExist(err) {
				return err
			}
			s.list = append(s.list[:i], s.list[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

// List — все реакции в порядке загрузки.
func (s *Store) List() []*Reaction {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*Reaction(nil), s.list...)
}

// Has сообщает, есть ли реакция с эмоцией emote ("r:<id>") — для проверки
// того, что прислал игрок.
func (s *Store) Has(emote string) bool {
	id, ok := strings.CutPrefix(emote, Prefix)
	return ok && s.get(id) != nil
}

// File — путь к файлу реакции и его тип.
func (s *Store) File(id string) (path, contentType string, err error) {
	r := s.get(id)
	if r == nil {
		return "", "", ErrNotFound
	}
	return r.path, r.contentType, nil
}

func (s *Store) get(id string) *Reaction {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.list {
		if r.ID == id {
			return r
		}
	}
	return nil
}

func (s *Store) newReaction(id, ct string, modTime int64) *Reaction {
	return &Reaction{
		ID: id, URL: "/reactions/" + id, contentType: ct,
		path: filepath.Join(s.dir, id+exts[ct]), modTime: modTime,
	}
}

func typeForExt(ext string) string {
	for ct, e := range exts {
		if e == ext {
			return ct
		}
	}
	return ""
}

// validID — только то, что выдаёт randomID: имя файла из каталога не
// должно превратиться в путь наружу.
func validID(id string) bool {
	if len(id) != 16 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func randomID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
