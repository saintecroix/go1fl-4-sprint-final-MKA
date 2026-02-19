package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	newData := strings.Split(data, ",")
	if len(newData) != 3 {
		return 0, "", 0, fmt.Errorf("invalid input data")
	}

	stepCount, err := strconv.Atoi(newData[0])
	if err != nil {
		return 0, "", 0, err
	}
	if stepCount <= 0 {
		return 0, "", 0, fmt.Errorf("invalid input data; steps must be greater than 0")
	}

	action := newData[1]

	actionTime, err := time.ParseDuration(newData[2])
	if err != nil {
		return 0, "", 0, err
	}
	if actionTime <= 0 {
		return 0, "", 0, fmt.Errorf("invalid input data; action duration time must be greater than 0")
	}

	return stepCount, action, actionTime, nil
}

func distance(steps int, height float64) float64 {
	lenSteps := stepLengthCoefficient * height
	result := float64(steps) * lenSteps / mInKm

	return result
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration.Seconds() <= 0 {
		return 0
	}

	curDistance := distance(steps, height)

	avgSpeed := curDistance / duration.Hours()

	return avgSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	message := make([]string, 0)

	steps, action, actionTime, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	message = append(message, fmt.Sprintf("Тип тренировки: %s", action))
	message = append(message, fmt.Sprintf("Длительность: %.2f ч.", actionTime.Hours()))
	message = append(message, fmt.Sprintf("Дистанция: %.2f км.", distance(steps, height)))
	message = append(message, fmt.Sprintf("Скорость: %.2f км/ч", meanSpeed(steps, height, actionTime)))

	kcal := 0.0
	switch action {
	case "Бег":
		kcal, err = RunningSpentCalories(steps, weight, height, actionTime)
		if err != nil {
			log.Println(err)
			return "", err
		}
		message = append(message, fmt.Sprintf("Сожгли калорий: %.2f\n", kcal))
	case "Ходьба":
		kcal, err = WalkingSpentCalories(steps, weight, height, actionTime)
		if err != nil {
			log.Println(err)
			return "", err
		}
		message = append(message, fmt.Sprintf("Сожгли калорий: %.2f\n", kcal))
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	return strings.Join(message, "\n"), err
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration.Seconds() <= 0 {
		return 0, fmt.Errorf("invalid parameters")
	}

	avgSpeed := meanSpeed(steps, height, duration)

	kcal := (weight * avgSpeed * duration.Minutes()) / minInH

	return kcal, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	kcal, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	return kcal * walkingCaloriesCoefficient, nil
}
