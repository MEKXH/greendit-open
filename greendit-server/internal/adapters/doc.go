// Package adapters 提供数据访问层的适配器实现
// 负责将领域端口(ports)接口具体化为数据库、缓存、存储等基础设施的实现
//
// 主要包含以下子包：
//   - repository: 数据库仓储实现（GORM）
//   - queue: 消息队列实现（RabbitMQ）
//
// 适配器层遵循依赖倒置原则，不直接依赖内部包，只依赖ports定义的接口
package adapters
