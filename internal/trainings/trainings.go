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
	parseString := strings.Split(datastring, ",")
	if len(parseString) != 3 {
		return errors.New("little value for parsing")
	}
	steps0 := strings.TrimSpace(parseString[0])
	t.TrainingType = strings.TrimSpace(parseString[1])
	time0 := strings.TrimSpace(parseString[2])
	parsSteps, err := strconv.Atoi(steps0)
	if err != nil || parsSteps <= 0 {
		return errors.New("steps convert error")
	}
	t.Steps = parsSteps
	dur, err := time.ParseDuration(time0)
	if err != nil || dur <= 0 {
		return errors.New("duration convert error")
	}
	t.Duration = dur
	return nil
}

func (t Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, float64(t.Height))
	avgSpeed := spentenergy.MeanSpeed(t.Steps, float64(t.Height), t.Duration)

	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, float64(t.Weight), float64(t.Height), t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, float64(t.Weight), float64(t.Height), t.Duration)
	default:
		return "", errors.New("unknown type of training")
	}
	if err != nil {
		return "", err
	}
	information := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, avgSpeed, calories)
	return information, nil
}
