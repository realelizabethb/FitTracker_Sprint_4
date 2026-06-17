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
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	halfs := strings.Split(data, ",")
	if len(halfs) != 3 {
		return 0, "", 0, errors.New("неверная строка")
	}
	steps, err := strconv.Atoi(halfs[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("Кол-во шагов не может быть меньше 0")
	}
	activeType := halfs[1]
	long, err := time.ParseDuration(halfs[2])
	if err != nil {
		return 0, "", 0, err
	}
	if long <= 0 {
		return 0, "", 0, errors.New("Время тренировки не должно быть отрицательным")
	}
	return steps, activeType, long, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLen := height * stepLengthCoefficient
	distMetr := stepLen * float64(steps)
	//distKm := distMetr / mInKm
	return distMetr / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0.0
	}
	distKm := distance(steps, height)
	//longInHour := duration.Hours()
	return distKm / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, activeType, long, err := parseTraining(data)
	if err != nil {
		log.Println("Ошибка преобразования строки", err)
		return "", err
	}
	var dist, speed, calorie float64
	switch activeType {
	case "Бег":
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, long)
		calorie, err = RunningSpentCalories(steps, weight, height, long)
		if err != nil {
			log.Println("Не удалось рассчитать калории при беге", err)
			return "", err
		}
	case "Ходьба":
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, long)
		calorie, err = WalkingSpentCalories(steps, weight, height, long)
		if err != nil {
			log.Println("Не удалось рассчитать калории при ходьбе", err)
			return "", err
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	res := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activeType, long.Hours(), dist, speed, calorie)
	return res, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0.0, errors.New("Кол-во шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0.0, errors.New("Вес должен быть больше 0")
	}
	if height <= 0 {
		return 0.0, errors.New("Рост должен быть больше 0")
	}
	if duration <= 0 {
		return 0.0, errors.New("Время активности должно быть больше 0")
	}
	speed := meanSpeed(steps, height, duration)
	//longInMin := duration.Minutes()
	return (weight * speed * duration.Minutes()) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0.0, errors.New("Кол-во шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0.0, errors.New("Вес должен быть больше 0")
	}
	if height <= 0 {
		return 0.0, errors.New("Рост должен быть больше 0")
	}
	if duration <= 0 {
		return 0.0, errors.New("Время активности должно быть больше 0")
	}
	speed := meanSpeed(steps, height, duration)
	//longInMin := duration.Minutes()
	allCalorie := (weight * speed * duration.Minutes()) / minInH
	//resultCalorie := allCalorie * walkingCaloriesCoefficient
	return allCalorie * walkingCaloriesCoefficient, nil
}
