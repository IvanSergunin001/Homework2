package actioninfo

import (
	"log"
	"fmt"
)

type DataParser interface {
	ActionInfo() (string, error)
	Parse(s string) error
}

func Info(dataset []string, dp DataParser) {
	var stringWithInfo string
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil{
			log.Println("текст", err)
			continue
		}

		stringWithInfo, err = dp.ActionInfo()
		if err != nil {
			log.Println("текст", err)
			continue
		}
	}
	fmt.Println(stringWithInfo)
}
