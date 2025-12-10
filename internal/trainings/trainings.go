package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {

	countTrainTime := strings.Split(datastring, ",")

	if len(countTrainTime) != 3 {
		return errors.New("data parsing error")
	}

	steps, err := strconv.Atoi(countTrainTime[0])

	if steps <= 0 {
		return errors.New("incorrect number of steps")
	}

	if err != nil {
		return errors.New("couldn't convert steps")
	}

	trainingType := countTrainTime[1]

	duration, err := time.ParseDuration(countTrainTime[2])

	if duration <= 0 {
		return errors.New("incorrect time")
	}

	if err != nil {
		return errors.New("couldn't parse duration")
	}

	t.Steps = steps
	t.TrainingType = trainingType
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {

	if t.Steps <= 0 {
		return "", errors.New("incorrect number of steps")
	}
	if t.Duration <= 0 {
		return "", errors.New("incorrect time")
	}
	if t.Weight <= 0 {
		return "", errors.New("incorrect weight")
	}
	if t.Height <= 0 {
		return "", errors.New("incorrect height")
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", errors.New("failed to calculate walking calories")
		}
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", errors.New("failed to calculate running calories")
		}
	default:
		return "", errors.New("")
	}

	durationHours := t.Duration.Hours()

	result := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		t.TrainingType,
		durationHours,
		distance,
		speed,
		calories,
	)

	return result, nil

}
