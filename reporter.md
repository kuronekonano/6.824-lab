# 6.824 Distributed Systems Project Analysis

## 项目概述
6.824 是 MIT 的分布式系统课程项目，包含多个实验模块，主要实现分布式系统的核心组件，包括 MapReduce、Raft 共识算法、分布式键值存储等。

## 项目结构

### 主要目录结构
```
6.824/
├── Makefile          # 构建和提交脚本
├── src/              # 源代码目录
│   ├── kvraft/       # 基于 Raft 的键值存储
│   ├── labgob/       # 自定义 Gob 编码器（RPC 序列化）
│   ├── labrpc/       # 自定义 RPC 框架（模拟网络环境）
│   ├── main/         # 主程序入口
│   ├── models/       # 数据模型
│   ├── mr/           # MapReduce 实现
│   ├── mrapps/       # MapReduce 应用示例
│   ├── porcupine/    # 线性一致性检查工具
│   ├── raft/         # Raft 共识算法实现
│   ├── shardkv/      # 分片键值存储
│   └── shardmaster/  # 分片管理服务
```

## 核心模块分析

### 1. MapReduce 系统 (mr/)
- **master.go**: MapReduce 主节点，协调任务分配和状态管理
- **worker.go**: 工作节点，执行 map 和 reduce 任务
- **rpc.go**: RPC 通信协议定义

### 2. Raft 共识算法 (raft/)
- **raft.go**: Raft 核心实现，包括领导选举、日志复制
- **persister.go**: 持久化存储
- **util.go**: 工具函数
- **test_test.go**: 完整的测试套件

### 3. 键值存储系统 (kvraft/)
- **server.go**: 基于 Raft 的键值存储服务器
- **client.go**: 客户端接口
- **common.go**: 共享数据结构
- **config.go**: 测试配置

### 4. 分片系统 (shardkv/, shardmaster/)
- 实现分片键值存储和分片管理
- 支持动态分片重新分配

### 5. 工具库
- **labrpc/**: 模拟网络环境的 RPC 框架，支持消息丢失、延迟等
- **labgob/**: 安全的 Gob 编码器，检查字段命名规范
- **porcupine/**: 线性一致性验证工具

## 代码特点

### 1. 并发安全
- 大量使用 `sync.Mutex` 进行并发控制
- 原子操作 `sync/atomic` 用于状态标记

### 2. 测试驱动
- 每个模块都有完整的测试套件
- 测试覆盖网络分区、节点故障等场景
- 使用配置对象管理测试环境

### 3. 模块化设计
- 清晰的接口分离：Raft 作为底层共识层，KV 存储作为应用层
- 插件式架构：MapReduce 应用通过 .so 文件动态加载

### 4. 错误处理
- 完善的错误检测和恢复机制
- 网络分区和节点故障的模拟测试

## 构建和测试

项目使用 Makefile 进行构建和测试：
```bash
# 提交特定实验
make lab1      # MapReduce
make lab2a     # Raft 基础
make lab2b     # Raft 日志
make lab3a     # KV 存储
# ... 其他实验
```

## 实验进度
根据文件结构，这是一个完整的 6.824 课程代码库，包含所有实验模块：
- Lab 1: MapReduce
- Lab 2: Raft 共识算法 (2A, 2B, 2C)
- Lab 3: 基于 Raft 的 KV 存储 (3A, 3B)
- Lab 4: 分片 KV 存储 (4A, 4B)

## 技术栈
- **语言**: Go
- **并发**: goroutine, channel, mutex
- **序列化**: Gob (通过 labgob 包装)
- **RPC**: 自定义 labrpc 框架
- **测试**: Go testing 框架

这是一个教学用的分布式系统实现，代码结构清晰，注释完善，适合学习和研究分布式系统原理。