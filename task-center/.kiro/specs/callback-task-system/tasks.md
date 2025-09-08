# 实施计划

## 📊 项目进度总览 (更新时间: 2025-09-08)

### 🎯 整体完成度: 75%

| 阶段 | 状态 | 完成度 | 说明 |
|------|------|--------|------|
| 第一阶段：基础架构搭建 | ✅ 已完成 | 100% | 数据库设计、模型定义、配置管理、仓储层 |
| 第二阶段：核心业务组件 | ✅ 已完成 | 100% | Asynq集成、HTTP回调执行器、业务服务、重试机制 |
| 第三阶段：API接口和中间件 | ✅ 已完成 | 100% | RESTful API、参数验证中间件、API集成测试 |
| 第四阶段：监控告警和运维 | 🔄 进行中 | 33% | 基础监控已完成，告警系统和数据清理待实现 |
| 第五阶段：部署和文档 | 🔄 进行中 | 40% | 配置文件和迁移脚本已完成，容器化部署待实现 |

### 🚀 核心功能状态

#### ✅ 已完成的核心功能
- **完整的任务管理系统**: 创建、查询、取消、列表等CRUD操作
- **HTTP回调执行器**: 支持网络时序测量、响应验证、重试逻辑
- **Asynq任务队列**: Redis后端、任务调度、状态管理
- **数据库设计**: MySQL表结构、索引优化、迁移脚本
- **RESTful API**: 完整的HTTP接口，支持JSON请求/响应
- **参数验证中间件**: 请求参数验证、统一错误处理、安全检查
- **API集成测试**: 完整的接口功能验证、测试工具和脚本
- **健康检查**: MySQL、Redis、Asynq、调度器状态监控
- **基础监控**: 任务统计、系统资源指标

#### 🔄 进行中的功能
- **告警系统**: 邮件、钉钉通知
- **数据清理服务**: 定时清理执行日志

#### ⏳ 待实现的功能
- **Prometheus监控**: 详细的业务和系统指标
- **容器化部署**: Dockerfile、docker-compose
- **项目文档**: README、API文档、运维手册

### 🎉 重要里程碑
- **2025-09-08**: 项目可编译运行，核心功能完整 ✅
- **2025-09-08**: 完成第三阶段：API接口和中间件 ✅
- **预计 2025-09-10**: 完成监控告警系统
- **预计 2025-09-12**: 完成容器化部署和文档
- **预计 2025-09-15**: 项目正式发布

### 🔧 技术实现亮点

#### 架构设计
- **微服务架构**: 基于go-zero框架，支持高并发和水平扩展
- **分层设计**: Repository-Service-Handler三层架构，职责清晰
- **接口抽象**: 所有核心组件都定义了接口，便于测试和扩展

#### 核心技术特性
- **任务队列**: Asynq + Redis，支持任务优先级、延时执行、重试机制
- **HTTP回调**: 自定义HTTP客户端，支持网络时序测量、连接池管理
- **状态机**: 任务状态转换验证，确保数据一致性
- **重试策略**: 支持自定义重试间隔或指数退避算法
- **并发安全**: 使用sync包和context确保并发操作安全
- **优雅关闭**: 支持信号处理和资源清理

#### 数据存储优化
- **MySQL设计**: JSON字段存储复杂数据，合理的索引设计
- **连接池**: 数据库连接池配置，支持健康检查
- **Redis缓存**: 任务队列和缓存分离，提高性能
- **事务处理**: 关键操作使用数据库事务保证一致性

#### 监控和运维
- **健康检查**: 多维度组件状态监控
- **指标收集**: 任务统计、系统资源、性能指标
- **日志记录**: 结构化日志，支持链路追踪
- **配置管理**: YAML配置文件，支持环境变量覆盖

