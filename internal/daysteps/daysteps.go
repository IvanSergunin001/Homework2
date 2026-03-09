package daysteps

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

type DaySteps struct {
	Steps int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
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
		if len(words) != 2 {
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
	
	walkTime, err := time.ParseDuration(words[1]) 
	if err != nil {
		return fmt.Errorf("ошибка преобразования в тип время: %w", err)
	}

	if walkTime <= 0 {
		return ErrIncorrectValue
	}

	ds.Steps = stepCount
	ds.Duration = walkTime

	return nil
}

//Доделать
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	caloriesCount, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil{
		return "", ErrCalories
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, caloriesCount)
	return result, nil
}
