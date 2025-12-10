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

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		err := errors.New("incorrect number of steps when counting calories while walking")
		return 0, err
	}

	if duration <= 0 {
		err := errors.New("incorrect time when counting calories while walking")
		return 0, err
	}

	if weight <= 0.0 {
		err := errors.New("incorrect weight when counting calories while walking")
		return 0, err
	}

	if height <= 0.0 {
		err := errors.New("incorrect height when counting calories while walking")
		return 0, err
	}

	avgSpeed := MeanSpeed(steps, height, duration)
	calories := (weight * avgSpeed * duration.Minutes()) / minInH

	return calories * walkingCaloriesCoefficient, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		err := errors.New("incorrect number of steps when counting calories while walking")
		return 0, err
	}

	if duration <= 0 {
		err := errors.New("incorrect time when counting calories while walking")
		return 0, err
	}

	if weight <= 0.0 {
		err := errors.New("incorrect weight when counting calories while walking")
		return 0, err
	}

	if height <= 0.0 {
		err := errors.New("incorrect height when counting calories while walking")
		return 0, err
	}

	avgSpeed := MeanSpeed(steps, height, duration)
	calories := (weight * avgSpeed * duration.Minutes()) / minInH

	return calories, nil

}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if steps <= 0 {
		return 0
	}

	if duration <= 0 {
		return 0
	}

	distanceKm := Distance(steps, height)
	durationHours := float64(duration.Hours())
	if durationHours <= 0 {
		return 0
	}

	speed := distanceKm / durationHours

	return speed
}

func Distance(steps int, height float64) float64 {

	stepLength := height * stepLengthCoefficient
	distanceKm := (stepLength * float64(steps)) / mInKm
	return distanceKm

}