- [-] 1. 完善测试用例覆盖所有需求场景
  - [x] 1.1 任务创建和管理测试用例
    - 测试POST /api/v1/tasks创建任务，验证返回201状态码和任务ID
    - 测试无效回调URL创建任务，验证返回400错误和具体错误信息
    - 测试无效重试间隔配置，验证参数验证逻辑和错误响应
    - 测试任务创建时的参数边界值验证（空字符串、超长URL等）
    - 测试并发创建任务的线程安全性
    - _需求: 1.1, 1.2, 1.3, 1.4, 1.5_
  
  - [ ] 1.2 重试间隔配置测试用例
    - 测试多个重试间隔配置的任务执行顺序和时间准确性
    - 测试重试间隔用完后任务标记为失败的状态转换
    - 测试空重试间隔配置只执行一次的逻辑
    - 测试重试间隔格式验证（支持s、m、h等时间单位）
    - 测试重试间隔的最大值和最小值限制
    - _需求: 2.1, 2.2, 2.3, 2.4_
  
  - [ ] 1.3 HTTP回调执行测试用例
    - 测试定时回调HTTP请求发送的准确性和载荷传递
    - 测试回调超时处理和错误记录的完整性
    - 测试回调成功状态记录和日志存储
    - 测试不同HTTP方法的回调支持（POST、PUT等）
    - 测试回调请求头的自定义配置
    - 测试大载荷数据的回调处理
    - _需求: 3.1, 3.2, 3.3, 3.4, 3.5_
  
  - [ ] 1.4 回调响应处理测试用例
    - 测试200状态码停止重试的逻辑正确性
    - 测试204和特定响应体停止重试的判断逻辑
    - 测试5xx状态码继续重试的策略执行
    - 测试4xx客户端错误停止重试的处理
    - 测试网络异常和连接超时的重试处理
    - 测试响应体解析和业务逻辑判断
    - _需求: 4.1, 4.2, 4.3, 4.4_
  
  - [ ] 1.5 任务状态查询测试用例
    - 测试GET /api/v1/tasks/{id}返回任务状态的准确性
    - 测试查询执行历史记录的完整性和排序
    - 测试查询不存在任务返回404的错误处理
    - 测试查询下次执行时间的计算准确性
    - 测试任务列表查询的分页和过滤功能
    - 测试高并发查询的性能和数据一致性
    - _需求: 5.1, 5.2, 5.3, 5.4_
  
  - [ ] 1.6 任务取消测试用例
    - 测试DELETE /api/v1/tasks/{id}取消任务的状态更新
    - 测试取消不存在任务返回404的错误处理
    - 测试取消已完成任务的错误处理和状态验证
    - 测试取消正在执行任务的中断处理
    - 测试取消任务后Asynq队列的同步清理
    - _需求: 6.1, 6.2, 6.3, 6.4_
  
  - [ ] 1.7 系统可靠性测试用例
    - 测试系统重启后任务恢复的完整性和准确性
    - 测试高负载下任务调度的性能和稳定性
    - 测试数据库连接异常的错误处理和恢复机制
    - 测试任务执行异常的日志记录和告警触发
    - 测试Redis连接异常对任务调度的影响
    - 测试系统资源耗尽时的降级处理
    - _需求: 7.1, 7.2, 7.3, 7.4_
  
  - [ ] 1.8 告警系统测试用例
    - 测试任务失败率超阈值触发告警的准确性
    - 测试回调超时率过高触发告警的时机
    - 测试系统资源异常触发告警的监控精度
    - 测试数据库连接异常触发告警的响应速度
    - 测试任务调度异常触发告警的覆盖范围
    - 测试插件化告警处理器的扩展性和配置
    - 测试未配置告警时记录日志的备用机制
    - _需求: 9.1, 9.2, 9.3, 9.4, 9.5, 9.6, 9.7_
  
  - [ ] 1.9 数据清理测试用例
    - 测试执行日志按保留时长清理的准确性和完整性
    - 测试定时清理任务执行的调度准确性
    - 测试清理操作日志记录的详细程度
    - 测试清理失败告警的触发条件和内容
    - 测试不同数据类型独立清理配置的隔离性
    - 测试清理操作不影响正常业务的并发安全
    - 测试大数据量清理的性能和内存控制
    - _需求: 10.1, 10.2, 10.3, 10.4, 10.5, 10.6, 10.7_

