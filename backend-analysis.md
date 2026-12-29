# course-system 后端架构分析报告

> 分析范围：`course-system/backend` 全部 32 个 Go 文件 + 配置
> 结论先行：**这是一个结构清晰、教科书式的三层架构项目，核心业务逻辑的健壮性超出一般教学项目水平；但对照市面生产级 Gin 项目，在安全、工程化、可测试性上还有明显差距。**下面按"亮点 → 差距 → 问题清单（分优先级）→ 建议路线"展开。

---

## 一、架构现状

```
cmd/server/main.go        ← 组合根：配置加载、建连接、手动依赖注入、路由注册
    │
    ├─ handler/           ← 参数绑定 + 校验提示 + 统一响应，不含业务逻辑
    ├─ service/           ← 业务规则（校验顺序、事务、缓存策略、错误翻译）
    ├─ dao/               ← GORM 查询封装 + CourseCache（Redis）
    ├─ model/             ← 数据库实体 + Req（请求）+ VO（返回）混在一起
    ├─ middleware/        ← Timer（耗时日志）、Auth（JWT）
    ├─ response/          ← 统一响应体 {code, msg, data}
    ├─ config/            ← yaml + .env 覆盖
    └─ utils/             ← JWT 签发/解析
```

依赖方向严格单向：`handler → service → dao → model`，没有反向依赖、没有循环引用。这在市面上的小型/中型 Gin 项目里属于**上游水平**——多数同类项目第一版就把 SQL 写在 handler 里。

---

## 二、做得好的地方（对照市面标准逐条核对过）

| # | 亮点 | 位置 | 市面对照 |
|---|------|------|----------|
| 1 | 事务完整性：下单 7 步全在一个事务，扣余额用 `WHERE balance >= ?` 单语句原子判断，杜绝超扣 | [order_service.go](course-system/backend/service/order_service.go) | 标准做法，很多项目用"先查再扣"留了并发漏洞，这里没有 |
| 2 | 并发兜底三件套：查重 → 唯一索引 `1062` 兜底（`errors.As` 解包 MySQL 错误）→ `OnConflict` upsert + `GREATEST` 保序 | [errors.go](course-system/backend/service/errors.go)、[study_dao.go](course-system/backend/dao/study_dao.go) | 生产级意识，教学项目通常只做第一步 |
| 3 | 缓存策略正确：cache-aside（先写库后删缓存）、空值缓存防穿透（不存在课程缓存 1 分钟）、TTL 分级（30min/1min）、缓存失败降级不阻塞主流程 | [course_service.go](course-system/backend/service/course_service.go) | 与标准 cache-aside 模式一致 |
| 4 | 错误体系有设计：`BizError` 业务错误带类型可被 `errors.AsType` 识别，handler 区分"给用户看的"和"记日志的"；参数校验错误集中翻译成中文 | [common.go](course-system/backend/handler/common.go) | 比裸用 `errors.New` 的项目好 |
| 5 | 安全基础项：bcrypt 存密码、JWT 限定 HS256 算法（防算法混淆攻击）、密码字段 `json:"-"`、SQL 全部参数化 | [user_service.go](course-system/backend/service/user_service.go)、[jwt.go](course-system/backend/utils/jwt.go) | `WithValidMethods` 这一条很多生产项目都漏 |
| 6 | 局部更新的正确姿势：`*指针字段` 区分"没传"和"传了零值"，map 更新 + 校验 RowsAffected 语义 | [course.go](course-system/backend/model/course.go)、[course_service.go](course-system/backend/service/course_service.go) | 正确处理了 GORM 更新的经典坑 |
| 7 | 代码注释质量高：几乎每个函数都解释"为什么"而不是"做什么"，中文注释贴合业务 | 全部 | 可读性远超平均 |
| 8 | 配置有环境变量覆盖机制（DB_PASSWORD / REDIS_PASSWORD） | [config.go](course-system/backend/config/config.go) | 走对了方向，但没走完（见 P0-2） |

---

## 三、与市面优秀项目（生产级 Gin 模板）的差距总览

市面成熟模板（如 gin-vue-admin、kratos 风格的项目）普遍具备：**router 独立层、接口抽象 + 依赖注入、统一错误码、优雅关停、单元测试、数据库迁移工具、日志规范、密钥不入库**。逐项对照：

