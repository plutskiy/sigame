package pack

// SceneType определяет, как клиенту показывать содержимое сцены вопроса.
type SceneType string

const (
	SceneText  SceneType = "text"
	SceneImage SceneType = "image"
	SceneAudio SceneType = "audio"
	SceneVideo SceneType = "video"
)

// Scene — один шаг показа вопроса. У вопроса может быть несколько сцен
// (например: сначала картинка, потом текст), они показываются по порядку.
type Scene struct {
	Type SceneType `json:"type"`
	// Content: для SceneText — сам текст; для image/audio/video — путь
	// относительно каталога пака (например "media/pumpkin.jpg").
	Content string `json:"content"`
}

type Question struct {
	Price  int     `json:"price"`
	Scenes []Scene `json:"scenes"`
	Answer string  `json:"answer"`
}

type Theme struct {
	Name      string     `json:"name"`
	Questions []Question `json:"questions"`
}

type Round struct {
	Name   string  `json:"name"`
	Themes []Theme `json:"themes"`
}

// Package — корневая структура пака. Хранится как pack.json, рядом лежит
// каталог media/ с файлами, на которые ссылаются Scene.Content.
type Package struct {
	Name   string  `json:"name"`
	Author string  `json:"author,omitempty"`
	Rounds []Round `json:"rounds"`
}