- [ ] 2. 完善统计指标的实现细节
  - [ ] 2.1 Prometheus监控指标设计和实现
    - 设计MetricsCollector接口和PrometheusMetricsCollector实现
    - 实现任务相关指标：task_total_counter、task_success_counter、task_failed_counter
    - 实现任务执行时间直方图：task_duration_histogram（包含P50、P95、P99分位数）
    - 实现任务状态Gauge指标：active_tasks_gauge、pending_tasks_gauge
    - 配置指标标签体系：task_type、status、retry_count、callback_host等
    - 实现指标注册和初始化逻辑
    - 编写指标收集器的单元测试
    - _需求: 8.1, 8.5_
  
  - [ ] 2.2 回调性能指标实现
    - 实现回调请求计数器：callback_total_counter、callback_success_counter
    - 实现回调响应时间直方图：callback_duration_histogram
    - 实现回调超时和错误计数器：callback_timeout_counter、callback_error_counter
    - 实现按URL域名分组的性能统计和标签维度
    - 实现回调重试次数直方图：callback_retries_histogram
    - 实现回调成功率和错误率的实时计算逻辑
    - 编写回调指标的集成测试
    - _需求: 8.2, 8.4_
  
  - [ ] 2.3 系统资源指标实现
    - 实现CPU使用率监控：cpu_usage_gauge（支持多核CPU统计）
    - 实现内存使用率监控：memory_usage_gauge（堆内存、栈内存、GC统计）
    - 实现Goroutine数量监控：goroutine_count_gauge（包含泄漏检测）
    - 实现数据库连接池监控：db_connections_gauge（活跃、空闲连接数）
    - 实现Redis连接状态监控：redis_connection_gauge
    - 实现系统资源采集的定时任务和异常处理
    - 编写系统指标的性能测试
    - _需求: 8.3_
  
  - [ ] 2.4 业务指标聚合和计算
    - 实现MetricsCalculator计算器，支持滑动窗口统计
    - 实现任务成功率和失败率的实时计算（支持不同时间窗口）
    - 实现平均执行时间的加权计算和趋势分析
    - 实现活跃任务数和待执行任务数的实时统计
    - 实现任务吞吐量的时间序列统计（TPS、QPS等）
    - 实现异常任务的分类统计（按错误类型、回调域名等）
    - 实现指标数据的预聚合和缓存机制
    - 编写业务指标计算的准确性测试
    - _需求: 8.1, 8.4_
  
  - [ ] 2.5 指标数据存储和查询优化
    - 设计时序数据库表结构：metrics表（name、labels、value、timestamp）
    - 实现TimeSeriesStorage存储接口和批量写入优化
    - 实现指标数据的压缩存储和自动归档策略
    - 实现指标查询的Redis缓存机制和缓存失效策略
    - 实现指标数据的实时聚合和预计算任务
    - 实现指标数据的分区和索引优化
    - 实现指标数据的清理和保留策略
    - 编写存储性能和查询优化的基准测试
    - _需求: 8.1, 8.2, 8.3, 8.4, 8.5_
  
  - [ ] 2.6 实时指标更新和事件驱动
    - 实现RealTimeMetricsUpdater实时指标更新器
    - 设计MetricEvent事件体系和EventBus事件总线
    - 实现任务生命周期事件的指标更新（创建、执行、完成、失败）
    - 实现回调执行事件的指标更新（请求、响应、超时、重试）
    - 实现指标更新的批量处理和异步队列
    - 实现指标更新的错误处理和重试机制
    - 编写实时指标更新的并发安全测试
    - _需求: 8.1, 8.2, 8.4_
  
  - [ ] 2.7 指标可视化和告警集成
    - 设计Grafana仪表板模板和图表配置
    - 实现指标数据的HTTP API接口（/api/v1/metrics）
    - 实现指标阈值监控和告警规则配置
    - 集成Prometheus AlertManager告警通知
    - 实现指标异常检测和自动告警触发
    - 实现指标数据的导出和备份功能
    - 编写指标可视化和告警的端到端测试
    - _需求: 8.5, 9.1, 9.2, 9.3, 9.4, 9.5_

## 详细实施步骤

### 第一阶段：基础架构搭建 ✅ 已完成

