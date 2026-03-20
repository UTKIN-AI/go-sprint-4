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
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("invalid package format: expected 'steps, activity, duration', got %q", data)
	}

	stepsCount, err := strconv.Atoi(parts[0])         // количество шагов
	if err != nil {
		return 0, "", 0, fmt.Errorf("invalid count value %q: %v", parts[0], err)
	}
	if stepsCount <= 0 {
		return 0, "", 0, fmt.Errorf("stepsCount must be positive %d: %v", stepsCount, err)
	}

	walkDuration, err := time.ParseDuration(parts[2])  // продолжительность активности
	if err != nil {
		return 0, "", 0, fmt.Errorf("invalid duration value %q: %v", parts[2], err)
	}
	if walkDuration <= 0 {
		return 0, "", 0, fmt.Errorf("walkDuration must be positive %d: %v", walkDuration, err)
		
	}
	return stepsCount, parts[1], walkDuration, nil     // parts[1] возвращает вид активности
}
// distance возвращает дистанцию в километрах
func distance(steps int, height float64) float64 {
	lenStep := height * stepLengthCoefficient
	walkDistance := (float64(steps) * lenStep) / mInKm

	return walkDistance
}
// meanSpead возвращает среднюю скорость
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distanceMeters := distance(steps, height)

	return distanceMeters / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	stepsCount, activity, walkDuration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	switch activity {
	case "Бег":
		distanceKmh := distance(stepsCount, height)
		avgSpeed := meanSpeed(stepsCount, height, walkDuration)
		burnCalories, err := RunningSpentCalories(stepsCount, weight, height, walkDuration)
		if err != nil {
			log.Println(err)
			return "", err
		}
		return fmt.Sprintf(
			"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
			activity, walkDuration.Hours(), distanceKmh, avgSpeed, burnCalories), nil
		
		case "Ходьба":
		distanceKmh := distance(stepsCount, height)
		avgSpeed := meanSpeed(stepsCount, height, walkDuration)
		burnCalories, err := WalkingSpentCalories(stepsCount, weight, height, walkDuration)
		if err != nil {
			log.Println(err)
			return "", err
		}
		return fmt.Sprintf(
			"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
			activity, walkDuration.Hours(), distanceKmh, avgSpeed, burnCalories), nil
		
		default:
			return "", fmt.Errorf("неизвестный тип тренировки: %q", activity)
	}
 
}

// RunningSpentCalories возвращает потраченное количество калорий при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("invalid count value: %d (must be > 0)", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weight must be positive, got %.1f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("height must be positive, got %.1f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration must be positive, got %v", duration)
	}

	avgSpeed := meanSpeed(steps, height, duration)
	calories := (weight * avgSpeed * duration.Minutes()) / minInH

	return calories, nil
}

// WalkingSpentCalories возвращает потраченное количество калорий при ходьбе
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("invalid count value: %d (must be > 0)", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weight must be positive, got %.1f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("height must be positive, got %.1f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration must be positive, got %v", duration)
	}

	avgSpeed := meanSpeed(steps, height, duration)
	calories := (weight * avgSpeed * duration.Minutes()) / minInH // вычисляем потраченные калории
	walkingCalories := calories * walkingCaloriesCoefficient      // используя корректирующий коэффицент

	return walkingCalories, nil
}
