package spentenergy

import (
	"time"
	"errors"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

var ErrIncorrectValue = errors.New("Неправильное значение переменной")

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, ErrIncorrectValue
	}
	
	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	caloriesCount := (weight * meanSpeed * durationInMinutes) / minInH
	return caloriesCount * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, ErrIncorrectValue
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	return ((weight * meanSpeed * durationInMinutes) / minInH), nil 
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0.0
	}
	totalStepLenth := Distance(steps, height)
	durationHours := duration.Hours()
	meanSpeed := totalStepLenth / durationHours
	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	stepLenth := height * stepLengthCoefficient
	totalStepLenth := (float64(steps) * stepLenth) / float64(mInKm)
	return totalStepLenth
}