- [x] 1.1 扩展数据模型和业务验证 ✅
  - 基于goctl生成的模型添加业务验证函数
  - 实现回调URL格式验证和重试间隔配置验证
  - 添加JSON标签和自定义序列化方法
  - 编写模型单元测试
  - _需求: 1.2, 1.3, 2.1_

- [x] 1.2 扩展TaskRepository数据访问层 ✅
  - 基于goctl生成的基础CRUD方法，添加业务查询方法
  - 实现ListByStatus、ListPendingTasks等业务查询接口
  - 编写数据访问层单元测试，使用sqlmock模拟数据库
  - _需求: 1.1, 5.1, 5.3, 6.1_

### 第二阶段：核心业务组件实现 ✅ 已完成

- [x] 2.1 Asynq任务队列集成 ✅
  - 实现Asynq Redis连接配置和客户端初始化
  - 配置Asynq服务器，设置队列优先级和并发数
  - 编写AsynqTaskManager接口，包含EnqueueTask、CancelTask等方法
  - 实现回调任务处理器和任务载荷定义
  - _需求: 7.1, 7.2, 1.1, 6.1, 6.2, 3.1, 3.2, 4.1_

- [x] 2.2 HTTP回调执行器实现 ✅
  - 编写HTTP客户端配置，设置超时和连接池参数
  - 实现Execute方法，发送HTTP POST请求到回调URL
  - 实现响应验证逻辑，判断是否需要重试
  - 编写ExecutionLog创建和存储逻辑
  - _需求: 3.1, 3.2, 3.3, 4.1, 4.2, 4.3, 4.4, 3.4, 3.5, 5.2_

- [x] 2.3 核心业务服务实现 ✅
  - 编写TaskService接口，包含CreateTask、GetTask、CancelTask等方法
  - 实现任务创建逻辑，验证参数并保存到数据库
  - 集成Asynq任务调度，实现重试间隔配置
  - 实现任务取消功能和状态同步
  - _需求: 1.1, 1.4, 5.1, 6.1, 2.1, 2.2, 2.3, 2.4, 6.2, 6.3, 6.4_

### 第三阶段：API接口和中间件 ✅ 已完成

- [x] 3.1 RESTful API接口实现 ✅
  - 实现CreateTaskHandler，处理POST /api/v1/tasks请求
  - 实现GetTaskHandler，处理GET /api/v1/tasks/{id}请求
  - 实现CancelTaskHandler，处理DELETE /api/v1/tasks/{id}请求
  - 实现ListTasksHandler，处理GET /api/v1/tasks查询列表请求
  - 实现HealthCheckHandler和MetricsHandler系统接口
  - _需求: 1.1, 1.4, 1.5, 5.1, 5.3, 6.1, 6.4, 5.2, 5.4_

- [x] 3.2 参数验证和错误处理 ✅
  - 编写请求参数验证中间件（validator.go, validation_rules.go）
  - 实现统一的错误响应格式和中间件
  - 实现URL验证、JSON验证、重试间隔验证等业务规则
  - 集成到所有API处理器中，提供完整的参数验证
  - _需求: 1.2, 1.3, 1.5_

- [x] 3.3 API集成测试 ✅
  - 编写完整的API集成测试套件（task_api_test.go, system_api_test.go）
  - 实现测试容器化环境（MySQL、Redis）
  - 编写测试工具和辅助函数（api_test_helper.go）
  - 创建测试运行脚本（run_integration_tests.sh）
  - 包含单元测试、集成测试、性能测试
  - _需求: 1.2, 1.3, 1.5_

### 第四阶段：监控告警和运维 🔄 进行中

- [x] 4.1 监控指标实现 ✅ (基础版本)
  - 配置Prometheus客户端，暴露/metrics接口
  - 定义业务指标：任务总数、成功数、失败数等计数器
  - 实现回调响应时间直方图统计
  - 定义系统指标：CPU、内存、Goroutine数量等
  - 编写GET /api/v1/health接口，检查数据库和Redis连接状态
  - 编写GET /api/v1/metrics接口，提供系统监控数据
  - _需求: 8.1, 8.3, 8.5, 8.2, 8.4, 7.3_

