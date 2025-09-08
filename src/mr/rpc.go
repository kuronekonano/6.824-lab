package mr

// mr 包：MapReduce RPC 定义
//
// RPC 定义文件。
//
// 注意：所有字段名必须以大写字母开头，否则 RPC 会失败。

import "os"
import "strconv"

//
// 示例：展示如何声明 RPC 的参数和回复结构体
//

// ExampleArgs 示例 RPC 参数结构体
type ExampleArgs struct {
	X int // 示例整数字段
}

// ExampleReply 示例 RPC 回复结构体
type ExampleReply struct {
	Y int // 示例整数字段
}

// 在此处添加你的 RPC 定义。


// masterSock 生成一个唯一的 UNIX 域套接字名称
// 在 /var/tmp 目录中，供 master 使用。
// 不能使用当前目录，因为 Athena AFS 不支持 UNIX 域套接字。
func masterSock() string {
	s := "/var/tmp/824-mr-" // 基础套接字路径
	s += strconv.Itoa(os.Getuid()) // 添加用户 ID 确保唯一性
	return s // 返回完整的套接字路径
}
