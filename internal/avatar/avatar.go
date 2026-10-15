// Package avatar проверяет загруженные аватарки игроков и хранит их в памяти.
// Каждой сессии — одна аватарка; новая загрузка заменяет старую.
package avatar

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	_ "image/gif" // регистрируем декодер
	"image/jpeg"
	_ "image/png" // регистрируем декодер
	"sync"
)

const (
	// MaxUploadBytes — лимит на тело запроса. Клиент сам ужимает фото до
	// 256×256, так что реальные загрузки — десятки килобайт.
	MaxUploadBytes = 2 << 20
	// MaxSide — максимальная сторона картинки в пикселях.
	MaxSide = 1024
	// MaxStored — сколько аватарок держим в памяти одновременно.
	MaxStored = 1000
)

var (
	ErrNotImage = errors.New("файл не похож на картинку (нужен JPEG, PNG или GIF)")
	ErrTooLarge = errors.New("картинка слишком большая")
	ErrFull     = errors.New("хранилище аватарок переполнено")
)

// Normalize проверяет, что data — картинка разумного размера, и
// перекодирует её в JPEG: так в хранилище не попадают метаданные и
// произвольные байты под видом картинки.
func Normalize(data []byte) ([]byte, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, ErrNotImage
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxSide || cfg.Height > MaxSide {
		return nil, ErrTooLarge
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrNotImage
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// Store хранит аватарки в памяти. Наружу отдаётся случайный ID картинки,
// а не ID сессии — по URL аватарки нельзя узнать чужую сессию.
type Store struct {
	mu        sync.Mutex
	images    map[string][]byte // avatarID -> JPEG
	bySession map[string]string // sessionID -> avatarID
}

func NewStore() *Store {
	return &Store{images: make(map[string][]byte), bySession: make(map[string]string)}
}

// Put сохраняет аватарку сессии (уже нормализованную) и возвращает её ID.
func (s *Store) Put(sessionID string, jpegData []byte) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	old, hadOld := s.bySession[sessionID]
	if !hadOld && len(s.images) >= MaxStored {
		return "", ErrFull
	}
	if hadOld {
		delete(s.images, old)
	}
	id := newID()
	s.images[id] = jpegData
	s.bySession[sessionID] = id
	return id, nil
}

// Get возвращает картинку по её ID.
func (s *Store) Get(id string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.images[id]
	return data, ok
}

// URL возвращает адрес аватарки сессии или "" если её нет.
func (s *Store) URL(sessionID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id, ok := s.bySession[sessionID]; ok {
		return URLFor(id)
	}
	return ""
}

// URLFor — путь, по которому сервер отдаёт аватарку с данным ID.
func URLFor(id string) string { return "/avatars/" + id + ".jpg" }

func newID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
