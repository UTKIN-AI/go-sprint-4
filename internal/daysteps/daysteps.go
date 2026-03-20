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
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid package format: expected 'count,duration', got %q", data)
	}

	// stepsCount принимает количество шагов
	stepsCount, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid count value %q: %v", parts[0], err)
	}
	if stepsCount <= 0 {
		return 0, 0, fmt.Errorf("stepsCount must be positive, got %d", stepsCount)
	}

	// walkDuration принимает время прогулки
	walkDuration, err := time.ParseDuration(parts[1])
	if err != nil || walkDuration <= 0 {
		return 0, 0, fmt.Errorf("invalid duration value %q: %v", parts[1], err)
	}

	return stepsCount, walkDuration, nil

}

func DayActionInfo(data string, weight, height float64) string {

	stepsCount, walkDuration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if stepsCount <= 0 {
		log.Println("Error in parsePackage: stepsCount must be positive")
		return ""
	}
	if walkDuration <= 0 {
		log.Println("Error in parsePackage: walkDuration must be positive")
		return ""
	}
	// distKm вычисляет дистанцию в километрах
	distKm := (float64(stepsCount) * stepLength) / mInKm

	burnCalories, err := spentcalories.WalkingSpentCalories(stepsCount, weight, height, walkDuration)
	if err != nil {
		log.Println(err)
		return ""
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\n"+
		"Дистанция составила %.2f км.\n"+
		"Вы сожгли %.2f ккал.\n",
		stepsCount, distKm, burnCalories,)


}
