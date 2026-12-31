package ws

// Envelope — общий конверт входящих сообщений, по полю Type определяется,
// в какую конкретную структуру разбирать Payload.
type Envelope struct {
	Type string `json:"type"`
}

type createGameMsg struct {
	Pack string `json:"pack"`
}

type joinMsg struct {
	Code string `json:"code"`
	Role string `json:"role"`
	Name string `json:"name"`
}

type selectQuestionMsg struct {
	Round    int `json:"round"`
	Theme    int `json:"theme"`
	Question int `json:"question"`
}

type setScoreMsg struct {
	PlayerID string `json:"playerId"`
	Score    int    `json:"score"`
}

type pauseMsg struct {
	Paused bool `json:"paused"`
}

type judgeMsg struct {
	Correct bool `json:"correct"`
}

type bidMsg struct {
	Amount int `json:"amount"`
}

type pullSwipeMsg struct {
	Take bool `json:"take"`
}

type answerMsg struct {
	Text string `json:"text"`
}

type emoteMsg struct {
	Emote string `json:"emote"`
}

type assignSecretMsg struct {
	PlayerID string `json:"playerId"`
}

// mediaSyncMsg — ведущий перемотал, поставил на паузу или запустил
// видео/аудио вопроса на своём экране; передаётся дальше на табло.
type mediaSyncMsg struct {
	Playing bool    `json:"playing"`
	Time    float64 `json:"time"`
}

type mediaSyncOutMsg struct {
	Type    string  `json:"type"`
	Playing bool    `json:"playing"`
	Time    float64 `json:"time"`
}

// stateMsg — исходящее сообщение с актуальным снимком игры, рассылается
// каждому клиенту индивидуально (вид зависит от его роли, см. view.go).
type stateMsg struct {
	Type string   `json:"type"`
	Game GameView `json:"game"`
}

type errorMsg struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}
