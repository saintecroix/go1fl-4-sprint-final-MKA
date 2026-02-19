package daysteps

import (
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

func parsePackage(data string) (int, time.Duration, error) {
	newData := strings.Split(data, ",")
	if len(newData) != 2 {
		return 0, 0, fmt.Errorf("invalid input data")
	}

	stepCount, err := strconv.Atoi(newData[0])
	if err != nil {
		return 0, 0, err
	}
	if stepCount <= 0 {
		return 0, 0, fmt.Errorf("steps convertation error")
	}

	dataTime, err := time.ParseDuration(newData[1])
	if err != nil {
		return 0, 0, err
	}
	if dataTime <= 0 {
		return 0, 0, fmt.Errorf("invalid input data")
	}

	return stepCount, dataTime, nil
}

func DayActionInfo(data string, weight, height float64) string {
	stepCount, dataTime, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	distance := float64(stepCount) * stepLength / mInKm

	caloriesBurned, err := spentcalories.WalkingSpentCalories(stepCount, weight, height, dataTime)
	if err != nil {
		log.Println(err)
		return ""
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", stepCount, distance, caloriesBurned)
	return result
}
