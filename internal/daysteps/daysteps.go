package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	for _, char := range datastring {
		if unicode.IsSpace(char) {
			return errors.New("error with missed")
		}
	}
	parseString := strings.Split(datastring, ",")
	if len(parseString) != 2 {
		return errors.New("little value for parsing")
	}
	steps0 := strings.TrimSpace(parseString[0])
	time0 := strings.TrimSpace(parseString[1])
	parsSteps, err := strconv.Atoi(steps0)
	if err != nil || parsSteps <= 0 {
		return errors.New("steps convert error")
	}
	ds.Steps = parsSteps
	dur, err := time.ParseDuration(time0)
	if err != nil {
		return errors.New("duration convert error")
	}
	if dur <= 0 {
		return errors.New("duration must be greater than zero")
	}
	ds.Duration = dur
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Height)
	calorie, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", errors.New("calculate calorie error")
	}
	infa := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calorie)
	return infa, nil
}
