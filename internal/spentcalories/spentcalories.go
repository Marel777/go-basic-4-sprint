package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	//	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// Предельные константы
const (
	minHeight   = 0.5                           // Минимальный рост
	maxHeight   = 3.0                           // Максимальный рост
	minSteps    = 0                             // Минимальное количество шагов
	maxSteps    = 100000                        // Максимальное количество шагов
	minWeight   = 10.0                          // Минимальный вес
	maxWeight   = 300.0                         // Максимальный вес
	minDuration = time.Duration(0)              // Минимальная продолжительность
	maxDuration = time.Duration(24 * time.Hour) // Максимальная продолжительность 1 день
)

// Возможные типы тренировки
const (
	activityWalking = "Ходьба"
	activityRunning = "Бег"
)

// Ошибки
var (
	ErrStepCount = fmt.Errorf("количество шагов должно быть между %d и %d", minSteps, maxSteps)
	ErrDuration  = fmt.Errorf("продолжительность должна быть между %s и %s", minDuration, maxDuration)
	ErrWeight    = fmt.Errorf("вес должен быть между %.2f и %.2f", minWeight, maxWeight)
	ErrHeight    = fmt.Errorf("рост должен быть между %.2f и %.2f", minHeight, maxHeight)
	ErrActivity  = fmt.Errorf("неизвестный тип тренировки")
	ErrInputData = fmt.Errorf("некорректный формат данных")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	dataSlice := strings.Split(data, ",")
	if len(dataSlice) != 3 {
		return 0, "", 0, ErrInputData
	}
	stepCount, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return 0, "", 0, err
	}
	if stepCount <= minSteps || stepCount >= maxSteps {
		return 0, "", 0, ErrStepCount
	}
	walkDuration, err := time.ParseDuration(dataSlice[2])
	if err != nil {
		return 0, "", 0, err
	}
	if walkDuration <= minDuration || walkDuration >= maxDuration {
		return 0, "", 0, ErrDuration
	}
	activity := dataSlice[1]
	if activity != activityWalking && activity != activityRunning {
		return 0, "", 0, ErrActivity
	}
	return stepCount, activity, walkDuration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	walkLength := float64(steps) * stepLength
	return walkLength / float64(mInKm)
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= minDuration {
		return 0
	}
	if steps <= minSteps {
		return 0
	}
	distance := distance(steps, height)
	return distance / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	var calories float64
	switch activity {
	case activityWalking:
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case activityRunning:
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	distance := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	res := fmt.Sprintf("Тип тренировки: %s\n", activity)
	res = res + fmt.Sprintf("Длительность: %.2f ч.\n", duration.Hours())
	res = res + fmt.Sprintf("Дистанция: %.2f км.\n", distance)
	res = res + fmt.Sprintf("Скорость: %.2f км/ч\n", speed)
	res = res + fmt.Sprintf("Сожгли калорий: %.2f\n", calories)
	return res, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= minSteps || steps >= maxSteps {
		return 0, ErrStepCount
	}
	if weight <= minSteps || weight >= maxSteps {
		return 0, ErrWeight
	}
	if height <= minHeight || height >= maxHeight {
		return 0, ErrHeight
	}
	if duration <= minDuration || duration >= maxDuration {
		return 0, ErrDuration
	}
	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * speed * durationInMinutes) / float64(minInH)
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	calories = calories * walkingCaloriesCoefficient
	return calories, nil
}
