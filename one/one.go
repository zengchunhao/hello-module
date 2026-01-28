package one

import "github.com/zengchunhao/hello-module/internal/three"

func HelloOne() string {
	return "Hello Of One" + ":" + three.HelloThree()
}
