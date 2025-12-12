//go:build !solution

package quiz

import (
	"context"
)

// Engine реализует QuizEngine.
type Engine struct {
	// TODO: добавьте необходимые поля
}

// NewEngine создаёт новый QuizEngine.
func NewEngine() *Engine {
	return &Engine{}
}

// LoadQuiz парсит JSON и создаёт квиз.
func (e *Engine) LoadQuiz(data []byte) (*Quiz, error) {
	panic("not implemented")
}

// StartRun создаёт новый запуск квиза.
func (e *Engine) StartRun(ctx context.Context, quiz *Quiz) (*QuizRun, error) {
	panic("not implemented")
}

// JoinRun добавляет участника в запуск квиза.
func (e *Engine) JoinRun(ctx context.Context, runID string, participant *Participant) error {
	panic("not implemented")
}

// GetParticipantCount возвращает текущее количество участников.
func (e *Engine) GetParticipantCount(runID string) int {
	panic("not implemented")
}

// StartQuiz запускает квиз.
func (e *Engine) StartQuiz(ctx context.Context, runID string) (<-chan QuizEvent, error) {
	panic("not implemented")
}

// SubmitAnswer регистрирует ответ участника.
func (e *Engine) SubmitAnswer(ctx context.Context, runID string, participantID int64, questionIdx int, answerIdx int) error {
	panic("not implemented")
}

// SubmitAnswerByLetter регистрирует ответ участника по букве.
func (e *Engine) SubmitAnswerByLetter(ctx context.Context, runID string, participantID int64, letter string) error {
	panic("not implemented")
}

// GetCurrentQuestion возвращает текущий номер вопроса.
func (e *Engine) GetCurrentQuestion(runID string) int {
	panic("not implemented")
}

// GetResults возвращает результаты квиза.
func (e *Engine) GetResults(runID string) (*QuizResults, error) {
	panic("not implemented")
}

// ExportCSV экспортирует результаты в CSV.
func (e *Engine) ExportCSV(runID string) ([]byte, error) {
	panic("not implemented")
}

// GetRun возвращает запуск по ID.
func (e *Engine) GetRun(runID string) (*QuizRun, error) {
	panic("not implemented")
}
