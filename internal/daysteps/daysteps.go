package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

var (
	ErrInputData = fmt.Errorf("некорректный формат данных")
)

func parsePackage(data string) (int, time.Duration, error) {
	dataSlice := strings.Split(data, ",")
	if len(dataSlice) != 2 {
		return 0, 0, ErrInputData
	}
	steps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, errors.New("некорректное количество шагов")
	}
	dur, err := time.ParseDuration(dataSlice[1])
	if err != nil {
		return 0, 0, err
	}
	if dur <= time.Duration(0) {
		return 0, 0, errors.New("некорректная продолжительность")
	}
	return steps, dur, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		//		fmt.Println(err)
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		return ""
	}
	distance := (float64(steps) * stepLength) / float64(mInKm)
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return ""
	}

	res := fmt.Sprintf("Количество шагов: %d.\n", steps)
	res += fmt.Sprintf("Дистанция составила %.2f км.\n", distance)
	res += fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories)
	return res
}
