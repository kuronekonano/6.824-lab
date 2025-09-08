package mr

import "log"
import "net"
import "os"
import "net/rpc"
import "net/http"

// mr 包：MapReduce Master 实现


// Master MapReduce Master 结构体
// 负责协调 Map 和 Reduce 任务的分配和状态管理
type Master struct {
	// 在此处定义你的字段。

}

// 在此处编写代码 -- worker 调用的 RPC 处理程序。

//
// 示例 RPC 处理程序。
//
// RPC 参数和回复类型在 rpc.go 中定义。
//
// Example 示例 RPC 处理方法
// 展示如何实现一个简单的 RPC 处理函数
func (m *Master) Example(args *ExampleArgs, reply *ExampleReply) error {
	reply.Y = args.X + 1 // 简单的计算示例：输入值加1
	return nil // 返回 nil 表示没有错误
}


//
// 启动一个线程监听来自 worker.go 的 RPC 调用
//
// server 启动 RPC 服务器
// 注册 Master 实例并开始监听 RPC 调用
func (m *Master) server() {
	rpc.Register(m)        // 注册 Master 实例到 RPC 系统
	rpc.HandleHTTP()       // 注册 HTTP 处理器
	//l, e := net.Listen("tcp", ":1234") // TCP 监听示例（已注释）
	sockname := masterSock() // 获取唯一的 UNIX 套接字名称
	os.Remove(sockname)     // 移除可能存在的旧套接字文件
	l, e := net.Listen("unix", sockname) // 创建 UNIX 域套接字监听器
	if e != nil {
		log.Fatal("listen error:", e) // 监听失败时记录错误并退出
	}
	go http.Serve(l, nil)  // 在新的 goroutine 中启动 HTTP 服务
}

//
// main/mrmaster.go 定期调用 Done() 来检查
// 整个作业是否已完成。
//
// Done 检查整个 MapReduce 作业是否已完成
// 返回 true 表示所有任务已完成，false 表示仍在进行中
func (m *Master) Done() bool {
	ret := false // 默认返回 false

	// 在此处编写代码。


	return ret // 返回作业完成状态
}

//
// 创建一个 Master 实例。
// main/mrmaster.go 调用此函数。
// nReduce 是要使用的 reduce 任务数量。
//
// MakeMaster 创建并初始化一个 Master 实例
// files: 要处理的输入文件列表
// nReduce: reduce 任务的数量
// 返回: 初始化好的 Master 指针
func MakeMaster(files []string, nReduce int) *Master {
	m := Master{} // 创建 Master 实例

	// 在此处编写初始化代码。


	m.server() // 启动 RPC 服务器
	return &m  // 返回 Master 指针
}