- [ ] 4.2 告警系统实现 ⏳ 待实现
  - 定义AlertManager接口和Alert数据结构
  - 实现告警类型和级别枚举
  - 编写邮件和钉钉告警处理器
  - 集成告警触发逻辑，实现告警阈值配置
  - _需求: 9.6, 9.7, 9.1, 9.2, 9.3, 9.4, 9.5_

- [ ] 4.3 数据清理服务实现 ⏳ 待实现
  - 编写DataCleanupService接口和实现
  - 实现执行日志和任务清理功能
  - 集成cron定时任务，支持配置清理执行时间
  - 集成清理告警和监控
  - _需求: 10.1, 10.2, 10.3, 10.6, 10.4, 10.7, 10.5_

### 第五阶段：部署和文档 🔄 进行中

- [x] 5.1 配置管理和部署准备 ✅ (部分完成)
  - 编写完整的config.yaml配置文件 ✅
  - 创建Dockerfile，构建应用镜像 ⏳ 待实现
  - 编写docker-compose.yml，包含MySQL、Redis等依赖服务 ⏳ 待实现
  - 实现数据库迁移和初始化脚本 ✅
  - _需求: 7.1, 7.3, 7.2_

- [ ] 5.2 项目文档完善 ⏳ 待实现
  - 编写README.md，包含项目介绍、安装和使用说明
  - 创建API文档，描述所有接口的使用方法
  - 编写部署和运维文档
  - _需求: 所有需求的使用说明_
## 
测试实现技术栈和工具

### 测试框架和工具选择
- **单元测试**: testify/suite + testify/mock + testify/assert
- **集成测试**: testcontainers-go (Docker容器) + httptest
- **性能测试**: go-wrk + pprof + benchstat
- **Mock工具**: gomock + sqlmock + httpmock
- **测试数据**: gofakeit + factory-go
- **覆盖率**: go test -cover + gocov + gocov-html

### 测试环境配置
```yaml
# test-config.yaml
test:
  database:
    driver: "mysql"
    dsn: "test:test@tcp(localhost:3306)/callback_test?charset=utf8mb4&parseTime=true"
    max_connections: 10
    
  redis:
    addr: "localhost:6379"
    db: 1  # 使用独立的测试数据库
    
  mock_server:
    port: 8081
    timeout: "5s"
    
  performance:
    concurrent_users: [10, 50, 100, 200]
    duration: "60s"
    ramp_up: "10s"
```

### 测试数据管理策略
```go
// TestDataManager 测试数据管理器
type TestDataManager struct {
    db       *sql.DB
    redis    *redis.Client
    factory  *TestDataFactory
    cleanup  []func() error
}

// 测试数据生命周期管理
func (m *TestDataManager) SetupTestData() error {
    // 清理旧数据
    if err := m.CleanupTestData(); err != nil {
        return err
    }
    
    // 创建测试数据
    tasks := m.factory.CreateTestTasks(100)
    logs := m.factory.CreateTestExecutionLogs(500)
    
    // 批量插入测试数据
    if err := m.BatchInsertTasks(tasks); err != nil {
        return err
    }
    
    if err := m.BatchInsertLogs(logs); err != nil {
        return err
    }
    
    return nil
}

func (m *TestDataManager) CleanupTestData() error {
    tables := []string{"execution_logs", "tasks"}
    for _, table := range tables {
        if _, err := m.db.Exec(fmt.Sprintf("DELETE FROM %s", table)); err != nil {
            return err
        }
    }
    return nil
}
```

