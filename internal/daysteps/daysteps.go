package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

const (
	dataSeparator  = ","
	dataPartsCount = 2
)

// DaySteps содержит данные о дневной прогулке и персональные данные пользователя.
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse разбирает строку формата "339,0h25m" и записывает данные в DaySteps.
// Возвращает ошибку, если формат строки, количество шагов или продолжительность некорректны.
func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, dataSeparator)
	if len(parts) != dataPartsCount {
		return fmt.Errorf("invalid data format: %q", datastring)
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("failed to parse steps: %w", err)
	}
	if steps <= 0 {
		return errors.New("steps must be positive")
	}

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("failed to parse duration: %w", err)
	}
	if duration <= 0 {
		return errors.New("duration must be positive")
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

// ActionInfo возвращает строку с информацией о прогулке: количеством шагов,
// дистанцией и сожженными калориями.
// При ошибке расчета калорий возвращает пустую строку и ошибку.
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("failed to calculate calories: %w", err)
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories,
	), nil
}
