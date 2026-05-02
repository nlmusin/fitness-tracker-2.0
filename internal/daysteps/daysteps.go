package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	data := strings.Split(datastring, ",")
	if len(data) != 2 {
		return fmt.Errorf("invalid data format")
	}
	steps, err := strconv.Atoi(strings.TrimSpace(data[0]))
	if err != nil {
		return fmt.Errorf("invalid steps format")
	}
	duration, err := time.ParseDuration(strings.TrimSpace(data[1]))
	if err != nil {
		return fmt.Errorf("invalid steps format")
	}
	ds.Steps = steps
	ds.Duration = duration
	return nil
}
func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(
		ds.Steps,
		ds.Weight,
		ds.Height,
		ds.Duration,
	)
	if err != nil {
		return "", err
	}
	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.",
		ds.Steps,
		distance,
		calories,
	)
	return result, nil
}