| 能力 | 本项目 | 市面标准 | 差距 |
|------|--------|----------|------|
| 分层架构 | ✅ handler/service/dao | ✅ | 基本持平 |
| 路由注册 | ⚠️ 全部写在 main.go | 独立 router/ 目录按模块拆分 | 小 |
| 依赖注入 | ⚠️ main.go 手动 new | 接口抽象 + wire/fx（或至少构造注入接口） | 中（影响测试） |
| 统一响应 | ✅ {code,msg,data} | ✅ + 分级错误码（401/403/404 各自独立） | 中 |
| 优雅关停 | ❌ `r.Run()` 阻塞，无超时无信号处理 | http.Server + signal.NotifyContext | 中 |
| 单元测试 | ❌ 0 个 _test.go | service 层 + httptest 覆盖核心路径 | **大** |
| 数据库迁移 | ❌ sql/ 目录散放脚本 | golang-migrate / gorm AutoMigrate 版本化 | 中 |
| 密钥管理 | ❌ 真实 IP + 弱密钥提交进仓库 | .env 不入库 / 密钥管理服务 | **大（安全）** |
| 日志 | ⚠️ slog 文本输出 + GORM 全量 SQL Info | JSON 结构化 + 请求 ID + 按级别控制 | 小 |
| 限流/防刷 | ❌ 无 | 登录接口限流、验证码 | 中（有真实公网 IP 时重要） |

---

## 四、问题清单（按优先级）

### 🔴 P0 —— 安全问题，建议先确认再改