### 性能测试基准
```go
// BenchmarkTaskCreation 任务创建性能基准测试
func BenchmarkTaskCreation(b *testing.B) {
    testCases := []struct {
        name        string
        concurrency int
        payloadSize int
    }{
        {"Sequential_SmallPayload", 1, 100},
        {"Concurrent10_SmallPayload", 10, 100},
        {"Concurrent100_SmallPayload", 100, 100},
        {"Sequential_LargePayload", 1, 10000},
        {"Concurrent10_LargePayload", 10, 10000},
    }
    
    for _, tc := range testCases {
        b.Run(tc.name, func(b *testing.B) {
            benchmarkTaskCreationWithConcurrency(b, tc.concurrency, tc.payloadSize)
        })
    }
}

// 性能指标收集
type PerformanceMetrics struct {
    TPS              float64       // 每秒事务数
    LatencyP50       time.Duration // 50%分位延迟
    LatencyP95       time.Duration // 95%分位延迟
    LatencyP99       time.Duration // 99%分位延迟
    ErrorRate        float64       // 错误率
    MemoryUsage      int64         // 内存使用量
    CPUUsage         float64       // CPU使用率
    GoroutineCount   int64         // Goroutine数量
}
```

### 测试报告和CI/CD集成
```yaml
# .github/workflows/test.yml
name: Test Suite
on: [push, pull_request]

jobs:
  unit-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v3
        with:
          go-version: '1.21'
      
      - name: Run Unit Tests
        run: |
          go test -v -race -coverprofile=coverage.out ./...
          go tool cover -html=coverage.out -o coverage.html
      
      - name: Upload Coverage
        uses: codecov/codecov-action@v3
        with:
          file: ./coverage.out
  
  integration-tests:
    runs-on: ubuntu-latest
    services:
      mysql:
        image: mysql:8.0
        env:
          MYSQL_ROOT_PASSWORD: root
          MYSQL_DATABASE: callback_test
        ports:
          - 3306:3306
      redis:
        image: redis:7
        ports:
          - 6379:6379
    
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v3
        with:
          go-version: '1.21'
      
      - name: Run Integration Tests
        run: |
          go test -v -tags=integration ./tests/integration/...
  
  performance-tests:
    runs-on: ubuntu-latest
    if: github.event_name == 'push' && github.ref == 'refs/heads/main'
    
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v3
        with:
          go-version: '1.21'
      
      - name: Run Performance Tests
        run: |
          go test -v -bench=. -benchmem -cpuprofile=cpu.prof -memprofile=mem.prof ./tests/performance/...
          go tool pprof -http=:8080 cpu.prof &
          
      - name: Generate Performance Report
        run: |
          go run ./cmd/perf-report/main.go > performance-report.md
          
      - name: Upload Performance Artifacts
        uses: actions/upload-artifact@v3
        with:
          name: performance-results
          path: |
            *.prof
            performance-report.md
```

## 📋 下一步行动计划

### 🎯 近期目标 (1-2周)

#### 1. 完成参数验证中间件 (优先级: 高)
- [ ] 实现请求参数验证中间件
- [ ] 统一错误响应格式
- [ ] 添加参数验证规则配置

#### 2. 实现API集成测试 (优先级: 高)
- [ ] 编写API接口集成测试
- [ ] 测试数据准备和清理
- [ ] 测试覆盖率报告

#### 3. 完善监控告警系统 (优先级: 中)
- [ ] 实现Prometheus详细指标
- [ ] 告警规则配置
- [ ] 邮件和钉钉通知

### 🚀 中期目标 (2-4周)

#### 1. 容器化部署
- [ ] 编写Dockerfile
- [ ] docker-compose配置
- [ ] Kubernetes部署配置

#### 2. 数据清理服务
- [ ] 定时清理任务
- [ ] 清理策略配置
- [ ] 清理监控和告警

#### 3. 性能优化
- [ ] 数据库查询优化
- [ ] 缓存策略优化
- [ ] 并发性能调优

### 📚 长期目标 (1-2月)

#### 1. 完善文档体系
- [ ] 详细的API文档
- [ ] 部署运维手册
- [ ] 开发者指南

#### 2. 扩展功能
- [ ] 任务依赖关系
- [ ] 批量任务操作
- [ ] 任务模板功能

#### 3. 生产环境优化
- [ ] 高可用部署
- [ ] 灾备方案
- [ ] 性能基准测试

---

**项目状态**: 🟢 核心功能完整，可投入使用
**技术债务**: 🟡 中等，主要集中在测试和文档
**风险评估**: 🟢 低风险，架构稳定，代码质量良好