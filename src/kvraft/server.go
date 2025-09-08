package kvraft

import (
	"../labgob"
	"../labrpc"
	"log"
	"../raft"
	"sync"
	"sync/atomic"
)

const Debug = 0 // 调试标志，0表示关闭调试输出

// DPrintf 调试输出函数，仅在 Debug > 0 时输出日志
func DPrintf(format string, a ...interface{}) (n int, err error) {
	if Debug > 0 {
		log.Printf(format, a...)
	}
	return
}


// Op 操作结构体，用于表示要执行的操作
// 字段名必须以大写字母开头，否则 RPC 会失败
type Op struct {
	// Your definitions here.
	// Field names must start with capital letters,
	// otherwise RPC will break.
}

// KVServer 键值服务器结构体
type KVServer struct {
	mu      sync.Mutex // 互斥锁，用于保护共享状态
	me      int        // 当前服务器在 servers[] 中的索引
	rf      *raft.Raft // Raft 共识算法实例
	applyCh chan raft.ApplyMsg // Raft 应用消息通道
	dead    int32 // 由 Kill() 设置的死亡标志

	maxraftstate int // 如果日志增长到这个大小就进行快照

	// Your definitions here.
}


// Get 处理 Get 操作的 RPC 调用
func (kv *KVServer) Get(args *GetArgs, reply *GetReply) {
	// Your code here.
}

// PutAppend 处理 Put 或 Append 操作的 RPC 调用
func (kv *KVServer) PutAppend(args *PutAppendArgs, reply *PutAppendReply) {
	// Your code here.
}

// Kill 当 KVServer 实例不再需要时由测试程序调用
// 为了方便，我们提供了设置 rf.dead 的代码（不需要锁）
// 以及 killed() 方法来在长时间运行的循环中测试 rf.dead
// 你也可以添加自己的代码到 Kill() 中
// 你不需要对此做任何事情，但这可能很方便（例如）
// 来抑制来自已 Kill() 实例的调试输出
func (kv *KVServer) Kill() {
	atomic.StoreInt32(&kv.dead, 1) // 设置死亡标志
	kv.rf.Kill() // 杀死 Raft 实例
	// Your code here, if desired.
}

// killed 检查服务器是否已被杀死
func (kv *KVServer) killed() bool {
	z := atomic.LoadInt32(&kv.dead) // 原子加载死亡标志
	return z == 1 // 如果死亡标志为1则返回true
}

// StartKVServer 启动一个 KVServer 实例
// servers[] 包含将通过 Raft 协作形成容错键值服务的一组服务器的端口
// me 是当前服务器在 servers[] 中的索引
// k/v 服务器应通过底层的 Raft 实现存储快照，Raft 应调用 persister.SaveStateAndSnapshot()
// 来原子性地保存 Raft 状态和快照
// 当 Raft 的保存状态超过 maxraftstate 字节时，k/v 服务器应进行快照，
// 以便让 Raft 垃圾回收其日志。如果 maxraftstate 为 -1，则不需要快照
// StartKVServer() 必须快速返回，因此应该为任何长时间运行的工作启动 goroutine
func StartKVServer(servers []*labrpc.ClientEnd, me int, persister *raft.Persister, maxraftstate int) *KVServer {
	// 调用 labgob.Register 注册你想要 Go 的 RPC 库编组/解组的结构体
	labgob.Register(Op{})

	kv := new(KVServer)
	kv.me = me // 设置服务器索引
	kv.maxraftstate = maxraftstate // 设置最大 Raft 状态大小

	// You may need initialization code here.

	kv.applyCh = make(chan raft.ApplyMsg) // 创建应用消息通道
	kv.rf = raft.Make(servers, me, persister, kv.applyCh) // 创建 Raft 实例

	// You may need initialization code here.

	return kv
}
