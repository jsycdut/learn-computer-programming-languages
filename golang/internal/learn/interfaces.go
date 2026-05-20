package learn

import "fmt"

// 使用type X interface来声明一个接口
type HuntingStyle interface {
	hunting() string
}

type IAnimal interface {
	vocalize() string
	name() string
	// 在一个接口里面写另一个接口的名称，意思就是要继承他的所有方法
	HuntingStyle
}

type Kitty struct {
}

// 能实现interface的，只能是struct，你必须实现interface里面的所有方法，才能说你是一个interface的实现
// 比如我这里的Kitty，实现了IAnimal定义的所有方法，后面我就可以用Kitty给IAnimal的变量赋值
func (a Kitty) hunting() string {
	return "bite"
}

func (a Kitty) vocalize() string {
	return "喵喵喵"
}

func (a Kitty) name() string {
	return "小猫咪"
}

func T() {
	// 你要声明一个interface的对象，给他赋值的那个结构体就必须有这个interface的所有方法
	var animal IAnimal = Kitty{}

	// 如何判断一个struct是否实现了interface
	v, ok := animal.(IAnimal)
	if ok {
		fmt.Println(v.name())
		fmt.Println(v.vocalize())
		fmt.Println(v.hunting())
	}
}

// 最牛逼的一个东西就是空接口 interface{}，可以用any替代
var n interface{} = 3
var m any = 3

// interface除了定义方法，还可以定义数据类型的集合，比如下面这里用到的泛型
type Ordered interface {
	// ~意思是本质为int8的类型，就是说某个别名它实际上是int8，也认
	// | 的意思是或者，理解为任意其中一个就行
	~int8 | ~int16 | ~int32 | ~int64
	// 你甚至还可以再定义方法，但是这个场景不适合，因为int8里面不会有m
	// m() string
}

// T就是泛型了，其实就是参数带个标识它自己是谁的类型符号
func max[T Ordered](s [3]T) T {
	if s[0] > s[1] && s[0] > s[2] {
		return s[0]
	}

	if s[1] > s[0] && s[1] > s[2] {
		return s[1]
	}
	return s[2]
}

func test_m() {
	m := max([3]int8{1, 2, 3})
	fmt.Println(m)
}
