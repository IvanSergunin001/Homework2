package trainings

import (
	"errors"
	"time"
	"strconv"
	"fmt"
	"strings"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
)

var (
	ErrTypeChange = errors.New("Нельзя сменить тип переменной") //
	ErrIncorrectValue = errors.New("Некоректное значение параметра") //
	ErrLen = errors.New("Неправильно количество параметров") //
	ErrEmptyInput = errors.New("Пустой ввод")
	ErrIncorrectSportType = errors.New("неизвестный тип тренировки")
	ErrCalories = errors.New("ошибка внутри функции")
)

type Training struct {
	Steps int 
	TrainingType string 
	Duration time.Duration 
	personaldata.Personal 
}

func (t *Training) Parse(datastring string) (err error) {
	if len(datastring) == 0 {
		return ErrEmptyInput
	}

	if datastring[0] == ' ' {
		return ErrEmptyInput
	}
	words := strings.Fields(datastring)
	
	//Я не знал как определить, разделяется слово пробелом или нет. Поэтому сделал так: если строка с пробелами то она делится по пробелам, но если нет, то по запятым
	if len(words) == 1 {
		wordsReverse := strings.Join(words, "")
		words = strings.Split(wordsReverse, ",")
		if len(words) != 3 {
			return ErrLen
		}
	}

	stepCount, err := strconv.Atoi(words[0])
	if err != nil{
		return fmt.Errorf("ошибка преобразования в число: %w", err)
	}

	if stepCount <= 0 {
		return ErrIncorrectValue
	}

	activityType := words[1]
	
	walkTime, err := time.ParseDuration(words[2]) 
	if err != nil {
		return fmt.Errorf("ошибка преобразования в тип время: %w", err)
	}

	if walkTime <= 0 {
		return ErrIncorrectValue
	}

	t.Steps = stepCount
	t.TrainingType = activityType
	t.Duration = walkTime

	return nil
}

//Доделать
func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	switch t.TrainingType {
	case "Ходьба":
		caloriesCount, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration) 
		if err != nil {
			return "", ErrCalories
		}
		report := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, caloriesCount)
		return report, nil
	case "Бег":
		caloriesCount, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration) 
		if err != nil {
			return "", ErrCalories
		}
		report := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, caloriesCount)
		return report, nil
	default:
		return "", ErrIncorrectSportType
	}
}
