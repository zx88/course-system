# course-system 后端架构规范（新项目模板）

> 本文档描述本项目的分层结构与常用写法，**后续新建项目按此结构与写法组织代码**。
> 技术栈：Go 1.26 + Gin + GORM (MySQL) + go-redis + JWT

---

## 一、目录结构（固定，不许加层也不许合并层）

```
backend/
├── cmd/server/main.go     # 组合根：加载配置 → 建连接 → 组装依赖 → 优雅启停。不写业务
├── router/
│   └── router.go          # 路由注册 + 各模块 handler 组装。新增模块只改这个文件
├── handler/               # HTTP 层：参数绑定、校验提示、调用 service、统一响应。不写业务逻辑、不碰 DB
├── service/               # 业务层：业务规则、事务、缓存策略、错误翻译。不出现 gin.Context
├── dao/                   # 数据层：GORM 查询封装 + Redis 缓存封装。不做业务判断
├── model/                 # 数据库实体 + Req（请求 DTO）+ VO（返回 DTO）
├── middleware/            # gin 中间件：Auth(JWT)、Timer(耗时日志)
├── response/              # 统一响应体 {code, msg, data}
├── config/                # yaml 配置 + 环境变量覆盖
└── utils/                 # 无状态工具（JWTManager 等），用构造注入不用全局变量
```

**依赖方向（严格单向，禁止反向/循环）：**

```
main → router → handler → service → dao → model
```

---

## 二、main.go 组合根写法

main 只负责 4 件事，**新增业务模块时 main 不改一行**：

1. 加载配置（错误日志用 `slog.Error` + `os.Exit(1)`，不用 fmt.Println）
2. 建连接：GORM 日志级别 `logger.Warn`（不开全量 SQL）+ 连接池三件套 + Redis Ping
3. 组装基础设施：`jwtManager` 等
4. 优雅启停：`http.Server` 带 Read/Write/Idle 超时 + `signal.NotifyContext` + `srv.Shutdown`

```go
r := gin.New()
router.Setup(r, router.Deps{DB: db, Redis: rdb, JWT: jwtManager})
```

禁止事项：
- ❌ main 里出现 dao/service/handler 的 new（那是 router 的事）
- ❌ `r.Run()`（无超时无优雅关停）
- ❌ `os.Exit` 后面写 return

---

## 三、路由注册（router.go）写法

- 公开路由和登录路由分两组，路径前缀统一 `/user`（或按项目定，保持 kebab-case）
- 每个模块按注释分块：建 handler → 注册路由
- 新增模块 = 在 Setup 里加 3~5 行，**main.go 不动**

```go
func Setup(r *gin.Engine, d Deps) {
	r.Use(middleware.Timer(), gin.Recovery())
	pub := r.Group("/user")
	auth := r.Group("/user", middleware.Auth(d.JWT))

	// 课程模块：浏览公开，后台改课要登录
	course := handler.NewCourseHandler(service.NewCourseService(dao.NewCourseDao(d.DB), dao.NewCourseCache(d.Redis)))
	pub.GET("/courses", course.List)
	...
}
```

---

## 四、handler 层写法

职责边界：**绑定参数 → 调 service → 三种失败路径**。模板：

```go
func (h *StudyHandler) Progress(c *gin.Context) {
	var req model.ProgressReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bindFail(c, err) // 校验错误统一翻译
		return
	}
	progress, err := h.svc.SaveProgress(c.GetInt64(middleware.UserIDKey), req)
	if err != nil {
		fail(c, err) // 业务错误原文返回，系统错误只给统一提示
		return
	}
	response.Success(c, progress)
}
```

common.go 里的三个公共函数直接复用，不要自己写：

| 函数 | 用途 |
|---|---|
| `bindFail` | validator 校验失败翻译成中文（新字段在 `tips` map 里加提示） |
| `pathID` | 解析 `:id`，非正整数直接报错 |
| `fail` | `BizError` 原文返回；其他错误记 slog、给"系统繁忙" |

取登录用户 ID 一律 `c.GetInt64(middleware.UserIDKey)`，handler 不自己解析 token。

---

## 五、service 层写法

1. **构造注入**，依赖收在结构体字段里，禁止包级全局变量：

```go
type UserService struct {
	dao *dao.UserDao
	jwt *utils.JWTManager
}

func NewUserService(d *dao.UserDao, jwt *utils.JWTManager) *UserService {
	return &UserService{dao: d, jwt: jwt}
}
```

2. **业务错误统一用 BizError**（提示给学员看的，handler 原样返回）：

```go
var (
	ErrUserExists  = biz("用户名已经被注册了")
	ErrNotMoney    = biz("余额不足")
)
```

3. **并发查重模板**：先查重（给 99% 正常请求）→ 数据库唯一索引兜底（给并发竞态）：

