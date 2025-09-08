package mr

import "fmt"
import "log"
import "net/rpc"
import "hash/fnv"

// mr 包：MapReduce Worker 实现


//
// Map 函数返回一个 KeyValue 切片。
//
// KeyValue 键值对结构体
// 用于 Map 函数的输出和 Reduce 函数的输入
type KeyValue struct {
	Key   string // 键
	Value string // 值
}

//
// 使用 ihash(key) % NReduce 来选择每个由 Map 发出的 KeyValue
// 对应的 reduce 任务编号。
//
// ihash 计算键的哈希值
// 用于将键分配到不同的 reduce 任务
func ihash(key string) int {
	h := fnv.New32a()        // 创建 FNV-1a 哈希器
	h.Write([]byte(key))     // 将键写入哈希器
	return int(h.Sum32() & 0x7fffffff) // 返回正整数的哈希值
}


//
// main/mrworker.go 调用此函数。
//
// Worker MapReduce Worker 主函数
// mapf: Map 函数，处理输入文件并生成键值对
// reducef: Reduce 函数，处理相同键的值列表并生成最终结果
func Worker(mapf func(string, string) []KeyValue,
	reducef func(string, []string) string) {

	// 在此处编写 worker 实现代码。

	// 取消注释以发送示例 RPC 到 master。
	// CallExample()

}

//
// 示例函数，展示如何向 master 发起 RPC 调用。
//
// RPC 参数和回复类型在 rpc.go 中定义。
//
// CallExample 示例 RPC 调用函数
// 展示如何向 master 发起 RPC 调用
func CallExample() {

	// 声明参数结构体。
	args := ExampleArgs{}

	// 填充参数。
	args.X = 99 // 设置示例参数值

	// 声明回复结构体。
	reply := ExampleReply{}

	// 发送 RPC 请求，等待回复。
	call("Master.Example", &args, &reply) // 调用 master 的 Example 方法

	// reply.Y 应该是 100。
	fmt.Printf("reply.Y %v\n", reply.Y) // 打印回复结果
}

//
// 向 master 发送 RPC 请求，等待响应。
// 通常返回 true。
// 如果出现问题则返回 false。
//
// call 通用的 RPC 调用函数
// rpcname: RPC 方法名称（格式："Service.Method"）
// args: RPC 参数
// reply: RPC 回复
// 返回: 调用成功返回 true，失败返回 false
func call(rpcname string, args interface{}, reply interface{}) bool {
	// c, err := rpc.DialHTTP("tcp", "127.0.0.1"+":1234") // TCP 连接示例（已注释）
	sockname := masterSock() // 获取 master 套接字名称
	c, err := rpc.DialHTTP("unix", sockname) // 创建 UNIX 域套接字连接
	if err != nil {
		log.Fatal("dialing:", err) // 连接失败时记录错误并退出
	}
	defer c.Close() // 确保连接最终关闭

	err = c.Call(rpcname, args, reply) // 发起 RPC 调用
	if err == nil {
		return true // 调用成功返回 true
	}

	fmt.Println(err) // 打印错误信息
	return false     // 调用失败返回 false
}
