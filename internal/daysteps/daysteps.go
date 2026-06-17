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

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	halfs := strings.Split(data, ",")
	if len(halfs) != 2 {
		return 0, 0, errors.New("неверная строка")
	}
	steps, err := strconv.Atoi(halfs[0])
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, errors.New("Кол-во шагов меньше 0")
	}
	long, err := time.ParseDuration(halfs[1])
	if err != nil {
		return 0, 0, err
	}
	if long <= 0 {
		return 0, 0, errors.New("Продолжительность тренировки не должна быть меньше 0")
	}
	return steps, long, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, long, err := parsePackage(data)
	if err != nil {
		log.Println("Ошибка преобразования:", err)
		return ""
	}
	if steps <= 0 {
		return ""
	}
	distMetr := stepLength * float64(steps)
	distKm := distMetr / mInKm
	calorie, err := spentcalories.WalkingSpentCalories(steps, weight, height, long)
	if err != nil {
		log.Println("Не получилось рассчитать калории", err)
		return ""
	}
	res := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distKm, calorie)
	return res
}
