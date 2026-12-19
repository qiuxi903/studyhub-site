# 非正常学习 · 高中全科知识点学习站

非正常学习是一个面向高中生的全科知识点学习网站：以知识点短视频为核心，配合随堂练习、错题本、学习笔记、资料库、番茄钟与管理后台，提供从「看视频」到「练习、复习、统计」的完整闭环。

项目由 Go 后端（标准库 + 纯 Go SQLite 驱动）、Vue 3 + Vite 前端、Android WebView 客户端组成。前端不使用第三方 UI 框架与图标库，视频播放器、评论区、番茄钟、后台界面均为手写实现；整体为暗色扁平风格，无渐变装饰。

- 正式站点：<https://studying.hutaomu.cn/>
- Android 客户端：`com.qiuxi.studyhub`，v1.1.0（Android 6.0 及以上）
- 开发者：邱息
- 更新日志：见仓库根目录的 `CHANGELOG.md`

---

## 目录

1. [功能特性](#一功能特性)
2. [技术栈](#二技术栈)
3. [目录结构](#三目录结构)
4. [快速开始](#四快速开始)
5. [账号、权限与登录状态](#五账号权限与登录状态)
6. [数据与持久化](#六数据与持久化)
7. [管理后台](#七管理后台)
8. [Android 客户端](#八android-客户端)
9. [REST API 概览](#九rest-api-概览)
10. [部署指南](#十部署指南)
11. [安全与运维注意事项](#十一安全与运维注意事项)
12. [已验证项](#十二已验证项)
13. [素材来源与版权](#十三素材来源与版权)
14. [许可证](#十四许可证)

---

## 一、功能特性

### 1. 首页与内容浏览

- 移动端首页与设计稿保持一致：顶部频道胶囊（首页、高一、高二、高三、高考专题、学科工具），六个主学科各自展开知识点词条流，物理与生物带「专题突破」词条；其余四个学科（政治、历史、地理、学习方法）在末尾收成一行文字入口。
- 物理、生物专题区两侧有悬浮广告卡，随页面滚动切换对应学科的创意，可单独关闭；广告曝光与点击在后台统计。
- 桌面端为独立布局：品牌导航、Hero 区、高考倒计时、站点统计、学科分组与精选专题。
- 搜索页聚合知识点、题目、资料与公式，支持热门搜索词与本地搜索历史。
- 学科页、年级专题页、课程页、资料库、题库、VIP 页、关于页、下载页等路由齐全，PC 与手机双端自适应。
- 支持 PWA（manifest 与 Service Worker），可添加到桌面；网页更新后会出现刷新提示。

### 2. 自研视频播放器

播放器为手写实现，不依赖第三方播放器库：

- 播放与暂停（点击画面、空格、K），中央大播放按钮，控制栏自动隐藏。
- 进度条拖动、悬停时间提示、缓冲进度、时间显示、音量与静音（M）、倍速菜单、全屏、画中画。
- 键盘快捷键：空格或 K 播放暂停，左右方向键前后 5 秒，J/L 前后 10 秒，上下方向键调节音量，M 静音，F 全屏，数字键按百分比跳转。
- 手势：长按画面 2 倍速（松开恢复原速，倍率可在设置中调整），双击快进 10 秒，纵向滑动调节音量与亮度，横向滑动快进快退；已关闭长按选中文字与蓝色选择框。
- 断点续播：登录用户读取服务端进度，游客读取本机 localStorage；续播时提示从上次位置继续。
- 播放进度按固定间隔、暂停与离开页面时上报；视频结束支持自动连播下一个知识点。
- 视频来源为哔哩哔哩公开视频，后端 `/api/stream/bili/{bvid}` 解析并代理视频流，透传 Range 请求以支持拖动；每个知识点页展示视频标题、UP 主与源视频地址。
- 未匹配到哔哩哔哩视频的知识点回退到内嵌的本地示例短片。

### 3. 学习与互动

- 知识点页：知识点要点可逐条勾选「已掌握」，点击要点可跳转到对应时间点；学习笔记自动保存（登录写云端，游客写本机）；随堂练习；相关推荐。
- 评论区：楼中楼回复、热门与最新排序、点赞、举报、管理员置顶与隐藏；支持先审后发与发言冷却。
- 收藏：收藏夹分组、备注、搜索、批量移动与移除；游客收藏可合并到云端。
- 题库：按学科筛选，顺序练习或随机抽题，交卷判分并给出逐题解析，登录后自动记录成绩。
- 错题本：答错的题自动收录，可重练至答对移除；游客记录保存在本机。
- 学习报告：连续学习天数、专注分钟、答题正确率、每日活跃与专注趋势。
- 消息中心：系统消息、管理员回复、评论回复与点赞提醒，带未读角标。
- 意见反馈：设置面板内提交，管理员在后台回复后以站内信送达。
- 学习笔记列表、我发表的评论、下载记录等个人数据统一在「我的」页面管理。

### 4. 注册引导与个性化

- 注册成功后立即弹出「注册第 2 步」引导：选择年级（初三、高一、高二、高三、大学、其他）、正在学的科目、想学的科目，可跳过；未完成引导的账号在下次登录时会再次提示，完成后不再出现。
- 引导数据用于个性化推荐接口，并在「我的」页生成「为你推荐」卡片；课程页会把正在学与想学的学科排在前面。
- 学习偏好可随时在「我的 - 学习偏好」中修改。

### 5. 设置中心

- 游客：可调整播放器（音量、倍速、手势、自动连播）、显示（字号、紧凑、减弱动效、首页广告）、番茄钟时长，全部保存在本机。
- 登录用户：额外支持账号资料、修改密码、通知开关；设置写入云端，换设备登录自动恢复。
- 数据页：导出个人数据（JSON）、清空观看历史、退出登录、注销账号（需密码）。

### 6. 番茄钟

- 网页版：专注、短休息、长休息三种阶段，每完成若干番茄钟进入长休息；切换页面不中断，按时间戳计时；到点提示音、通知、标题闪烁；专注记录上传到学习报告。
- Android 客户端内由原生接管：前台服务计时并显示通知，系统精确闹钟在结束时刻触发，熄屏或锁屏时也会循环响铃、震动并弹出锁屏全屏提醒；支持「我知道了」与「5 分钟后再提醒」，响铃最长持续 2 分钟；重启手机后继续计时。
- 网页与原生通过事件队列协作：页面可见时由网页结算与上报，页面不可见或被关闭时由原生结算并带会话 Cookie 上报，避免重复记录。

### 7. 站点能力

- 公告：顶部公告条与首页弹窗，支持定时、置顶与启用开关。
- 维护模式：开启后除管理员外所有用户看到维护页。
- APP 更新提醒：后台配置最新版本、最低版本与更新说明，旧版客户端收到更新提示。
- 站内信、反馈与举报处理、整库备份、统计数据重置、操作审计与登录日志。

---

## 二、技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go（net/http、embed、encoding/json、crypto 等标准库），唯一直接依赖为纯 Go 的 `modernc.org/sqlite`（无 CGO） |
| 数据库 | SQLite（WAL 模式，单文件，启动时自动建表与迁移） |
| 前端 | Vue 3、Vue Router 4、Vite 6、`@vitejs/plugin-vue` |
| 样式与图标 | 手写 CSS（无 UI 框架）、自绘 SVG 图标 |
| 视频 | 哔哩哔哩公开视频经后端代理播放，本地示例短片作为回退 |
| 客户端 | Android WebView 封装（原生前台服务、精确闹钟、通知、应用内更新） |
| 部署 | Docker 多阶段构建（Node 构建前端，Go 构建后端，Alpine 运行），也提供 systemd + Nginx 方式 |

后端除 SQLite 驱动外不使用任何第三方库；前端不使用任何 UI 组件库或图标库。

---

## 三、目录结构

```text
非正常学习/
├─ studyhub-server.exe          # Windows 已编译后端（内容与媒体已内嵌）
├─ README.md
├─ .gitignore
├─ .dockerignore
├─ start.bat / start.sh          # 本地一键启动
├─ server/                       # Go 后端
│  ├─ main.go                    # 启动参数、embed、HTTP 服务、SPA 托管、封面生成
│  ├─ api.go                     # 路由、会话、站点信息、搜索、推荐、历史、收藏
│  ├─ api_auth.go                # 注册、登录、登出、免费领取 VIP、资料、改密
│  ├─ api_me.go                  # 设置同步、引导、笔记、要点掌握、错题本、消息、统计、导出、番茄钟
│  ├─ api_comments.go            # 评论、楼中楼、点赞、举报
│  ├─ api_admin.go               # 管理后台 API
│  ├─ api_admin_content.go       # 管理后台内容 API
│  ├─ store.go                   # 内存模型、用户、会话、日志、设置
│  ├─ store_social.go            # 收藏、历史、笔记、掌握、错题、评论、答题、番茄钟、消息、反馈
│  ├─ store_admin.go             # 后台查询与统计
│  ├─ store_content.go           # 内容覆盖层（后台修改）
│  ├─ store_sqlite.go            # SQLite 建表、行级读写、旧 JSON 自动迁移
│  ├─ settings.go / content.go / bili.go
│  ├─ content/                   # content.json、bili-map.json、library/*.md
│  ├─ media/                     # 备用本地短片与广告海报
│  └─ data/store.db              # SQLite 运行时数据（自动创建，不提交）
├─ web/                          # Vue 3 + Vite 前端
│  ├─ public/                    # favicon、PWA 图标、manifest、sw.js、downloads/studyhub-app.apk
│  ├─ src/
│  │  ├─ App.vue、main.js、router.js、store.js、api.js、settings.js、localdata.js、pomodoro.js、styles.css
│  │  ├─ components/             # 播放器、评论区、设置面板、登录表单、更新提醒、公告等
│  │  └─ views/                  # 首页、知识点、学科、题库、课程、资料、工具、VIP、我的、管理后台等
│  └─ dist/                      # 生产构建产物（不提交）
├─ android/                      # Android 客户端源码（无需 Gradle）
│  ├─ AndroidManifest.xml
│  ├─ src/com/qiuxi/studyhub/    # MainActivity、番茄钟服务、响铃页、更新安装等
│  ├─ assets/offline.html
│  ├─ res/
│  └─ build.mjs                  # aapt2 → javac → d8 → zipalign → apksigner
├─ deploy/                       # Dockerfile、compose、Nginx、systemd、打包脚本
└─ tools/                        # 内容生成、视频匹配、API 回归脚本
```

---

## 四、快速开始

### 环境要求

- Go 1.22 及以上（开发使用 Go 1.27）
- Node.js 18 及以上（开发使用 Node 24）与 npm
- 重新构建 Android 客户端需要 Android SDK（build-tools 34、platform android-34）与 JDK 17

### 直接运行

前端已构建到 `web/dist`，后端已编译为根目录的 `studyhub-server.exe`，在项目根目录执行：

```bash
./studyhub-server.exe
```

默认监听 **18090**，浏览器访问 <http://127.0.0.1:18090>。可覆盖参数：

```text
-addr :9090                     监听地址（默认 :18090）
-web web/dist                   前端目录
-data server/data/store.db      数据文件（传旧版 store.json 会自动迁移）
-make-admin 用户名              把用户提升为管理员后退出
-set-password 用户名:新密码     重置密码后退出
```

### 从源码运行

```bash
# 后端
cd server
go build -o ../studyhub-server.exe .
cd ..
./studyhub-server.exe

# 前端开发（热更新，/api /media /poster 自动代理到 127.0.0.1:18090）
cd web
npm ci
npm run dev

# 前端生产构建（输出 web/dist，后端直接托管，SPA 路由回退 index.html）
cd web && npm run build
```

### 常用脚本

```bash
node tools/gen-content.mjs                                  # 由模板生成内容数据与资料库 Markdown
node tools/fetch-bili.mjs                                   # 为未匹配的知识点补充哔哩哔哩视频
node tools/verify-api.mjs                                   # 后端 API 回归（215 项断言）
node android/build.mjs --url=https://studying.hutaomu.cn/   # 重建 Android APK
bash deploy/package-linux.sh                                # 打包 Linux 部署包
```

回归测试会创建测试账号与评论，建议启动一个临时实例后再跑，避免污染正式数据：

```bash
./studyhub-server.exe -addr :8091 -data /tmp/store-test.db -web web/dist
node tools/verify-api.mjs http://127.0.0.1:8091
```

---

## 五、账号、权限与登录状态

- 不提供任何示例账号。首次启动的数据库是空的：没有种子用户，也没有示例评论。
- 站点没有管理员时，第一个注册的用户自动成为管理员；也可以使用 `-make-admin 用户名` 指定。
- 忘记密码时使用 `-set-password 用户名:新密码` 重置，并会同时下线该用户的全部设备。
- 网页版登录 Cookie 保留 30 天，每次打开（距上次续期超过 1 小时）自动续签到 30 天。
- Android 客户端内的登录为永久会话，直到用户主动退出。
- VIP：站点默认开启「仅供娱乐、全部免费」，登录后在 VIP 页点击一次即可领取永久 VIP；后台可关闭领取。没有任何卡密、兑换码或支付流程，管理员可在后台为指定用户赠送或撤销 VIP。
- 账号可自行注销（需密码），支持在设置中导出个人全部数据。

---

## 六、数据与持久化

- 课程与题库内容（学科、知识点、题目、公式、资料、广告）内嵌在 Go 二进制中，使用 `//go:embed` 打包；后台对这些内容的修改以「覆盖层」形式保存在数据库中，不修改内嵌内容。
- 运行时数据使用 **SQLite**，由纯 Go 驱动 `modernc.org/sqlite` 实现，不需要 CGO：
  - 默认文件为 `server/data/store.db`，Docker 中为 `/app/data/store.db`，开启 WAL。
  - 所有记录保存在通用表 `docs(coll, id, sub, ref, seq, doc)` 中，按行保存用户、会话、收藏、播放进度、评论与举报、答题与错题本、笔记与要点掌握、番茄钟、站内信、反馈、站点设置、公告、审计日志等。
  - 每次写操作只更新变化的记录行，不再重写整库；多行操作使用事务。
- **自动迁移**：启动时若数据库为空且同目录存在旧版 `store.json`，会自动导入并重命名为 `store.json.migrated-时间` 保留备份。旧版本升级只需替换二进制并重启，无需手工导数据。
- 备份方式：
  - 后台「数据 - 下载备份」导出完整 JSON，便于查看与迁移。
  - 文件级备份请先停止服务，再复制整个数据目录（至少包含 `store.db` 与 `store.db-wal`，只复制 `store.db` 可能丢失 WAL 中尚未检查点的提交）。
- 数据层是「进程内缓存 + SQLite」的单实例设计，不要同时运行多个副本。
- 日志类数据（审计、登录日志）各保留最近 3000 条；过期网页会话在访问时清理。

---

## 七、管理后台

访问 `/admin`，仅管理员可见。功能包括：

| 模块 | 功能 |
|---|---|
| 概览 | 注册用户、今日活跃、播放、专注、VIP 与待处理事项；注册、活跃、播放、评论、答题、专注趋势；年级与学科分布；最近注册与最近评论 |
| 用户 | 搜索与筛选（角色、状态、VIP、年级、排序）、批量封禁、解封、强制下线、发送站内信、删除、导出 CSV；用户详情包含会话设备、登录记录、评论、观看历史、收藏、答题、番茄钟、活跃日历、站内信、笔记与错题概览；可改角色、封禁、重置密码、赠送或撤销 VIP、修改资料、内部备注、强制下线、删除账号 |
| 内容 | 学科、知识点、题目、公式、资料、广告的增删改与排序；知识点支持粘贴哔哩哔哩链接自动识别；删除的内容可恢复 |
| 评论 | 跨知识点搜索与筛选，隐藏、恢复、删除、置顶 |
| 公告与消息 | 公告条与弹窗（定时、置顶、启用）；向指定用户或全部用户发送站内信 |
| 反馈与举报 | 处理反馈并回复（以站内信送达）；处理评论举报（隐藏、驳回、重新打开） |
| 站点设置 | 站点名称、标语、备案号、高考倒计时、关于页 Markdown、注册开关与提示、评论先审后发、发言冷却、敏感词、免费 VIP 开关、维护模式与提示、热门搜索、番茄钟默认时长、APP 版本与更新说明 |
| 日志 | 操作审计与登录日志，可按动作与结果筛选 |
| 数据 | 下载整库 JSON 备份；重置播放量、广告与每日统计（需输入确认） |

---

## 八、Android 客户端

Android 客户端是本站网页的 WebView 封装，并补充了网页无法实现的能力：

- 包名 `com.qiuxi.studyhub`，版本 1.1.0（versionCode 2），最低 Android 6.0，目标 Android 14。
- 构建时写入正式服务器地址，应用内不提供切换地址的入口；站内链接留在应用内，哔哩哔哩等外部链接交给系统浏览器。
- UA 追加 `StudyHubApp/1.1.0`，网页据此进入应用模式：隐藏网页专用悬浮条与下载按钮，并把番茄钟交给原生。
- 原生番茄钟：前台服务计时并在通知栏显示倒计时；系统精确闹钟在结束时刻触发，熄屏或锁屏时循环响铃并震动，弹出锁屏全屏提醒页；支持稍后提醒；重启手机后继续计时。
- 应用内更新：网页中的新版 APK 下载链接由应用接管，下载到应用私有目录后调起系统安装器；首次安装需在系统设置中允许安装未知应用。
- 视频全屏由 `WebChromeClient.onShowCustomView` 接管；资料下载使用系统下载管理器并携带 WebView Cookie。
- 网络不可用时显示内置的离线页，只提供重新加载，不包含任何地址配置项。
- 签名：生产签名证书不包含在本仓库中，构建脚本在缺少证书时会自动生成新的调试证书。使用新证书构建的 APK 无法覆盖安装线上旧版本（需要卸载重装）；如需延续线上版本，请使用自行保管的原证书。

重新构建：

```bash
node android/build.mjs --url=https://studying.hutaomu.cn/
```

脚本会编译 `android/src` 下全部 Java 文件，完成 aapt2、javac、d8、zipalign、apksigner 流程，并把签名后的 APK 同步到 `android/dist/` 与 `web/public/downloads/`。构建完成后需要重新构建前端，APK 才会进入站点的下载目录。

---

## 九、REST API 概览

所有接口返回 JSON。认证支持 Cookie `sh_session` 或请求头 `Authorization: Bearer <token>`；`/api/admin/*` 仅管理员。服务端在 Bearer token 失效时会回退到仍有效的 Cookie 会话，并提示前端清理旧 token。

### 内容

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/health`、`/api/site`、`/api/home` | 健康检查、公开站点设置、首页聚合 |
| GET | `/api/subjects`、`/api/subjects/{id}`、`/api/grades`、`/api/grades/{id}` | 学科与年级专题 |
| GET | `/api/topics`、`/api/topics/{id}` | 知识点列表（筛选、搜索、分页）与详情 |
| GET | `/api/search`、`/api/recommend` | 聚合搜索、个性化推荐 |
| GET | `/api/quizzes`、POST `/api/quizzes/grade` | 题目列表（不含答案）、交卷判分 |
| GET | `/api/formulas`、`/api/library`、`/api/library/{id}`、`/api/library/{id}/download` | 公式与资料库（VIP 资料校验） |
| GET | `/api/app/info`、`/api/stream/bili/{bvid}`、`/api/bili/cover/{bvid}` | APP 信息、视频流代理、封面代理 |
| POST | `/api/ads/{id}/impression`、`/api/ads/{id}/click`、GET `/api/ads/stats` | 广告统计 |

### 账号与个人数据

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/api/auth/register`、`/api/auth/login`、`/api/auth/logout`、GET `/api/auth/me` | 注册、登录、登出、当前用户 |
| POST | `/api/me/vip/free` | 一键免费领取永久 VIP |
| PUT | `/api/me/profile`、POST `/api/me/password` | 修改资料、修改密码 |
| POST | `/api/me/onboarding` | 注册引导（年级、在学、想学） |
| GET/PUT | `/api/me/settings` | 云端设置读取与保存 |
| GET | `/api/me/overview`、`/api/me/stats`、`/api/me/export` | 个人聚合、学习统计、导出全部数据 |
| DELETE | `/api/me/history`、`/api/me/account` | 清空历史、注销账号 |
| POST/DELETE/PUT | `/api/favorites/{topicId}`、`/api/me/favorites/merge`、`/api/me/favorites/remove` | 收藏、合并本机收藏、批量移除 |
| POST | `/api/history` | 保存播放进度 |
| PUT | `/api/topics/{id}/mastery`、`/api/topics/{id}/note`、GET `/api/me/notes` | 要点掌握、学习笔记 |
| POST/GET | `/api/me/wrongbook`、`/merge`、`/remove`、`/resolve` | 错题本 |
| POST | `/api/me/pomodoro` | 番茄钟专注记录 |
| GET/POST | `/api/me/messages`、`/api/me/messages/unread`、`/api/me/messages/read` | 站内信 |
| GET/POST | `/api/topics/{id}/comments`、`/api/comments/{id}/replies` | 评论与楼中楼 |
| PUT/DELETE | `/api/comments/{id}`、`/api/comments/{id}/like`、`/api/comments/{id}/report` | 编辑、删除、点赞、举报 |
| GET | `/api/me/comments` | 我发表的评论 |
| POST | `/api/feedback` | 意见反馈 |

### 管理后台

| 分组 | 接口 |
|---|---|
| 概览与数据 | `GET /api/admin/dashboard`、`/api/admin/backup`、`POST /api/admin/reset-stats` |
| 用户 | `GET /api/admin/users`、`/export.csv`、`/{id}`；`POST /api/admin/users/batch`、`/{id}/role`、`/ban`、`/password`、`/vip`、`/profile`、`/note`、`/logout`；`DELETE /api/admin/users/{id}`；`POST /api/admin/sessions/{sid}` |
| 内容 | `/api/admin/content/summary`、`subjects`、`topics`（含 `POST topics/bili`）、`quizzes`、`formulas`、`library`、`ads`（增删改、排序、恢复） |
| 评论与举报 | `GET /api/admin/comments`、`POST /{id}/status`、`/pin`、`DELETE /{id}`；`GET /api/admin/reports`、`PUT /{id}` |
| 公告与消息 | `GET/POST /api/admin/announcements`、`PUT/DELETE /{id}`；`GET/POST /api/admin/messages`、`DELETE /{id}` |
| 反馈 | `GET /api/admin/feedback`、`PUT/DELETE /{id}` |
| 设置与日志 | `GET/PUT /api/admin/settings`、`GET /api/admin/logs` |

---

## 十、部署指南

### 方式一：Docker Compose（推荐）

项目根目录提供 `.dockerignore`、`deploy/Dockerfile` 与 `deploy/docker-compose.yml`。镜像构建流程为：Node 构建前端，Go 构建后端，Alpine 运行；数据目录挂载到宿主机。

```bash
# 1) 准备环境变量（可选，用于国内提速）
cat > deploy/.env <<'EOF'
NPM_REGISTRY=https://registry.npmmirror.com
GOPROXY=https://goproxy.cn,direct
EOF

# 2) 构建并启动
docker compose -f deploy/docker-compose.yml up -d --build
docker compose -f deploy/docker-compose.yml ps
docker compose -f deploy/docker-compose.yml logs -f

# 3) 健康检查
curl -s http://127.0.0.1:18090/api/health
```

- 访问地址：`http://服务器IP:18090`。默认端口为 18090；如需只允许本机访问，把映射改为 `127.0.0.1:18090:18090`，由 Nginx 对外。
- 用户数据保存在宿主机 `deploy/data/`（容器内 `/app/data`），SQLite 文件为 `store.db`。升级或迁移时请先停止容器，再复制整个目录。
- 首次启动如果同目录存在旧版 `store.json`，会自动迁移为 `store.db`，旧文件改名为 `store.json.migrated-时间` 保留。
- 服务器需要能访问 `api.bilibili.com` 与 `*.bilivideo.com`（视频代理依赖外网）。
- 数据层为单实例设计，不要使用 `--scale` 启动多个副本。

配套 Nginx 示例见 `deploy/nginx-studyhub.conf`，其中对 `/api/stream/bili/` 关闭缓冲并放大超时，保证视频拖动流畅。

### 方式二：systemd + Nginx

```bash
bash deploy/package-linux.sh          # 在开发机打包 Linux 部署包
scp deploy/studyhub-linux-amd64.tar.gz root@服务器IP:/opt/
ssh root@服务器IP
cd /opt && tar -xzf studyhub-linux-amd64.tar.gz && mv studyhub /opt/studyhub
cd /opt/studyhub && chmod +x studyhub-server && mkdir -p data
sudo cp deploy/studyhub.service /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now studyhub
```

- 服务单元默认执行：`studyhub-server -addr :18090 -web web/dist -data /opt/studyhub/data/store.db`。
- 内容与媒体已内嵌，运行时只需要二进制、`web/dist` 和可写的数据目录。
- 配置 Nginx 反向代理到 `127.0.0.1:18090`，示例配置已包含视频流专用 location。

### 发布新版 Android 客户端

1. 在开发机执行 `node android/build.mjs --url=https://studying.hutaomu.cn/`，产物会同步到 `web/public/downloads/studyhub-app.apk`。
2. 执行 `cd web && npm run build`，让新 APK 进入 `web/dist/downloads/`。
3. 在后台「站点设置 - APP 版本」填写最新版本号与更新说明；旧版客户端会收到更新提示，并可在应用内下载安装。

### 部署检查清单

- `curl http://127.0.0.1:18090/api/health` 返回 `ok`。
- 首页、知识点页（视频可播放）、题库、资料下载、VIP 领取正常。
- 注册第一个账号后自动成为管理员，`/admin` 可进入。
- `/downloads/studyhub-app.apk` 可下载，`Content-Type` 为 `application/vnd.android.package-archive`。
- `data/` 目录（`store.db` 与 WAL）可写，并已纳入备份。
- 反向代理下视频拖动（Range 206）正常。

---

## 十一、安全与运维注意事项

- 数据库文件包含用户资料、密码哈希与会话令牌，请勿提交到代码仓库，也不要公开备份文件。
- 生产签名证书请单独保管。使用不同证书重新构建的 APK 无法覆盖安装已有版本。
- 站点没有默认管理员：部署后请立即注册第一个账号（自动成为管理员），或使用 `-make-admin` 指定。
- 后台默认没有二次验证，请使用强密码，并避免在公网直接暴露管理入口。
- 备份请遵循「先停服务再复制整个数据目录」的原则，尤其是使用文件级备份时。
- 前后端同一进程单实例运行；如需水平扩展，需要先把存储层替换为支持多实例的数据库。

---

## 十二、已验证项

- 后端 `go vet` 与 `go build` 通过；`tools/verify-api.mjs` 共 215 项断言全部通过，覆盖内容、认证、会话、收藏、历史、评论与举报、判分与错题本、笔记与要点掌握、设置同步、消息、番茄钟、导出与注销、反馈、推荐、管理后台全部模块、维护模式、APK 下载与边界状态码。
- SQLite 存储层：真实旧数据自动迁移成功（旧 `store.json` 导入 `store.db`，旧文件改名保留）；API 回归在同一数据库上连续两轮通过（中间重启进程）；提交后强制结束进程再启动，数据仍在；后台备份导出与数据大小统计正常；Linux amd64 交叉编译通过。
- 前端 `npm run build` 通过；浏览器实测首页、游客与登录态的「我的」、设置面板、知识点页（长按 2 倍速与恢复、双击快进、滑动调节）、评论、消息、番茄钟、注册引导、管理后台各页面。
- 番茄钟网页与原生协作协议使用模拟桥接验证了八种时序（网页先到点、原生先到点、熄屏结算后亮屏、两边同时到点、页面关闭后重开、通知栏结束、原生丢失后重挂、超时结算），均只结算一次、只上报一次。
- Android APK：签名校验通过（v1、v2、v3），清单核对包名、版本 1.1.0、权限、前台服务类型、接收器与 Provider 齐全；站点下载接口返回 200 并带附件头。
- 未验证项：APK 尚未在真实手机上安装运行（响铃、锁屏提醒、开机续计时、应用内更新需要真机确认）；开发机未执行 Docker 构建（服务器上已成功构建）。

---

## 十三、素材来源与版权

- 知识点视频来自哔哩哔哩公开视频，由 `tools/fetch-bili.mjs` 搜索匹配并校验可播放后写入 `server/content/bili-map.json`。视频版权归各 UP 主与哔哩哔哩所有；每个知识点页展示 UP 主、视频标题与源视频地址，本站仅用于学习与交流。
- `server/media/` 中的备用短片为公开示例素材（Sintel 预告片与 Big Buck Bunny 来自 Blender Foundation，CC-BY 3.0；flower 来自 MDN，CC0；jellyfish 来自 test-videos.co.uk）。
- 学科图标、界面图标、广告海报与视频封面均为项目内手绘 SVG，无第三方图标库。
- 前端依赖 Vue 3、Vue Router 4、Vite 6 与 `@vitejs/plugin-vue`（均为 MIT 许可证）；后端唯一第三方依赖为 `modernc.org/sqlite`（BSD-3-Clause）。
- 本站为个人非商业学习项目，所有内容仅供学习、交流与娱乐使用。若内容原作者不希望被展示，请联系移除。

开发者：邱息

---

## 十四、许可证

本项目源代码使用 MIT License，详见仓库根目录的 `LICENSE` 文件。

MIT 许可仅覆盖本项目的源代码。以下内容不在此许可范围内，其版权归各自作者所有：

- 知识点视频：哔哩哔哩公开视频，版权归各 UP 主与哔哩哔哩所有。
- `server/media/` 中的示例短片：Sintel 预告片与 Big Buck Bunny（Blender Foundation，CC-BY 3.0）、flower（MDN，CC0）、jellyfish（test-videos.co.uk）。
- 前端与后端依赖库：Vue 3、Vue Router 4、Vite 6、`@vitejs/plugin-vue`（MIT）、`modernc.org/sqlite`（BSD-3-Clause）。

如需将本项目用于商业用途，请自行确认上述第三方内容的授权情况。

