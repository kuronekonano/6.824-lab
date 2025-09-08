package main

// mrsequential.go：简单的顺序 MapReduce
//
// 运行方式：go run mrsequential.go wc.so pg*.txt

import "fmt"
import "../mr"
import "plugin"
import "os"
import "log"
import "io/ioutil"
import "sort"

// ByKey 用于按键排序
type ByKey []mr.KeyValue

// 实现 sort.Interface 接口
func (a ByKey) Len() int           { return len(a) } // 长度
func (a ByKey) Swap(i, j int)      { a[i], a[j] = a[j], a[i] } // 交换
func (a ByKey) Less(i, j int) bool { return a[i].Key < a[j].Key } // 比较

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: mrsequential xxx.so inputfiles...\n")
		os.Exit(1)
	}

	mapf, reducef := loadPlugin(os.Args[1]) // 加载插件

	// 读取每个输入文件，
	// 传递给 Map 函数，
	// 累积中间 Map 输出
	intermediate := []mr.KeyValue{}
	for _, filename := range os.Args[2:] {
		file, err := os.Open(filename)
		if err != nil {
			log.Fatalf("cannot open %v", filename)
		}
		content, err := ioutil.ReadAll(file)
		if err != nil {
			log.Fatalf("cannot read %v", filename)
		}
		file.Close()
		kva := mapf(filename, string(content)) // 调用 Map 函数
		intermediate = append(intermediate, kva...) // 累积结果
	}

	// 与真实 MapReduce 的一个主要区别是所有的中间数据都在一个地方，intermediate[]，
	// 而不是被分区到 NxM 个桶中

	sort.Sort(ByKey(intermediate)) // 按键排序

	oname := "mr-out-0"
	ofile, _ := os.Create(oname)

	// 对 intermediate[] 中的每个不同键调用 Reduce，
	// 并将结果打印到 mr-out-0
	i := 0
	for i < len(intermediate) {
		j := i + 1
		for j < len(intermediate) && intermediate[j].Key == intermediate[i].Key {
			j++ // 找到相同键的范围
		}
		values := []string{}
		for k := i; k < j; k++ {
			values = append(values, intermediate[k].Value) // 收集值
		}
		output := reducef(intermediate[i].Key, values) // 调用 Reduce 函数

		// 这是 Reduce 输出每行的正确格式
		fmt.Fprintf(ofile, "%v %v\n", intermediate[i].Key, output)

		i = j // 移动到下一个键
	}

	ofile.Close()
}

// loadPlugin 从插件文件加载应用程序的 Map 和 Reduce 函数
// 例如 ../mrapps/wc.so
func loadPlugin(filename string) (func(string, string) []mr.KeyValue, func(string, []string) string) {
	p, err := plugin.Open(filename) // 打开插件
	if err != nil {
		log.Fatalf("cannot load plugin %v", filename)
	}
	xmapf, err := p.Lookup("Map") // 查找 Map 函数
	if err != nil {
		log.Fatalf("cannot find Map in %v", filename)
	}
	mapf := xmapf.(func(string, string) []mr.KeyValue) // 类型断言
	xreducef, err := p.Lookup("Reduce") // 查找 Reduce 函数
	if err != nil {
		log.Fatalf("cannot find Reduce in %v", filename)
	}
	reducef := xreducef.(func(string, []string) string) // 类型断言

	return mapf, reducef
}
