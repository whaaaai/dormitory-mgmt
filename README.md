# 宿舍管理系统

基于 Go + Gin + MySQL 的宿舍管理系统，包含学生管理、楼栋/房间管理、入住登记、退房办理和报修管理等功能。

## 功能模块

- **仪表盘** - 统计学生、楼栋、房间、床位和待处理报修数量
- **学生管理** - 学生信息的增删改查
- **楼栋管理** - 男生/女生宿舍楼栋管理
- **房间管理** - 房间床位配置与入住情况
- **入住管理** - 办理入住、退房，自动更新床位占用
- **报修管理** - 报修提交与状态流转（待处理 → 处理中 → 已完成）

## 技术栈

- Go 1.22 + Gin
- GORM + MySQL
- JWT 认证
- 原生 HTML/CSS/JS 前端

## 快速开始

### 1. 准备 MySQL 数据库

```sql
CREATE DATABASE dormitory_mgmt CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 2. 配置环境变量

```bash
cp .env.example .env
```

编辑 `.env` 文件，填入你的 MySQL 连接信息：

```
PORT=8080
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=dormitory_mgmt
JWT_SECRET=change-this-secret-key
```

### 3. 安装依赖并运行

```bash
go mod tidy
export $(cat .env | xargs)   # macOS/Linux 加载环境变量
go run main.go
```

### 4. 访问系统

打开浏览器访问 http://localhost:8080

默认管理员账号：
- 用户名：`admin`
- 密码：`admin123`

## API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/login | 登录 |
| GET | /api/dashboard | 仪表盘统计 |
| CRUD | /api/students | 学生管理 |
| CRUD | /api/buildings | 楼栋管理 |
| CRUD | /api/rooms | 房间管理 |
| GET/POST | /api/allocations | 住宿记录 |
| PUT | /api/allocations/:id/checkout | 办理退房 |
| CRUD | /api/repairs | 报修管理 |

除 `/api/login` 外，所有 API 需要在请求头携带 `Authorization: Bearer <token>`。

## 项目结构

```
dormitory-mgmt/
├── main.go              # 入口
├── config/              # 配置
├── database/            # 数据库连接与迁移
├── models/              # 数据模型
├── handlers/            # 请求处理器
├── middleware/          # JWT 中间件
├── routes/              # 路由
├── templates/           # HTML 页面
└── static/              # 静态资源
```
