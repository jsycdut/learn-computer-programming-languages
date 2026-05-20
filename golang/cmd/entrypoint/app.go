// 这是注释的写法
package main

//  这是引入外部包，毕竟你不可能所有代码都自己写，我们很多时候都是调包侠
import (
	"fmt"
	"jsy/learn-go/internal/learn"
)

// go语言的main函数，启动入口:w
func main() {
	fmt.Println("ok, 这就是go语言的hello world了！")
	learn.SelfIntroduce()
	learn.CatVocal()
	//learn.Run()
	learn.Run2()
}