```go
if err := s.dao.Add(u); err != nil {
	if isDuplicate(err, "uk_username") {
		return ErrUserExists
	}
	return err
}
```

判断 1062 必须用 `errors.As` 转 `*mysql.MySQLError`（见 errors.go 的 `isDuplicate`），不能 `errors.Is`。

4. **事务模板**（参考 order_service.go 的 Buy）：所有写步骤包进一个事务；扣余额用 `WHERE balance >= ?` 单语句原子判断 + `RowsAffected` 判失败；写库成功后再删缓存（cache-aside 顺序不能反）。

5. **upsert 模板**（参考 study_dao.go 的 Save）：`clause.OnConflict` + `gorm.Expr("GREATEST(...)")` 保留大值。

6. **部分更新模板**：Req 用 `*指针字段` 区分"没传/传了零值"，service 组 `map[string]any` 传给 dao，key 用数据库列名（snake_case）。

7. 返回 VO 前把 `time.Time` 格式化成字符串（`model.TimeString`，格式 `2006-01-02T15:04:05`），指针保持 nil 语义。

---

## 六、dao 层写法

- 一个模块一个 dao 结构体 + `NewXxxDao(db *gorm.DB)` 构造函数
- 查重用 `Count`，单条用 `First`/`Take`（需要自定义排序时用 `Take`，`First` 会追加主键排序覆盖掉自定义 `ORDER BY`）
- 状态过滤显式写进 Where（`status = 1`），别依赖隐式行为
- 状态无关的平均值用 `COALESCE(AVG(x), 0)` 防 NULL
- 多表字段连表时用 `Table("a").Select(...).Joins(...)`，返回 VO 用 `Scan`
- Redis 缓存单独一个 cache 结构体（course_cache.go），键名集中定义，缓存失败记 slog 降级不阻塞主流程；不存在的数据缓存空值短 TTL 防穿透

---

## 七、model 层写法

- 数据库实体、`XxxReq`（带 binding tag）、`XxxVO`（带 json tag）放同一个包，靠后缀区分
- 敏感字段 `json:"-"`（Password）
- 返回 VO 的字段类型以"前端友好"为准（时间用 `*string`）

---

## 八、错误码与响应

- 统一 `response.Success` / `response.Error`（code 0 成功、1 业务失败）
- 登录相关失败一律 `response.ErrorWithCode(c, response.CodeUnauthorized, ...)` 返回 **code 401**，前端拦截器按 code===401 清登录态
- 新增"前端要全局处理"的错误时，在 response.go 定义新的 `CodeXxx` 常量

---

## 九、测试写法

纯函数必须有单测，测试文件与被测文件同包：

- 已有范例：`service/errors_test.go`（isDuplicate）、`service/study_service_test.go`（calcProgress）、`service/course_service_test.go`（buildCategoryTree）、`utils/jwt_test.go`
- service 里新写的**纯计算逻辑抽成小函数**（如 calcProgress），既防除零/边界又可测
- 跑法：`go build ./... && go vet ./... && go test ./...`

---

## 十、配置与密钥

- config.yaml 只放非敏感默认值；密码类通过 `.env` 环境变量覆盖（DB_PASSWORD / REDIS_PASSWORD 机制已在 config.go）
- `.env` 必须进 `.gitignore`，真实 IP / JWT secret 不入库

---

## 十一、新增一个业务模块的标准动作（清单）

以"新增收藏模块"为例，按顺序：

1. `sql/` 里建表脚本；有唯一约束的加上唯一索引（防并发重复）
2. `model/` 建实体 + Req + VO
3. `service/errors.go` 定义该模块的 BizError
4. `dao/` 建 `favorite_dao.go`（查询封装，需要缓存则配 cache 文件）
5. `service/` 建 `favorite_service.go`：构造注入、业务校验（存在性/归属权）、错误翻译
6. `handler/` 建 `favorite_handler.go`：绑定 → 调 service → fail/Success
7. `handler/common.go` 的 `tips` map 补新字段的校验提示
8. `router/router.go` 注册路由（公开/登录组选对）
9. 有新纯函数 → 补 `_test.go`
10. `go build ./... && go vet ./... && go test ./...` 全绿

---

## 十二、红线清单（code review 自查）

- ❌ handler 里写 SQL / service 里出现 `*gin.Context`
- ❌ 包级全局可变状态（global.Db 那种写法禁止）
- ❌ `fmt.Println` 打日志（统一 slog）；main 里 `os.Exit` 后写 return
- ❌ 控制器里跑 AutoMigrate（迁移只在启动时执行一次）
- ❌ 先删缓存再写库
- ❌ `errors.Is` 判断 MySQL 1062（必须 `errors.As`）
- ❌ 整数除法不防零（分母可能为 0 时必须先判）
- ❌ 金额混用 int/float 不说明单位；时间直接吐 `time.Time` 给前端
- ❌ 密钥写进 yaml 提交仓库