**P0-1：`/admin` 路由组完全没有鉴权（最严重）**
- 位置：[main.go#L98-L101](course-system/backend/cmd/server/main.go#L98-L101)
- 现状：`PUT /admin/courses/:id` 没挂任何 middleware，**任何人不带 token 都能改课程价格、下架课程**。
- 市面做法：admin 组挂 Auth 中间件 + 角色校验（user 表加 role 字段，或独立管理员表）。

**P0-2：真实服务器 IP 和弱 JWT 密钥提交在仓库里**
- 位置：[config.yaml](course-system/backend/config.yaml)
- 现状：`8.154.19.105`（MySQL + Redis 都暴露在公网）、`jwt.secret: gin_demo`。Redis 还没密码。
- 风险：拿到仓库的人可以伪造任意用户 token（HS256 密钥就是签名密钥），也可直连数据库。且公网无密码 Redis 是扫描器最爱。
- 市面做法：config.yaml 只留非敏感默认值，密钥全走环境变量；`.env` 加进 `.gitignore`；JWT secret 用强随机串；公网 Redis 必须设密码 + bind 内网/防火墙白名单。

**P0-3：`Update` 接口改用户名时不校验格式，也不查重**
- 位置：[user_service.go#L131-L174](course-system/backend/service/user_service.go#L131-L174)
- 现状：注册时 `usernameRe` 校验 4-16 位字母数字下划线，但改资料时 username 直接进库——可以改成空格、emoji、64 位长串。手机号有校验+查重，用户名两者皆无（只靠唯一索引兜底报错文案）。

### 🟡 P1 —— 健壮性 / 生产必需

**P1-1：HTTP 服务器无超时、无优雅关停**
- 位置：[main.go#L105](course-system/backend/cmd/server/main.go#L105)
- 现状：`r.Run()` = `http.Server` 零超时（慢客户端可长期占用连接），进程被 kill 时正在处理的事务直接中断。
- 市面做法：`http.Server{ReadTimeout, WriteTimeout, IdleTimeout}` + `signal.NotifyContext` + `srv.Shutdown(ctx)`。

**P1-2：错误码只有 0/1，无法让前端区分场景**
- 现状：登录过期返回 `code:1 msg:"登录已过期"`，和"余额不足"同码。前端没法全局监听"code=401 → 跳登录页"。
- 市面做法：至少拆出 `code:401`（未登录/过期）；HTTP 状态码也建议区分（400 参数错 / 401 未登录 / 500 系统错），现在是全部 200。

**P1-3：没有任何测试**
- 现状：全项目 0 个 `_test.go`。
- 最值得先补的三处：`isDuplicate`（纯函数，最容易）、`SaveProgress` 的 finished 判定（90% 边界）、`buildCategoryTree`（纯函数）。市面标准至少 service 层可测——目前 service 依赖具体 dao 结构体，需要先抽接口才能 mock，这也是"接口抽象"被列进差距表的原因。

**P1-4：GORM 全量 SQL 日志开着（logger.Info）+ 连接池未配置**
- 位置：[main.go#L37](course-system/backend/cmd/server/main.go#L37)
- 现状：生产环境每条 SQL 都打日志（量大时刷盘开销明显）；未设置 `SetMaxOpenConns/MaxIdleConns/ConnMaxLifetime`（长跑应用会遇到 MySQL 8小时断连问题，GORM 默认能重连，但池参数该配）。

**P1-5：金额用 float64 + 余额用 int，两套不一致**
- 位置：[order.go](course-system/backend/model/order.go)、[user.go](course-system/backend/model/user.go)
- 现状：课程价格 `float64`（浮点精度隐患，`0.1+0.2≠0.3`），用户余额 `int`。市面标准：**金额一律整数存"分"**，展示层再转元。

**P1-6：除零隐患**
- 位置：[study_service.go#L72](course-system/backend/service/study_service.go#L72)
- 现状：`progress := int(done * 100 / total)`，若某课程一个课时都没有，`total=0` 整数除零 panic。

### 🟢 P2 —— 代码质量 / 可维护性

**P2-1：路由风格不统一**
- `GET /user/courses/:id/reviews`（嵌套资源）✅，但 `POST /user/update`（RPC 风格）❌，市面 RESTful 是 `PUT /user/info`；`GET /user/myCourses` 驼峰命名和其他 kebab/snake 混用。不影响功能，影响 API 一致性。

**P2-2：utils 全局单例模式**
- [jwt.go](course-system/backend/utils/jwt.go) 用包级变量 + `InitJWT` 注入。能用，但市面做法是 `JWTManager` 结构体构造注入（副作用：全局可变状态、无法并行测试、密钥换轮困难）。

**P2-3：model 包"一锅烩"**
- 数据库实体、请求 DTO（Req）、返回 DTO（VO）都在一个包。当前体量没问题（命名后缀已经区分），项目变大后可拆 `model/entity`、`model/dto` 或按领域拆。

**P2-4：main.go 里的 fmt.Println 与 os.Exit 后的不可达 return**
- 位置：[main.go#L27-L29](course-system/backend/cmd/server/main.go#L27-L29) 等多处
- `fmt.Println` 报错和 `slog.Info` 混用；`os.Exit(1)` 后面的 `return` 是死代码。

**P2-5：遗留注释代码**
- [course_service.go#L110-L114](course-system/backend/service/course_service.go#L110-L114) 被注释掉的旧实现、[order_service.go#L89](course-system/backend/service/order_service.go#L89) "模拟失败"调试注释。市面标准：删掉，交给 git 历史。

**P2-6：评价列表不返回 user_id，前端只能按昵称猜"是不是自己的评价"**
- 位置：[review_dao.go#L38](course-system/backend/dao/review_dao.go#L38)
- 后果：同名昵称的学员会互相看到删除按钮（后端有兜底删不掉，但体验是错的）。列表 SQL 加一列 `r.user_id` 即可根治。

**P2-7：dao 返回值指针/值不统一**
- `GetByUsername` 返回 `*model.User`，`GetById` 返回 `model.User`。小问题，统一即可。

**P2-8：热门榜 zset 无清理机制**
- [course_cache.go](course-system/backend/dao/course_cache.go) 的 `course:hot` 只增不减、无 TTL，`TopHot` 取出的已下架课程靠 `ListOnShelf` 过滤。数据量小无所谓，长期可加定期归零或窗口重置。

---

## 五、建议的演进路线（确认后按此执行）

| 阶段 | 内容 | 对应问题 |
|------|------|----------|
| 第一步（安全止血） | admin 路由加鉴权；config.yaml 脱敏改环境变量；Update 补用户名校验 | P0-1/2/3 |
| 第二步（生产就绪） | 优雅关停 + Server 超时；错误码分级（至少 401）；GORM 日志降级 + 连接池；除零防护 | P1-1/2/4/6 |
| 第三步（可测试） | service 依赖抽接口；补 isDuplicate / 进度计算 / 分类树的单测 | P1-3、差距表-依赖注入 |
| 第四步（规范化） | 路由层独立、金额统一存分、评价列表返回 user_id、清理死代码 | P1-5、P2-1/5/6 |

---

## 结论

**架构方向是对的，底子好**：分层正确、并发和缓存这些"容易错的地方"都处理到位了，这在同类项目里是少数。它离"生产级"的距离不在架构，而在**工程化配套**——安全收口、优雅关停、测试、迁移工具、密钥管理。以上问题确认优先级后，我可以按第五节的路线逐阶段实施。
