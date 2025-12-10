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

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {

	stepTime := strings.Split(datastring, ",")

	if len(stepTime) != 2 {
		return errors.New("data parsing error")
	}

	count, err := strconv.Atoi(stepTime[0])

	if err != nil {
		return err
	}

	if count <= 0 {
		return errors.New("the number of steps must be greater than zero")
	}

	duration, err := time.ParseDuration(stepTime[1])

	if err != nil {
		return err
	}

	if duration <= 0 {
		return errors.New("duration activity is too short")
	}

	ds.Steps = count
	ds.Duration = duration
	return nil

}

func (ds DaySteps) ActionInfo() (string, error) {

	if ds.Steps <= 0 {
		return "", errors.New("incorrect number of steps")
	}
	if ds.Duration <= 0 {
		return "", errors.New("incorrect time")
	}
	if ds.Weight <= 0 {
		return "", errors.New("incorrect weight")
	}
	if ds.Height <= 0 {
		return "", errors.New("incorrect height")
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	), nil

}
