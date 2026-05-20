package learn

import (
	"fmt"
	"time"
)

func run(p string) {
	fmt.Println("run " + p)
}
func Run() {
	go run("hello")
	go run("world")
	fmt.Println("simple run")
	// sleep一下，让协程跑完，要不然这里跑完了但是协程还没跑完，就结束了看不见协程的输出了
	time.Sleep(3 * time.Second)
}

// 很明显不可能用sleep来控制携程跑完我再跑啊，谁知道sleep多少合适，所以用channel
func Run2() {
	// 声明一个channel，装俩整数
	ch := make(chan int, 2)
	// 跑第一个，跑完了往channel里面扔一个数
	go func(p string, ch chan int) {
		fmt.Println(p)
		ch <- 1
	}("hello", ch)

	// 跑第二个，跑完了网channel里面扔一个数
	go func(p string, ch chan int) {
		fmt.Println(p)
		ch <- 1
	}("world", ch)

	// 从channel里面取第一个数，取不到就等
	<-ch
	fmt.Println("第一个执行完毕")
	// 从channel里面取第二个数，取不到就等
	<-ch
	fmt.Println("第二个执行完毕")
	// 取完了，结束
	fmt.Println("let's go")
}
