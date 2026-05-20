package learn

import "fmt"

// 有了数据，就要有装数据的东西，这就是数据结构
// 线性的数据结构，长度不可变的是数组，可变的是切片
// 非线性的就是字典

// 数组的声明形式为[N]T，就是数组的容量，T就是数据类型
func _() {
	var cat_number [100]int
	for i := range 100 {
		cat_number[i] = i * i
	}

	for i := range len(cat_number) {
		cat_number[i] = i
	}
	// go不允许一个变量声明了又没用，所以用_来承接一下
	_ = cat_number
}

// 切片的声明形式和数组类似，只是没有容量部分，[]T，你需要使用预定义函数append往它里面添加元素，然后使用索引从中取得元素
func _() {
	var cat_fav_foods []string
	cat_fav_foods = append(cat_fav_foods, "fish")
	cat_fav_foods = append(cat_fav_foods, "milk")
	fmt.Printf("cat favorate food is %s", cat_fav_foods[0])
}

// 字典是记录键值映射的数据结构，使用map[T1]T2的形式声明一个字典，T1就是键类型，T2就是值类型，或者使用内置函数make声明一个字典
// 直接 dic["key"]进行取用或者赋值，使用内置函数delete删除键值对
// 字典必须声明+初始化，要不然装不了东西
func _() {
	// 定义
	var cat_info = map[string]string{"location": "四川"}
	var cat_info2 = make(map[string]string)
	// 赋值
	cat_info["name"] = "瓜瓜"
	cat_info2["age"] = "6"
	// 删除
	delete(cat_info, "name")
	_ = cat_info
	_ = cat_info2
}

// 自定义的结构体。go没有java中的对象这种东西，一个struct将所有你想要的数据裹到一起，这里和C里面的结构体是一样的
// 语法是type StructName struct{}定义一个struct，初始化则是StructName {名字:value}
type Animal struct {
	Species string
	Name    string
}

func _() {
	cat := Animal{
		Species: "cat",
		Name:    "cat",
	}

	// 访问结构体中的属性
	_ = cat.Species
	_ = cat.Name
}
