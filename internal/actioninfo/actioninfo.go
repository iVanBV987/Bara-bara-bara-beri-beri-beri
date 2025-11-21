package actioninfo

import (
	"fmt"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, val := range dataset {
		err := dp.Parse(val)
		if err != nil {
			fmt.Println("Parse err")
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Println("error receiving inf:", err)
			continue
		}
		fmt.Println(info)
	}
}
