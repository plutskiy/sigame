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

// QuestionType определяет игровой сценарий вопроса. Пустое значение (как у
// старых паков без этого поля) равносильно QuestionNormal.
type QuestionType string

const (
	QuestionNormal QuestionType = "normal"
	// QuestionStake — вопрос-аукцион: вместо кнопки «Ответить» игроки сначала
	// торгуются, кто будет отвечать и за какую ставку.
	QuestionStake QuestionType = "stake"
	// QuestionSecret — вопрос-секрет: ведущий сам назначает, кто отвечает,
	// не раскрывая вопрос остальным до назначения.
	QuestionSecret QuestionType = "secret"
	// QuestionCasino — вопрос-казино: тому, чья очередь выбирать, до показа
	// вопроса предлагают сыграть в игровой автомат вместо ответа.
	QuestionCasino QuestionType = "casino"
	// QuestionPull — вопрос-«крутка»: вместо ответа игрок листает до трёх
	// карточек, как в приложении знакомств, и забирает номинал одной из них.
	QuestionPull QuestionType = "pull"
	// QuestionAll — вопрос для всех: каждый пишет ответ с телефона, потом
	// ведущий по очереди открывает ответы на табло и судит каждый.
	QuestionAll QuestionType = "all"
	// QuestionAudioGuess — вопрос «угадай по аудио»: сцена с video-файлом
	// пока вопрос открыт играет только звуком, а после судейства (или когда
	// все заблокированы) видео раскрывается с картинкой у ведущего и на табло.
	QuestionAudioGuess QuestionType = "audio_guess"
)

type Question struct {
	Price  int          `json:"price"`
	Type   QuestionType `json:"type,omitempty"`
	Scenes []Scene      `json:"scenes"`
	Answer string       `json:"answer"`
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
