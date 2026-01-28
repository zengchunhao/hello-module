package two

import "github.com/zengchunhao/hello-module/internal/four"

func HelloTwo() string {
	return "Hello Of Two" + ":" + four.HelloFour()
}
