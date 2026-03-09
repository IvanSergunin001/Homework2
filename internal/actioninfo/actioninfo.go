package actioninfo

import (
	"log"
)

type DataParser interface {
	ActionInfo() (string, error)
	Parse(s string) error
}

func Info(dataset []string, dp DataParser) {
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil{
			log.Println("текст", err)
		}

		_, err = dp.ActionInfo()
		if err != nil {
			log.Println("текст", err)
		}
	}
}
