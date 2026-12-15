package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func validate(steps int, weight, height float64, duration time.Duration) error {
	if steps <= 0 {
		return errors.New("invalid steps")
	}
	if weight <= 0 {
		return errors.New("invalid weight")
	}
	if height <= 0 {
		return errors.New("invalid height")
	}
	if duration <= 0 {
		return errors.New("invalid duration")
	}
	return nil
}

// WalkingSpentCalories возвращает количество калорий, потраченных при ходьбе.
// При некорректных входных параметрах возвращает 0 и ошибку.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	return calories * walkingCaloriesCoefficient, nil
}

// RunningSpentCalories возвращает количество калорий, потраченных при беге.
// При некорректных входных параметрах возвращает 0 и ошибку.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if err := validate(steps, weight, height, duration); err != nil {
		return 0, err
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	return (weight * meanSpeed * duration.Minutes()) / minInH, nil
}

// MeanSpeed возвращает среднюю скорость в км/ч.
// Если шаги или продолжительность не положительные, возвращает 0.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

// Distance возвращает дистанцию в километрах по количеству шагов и росту в метрах.
func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}
