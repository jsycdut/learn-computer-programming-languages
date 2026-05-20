package learn

import "fmt"

// 函数是go语言中的一等公民，还有一个叫做方法的东西，其实也是函数
// 一等公民的意思就是任何类型可以出现的地方，函数就可以出现，比如函数就可以作为返回值

// 这里就是定义函数times，函数接收一个入参n，然后返回一个函数，这就是所谓的返回函数的函数
func times(n int) func(input int) int {
	return func(input int) int {
		return n * input
	}
}

func do_it() {
	m := times(8)
	fmt.Println(m(33))
}

// defer就是推迟执行，说实话这个有毛用？我直接顺序写在代码后面位置不行？
func defer_test() {
	defer do_it()
	fmt.Println("这一句要比前面定义的defer的函数先执行")
}

// 方法，要和结构体一起用，它的意思是我是一个函数，但是我是属于某个结构体的，你不能乱调用我，你必须拿着一个指定结构体的实例才能调用我
type Cat struct {
	Name string
}

// 说明这是一个Cat才能调用的方法
/**
go语言的另一种注释
*/
func (c Cat) vocalize() string {
	return "喵喵喵，我是一只小猫猫"
}

func CatVocal() {
	// 定义一个结构体
	cat := Cat{Name: "瓜瓜"}
	// 通过这个结构体去调用方法
	fmt.Println("gogogo")
	fmt.Println(cat.vocalize())
}
