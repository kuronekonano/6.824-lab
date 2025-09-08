package kvraft

const (
	OK             = "OK"             // 操作成功
	ErrNoKey       = "ErrNoKey"       // 键不存在错误
	ErrWrongLeader = "ErrWrongLeader" // 错误的领导者错误
)

type Err string // 错误类型，用于表示操作结果状态

// PutAppendArgs 定义 Put 或 Append 操作的参数
// Put or Append
type PutAppendArgs struct {
	Key   string // 键
	Value string // 值
	Op    string // "Put" 或 "Append"，操作类型
	// You'll have to add definitions here.
	// Field names must start with capital letters,
	// otherwise RPC will break.
}

// PutAppendReply 定义 Put 或 Append 操作的响应
type PutAppendReply struct {
	Err Err // 操作结果状态
}

// GetArgs 定义 Get 操作的参数
type GetArgs struct {
	Key string // 要获取的键
	// You'll have to add definitions here.
}

// GetReply 定义 Get 操作的响应
type GetReply struct {
	Err   Err    // 操作结果状态
	Value string // 获取到的值
}
