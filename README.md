# Voting System - 在线投票系统

## 项目介绍

在线投票系统是一个功能完整的Web应用，支持创建多种类型的投票、实时投票统计、评论互动、用户社交等功能。采用功能模块化架构设计，各模块独立解耦。

## 技术栈

- Go 1.21+
- Gin Web Framework
- SQLite (modernc.org/sqlite 纯Go驱动)
- JWT 认证
- RESTful API

## 项目结构

```
voting-system/
├── main.go                    # 入口文件
├── config.yaml                # 配置文件
├── Dockerfile                 # Docker构建
├── core/                      # 核心基础设施
│   ├── auth/                  # JWT认证
│   ├── cache/                 # 内存缓存
│   ├── config/                # 配置管理
│   ├── database/              # 数据库初始化与迁移
│   ├── logger/                # 日志
│   ├── pagination/            # 分页
│   ├── response/              # 统一响应
│   ├── server/                # 服务器与中间件
│   └── validator/             # 参数校验
└── feature/                   # 功能模块
    ├── user/                  # 用户认证与管理
    ├── poll/                  # 投票管理
    ├── vote/                  # 投票执行
    ├── comment/               # 评论系统
    ├── tag/                   # 标签管理
    ├── report/                # 举报管理
    ├── notification/          # 通知系统
    ├── audit/                 # 审计日志
    ├── stat/                  # 数据统计
    ├── search/                # 搜索功能
    ├── group/                 # 投票分组
    ├── favorite/              # 收藏功能
    ├── follow/                # 关注系统
    ├── profile/               # 用户资料
    ├── template/              # 投票模板
    ├── share/                 # 分享链接
    ├── export/                # 数据导出
    ├── activity/              # 用户活动
    └── blacklist/             # 黑名单
```

## 功能模块

### 用户系统
- 注册/登录 (JWT)
- 个人资料管理
- 密码修改
- 管理员用户管理

### 投票核心
- 创建投票(单选/多选/匿名)
- 投票选项管理
- 投票时间设置
- 投票结果实时统计
- 投票浏览量/投票量统计

### 社交功能
- 评论与回复
- 评论点赞
- 用户关注/粉丝
- 黑名单管理
- 收藏投票

### 内容管理
- 标签系统
- 投票分组
- 投票模板
- 分享链接(含使用次数/过期时间)

### 数据与统计
- 仪表盘统计
- 投票趋势分析
- 热门投票排行
- 用户活动记录
- 数据导出(CSV/JSON)

### 管理功能
- 举报处理
- 审计日志
- 用户状态管理
- 投票状态管理

## API概览

| 模块 | 路径 | 说明 |
|------|------|------|
| 认证 | POST /api/v1/auth/register | 用户注册 |
| 认证 | POST /api/v1/auth/login | 用户登录 |
| 投票 | GET/POST /api/v1/polls | 投票列表/创建 |
| 投票 | GET/PUT/DELETE /api/v1/polls/:id | 投票详情/更新/删除 |
| 投票 | POST /api/v1/votes | 执行投票 |
| 评论 | GET/POST /api/v1/polls/:poll_id/comments | 评论列表/创建 |
| 标签 | GET /api/v1/tags | 标签列表 |
| 收藏 | POST/DELETE /api/v1/favorites/:poll_id | 收藏/取消收藏 |
| 关注 | POST/DELETE /api/v1/users/:user_id/follow | 关注/取关 |
| 通知 | GET /api/v1/notifications | 通知列表 |
| 统计 | GET /api/v1/stats/dashboard | 仪表盘数据 |
| 导出 | GET /api/v1/polls/:id/export/csv | 导出CSV |
| 分享 | GET /api/v1/share/:code | 通过分享码访问 |

## 快速开始

```bash
# 开发运行
go run main.go

# 编译
go build -o voting-system main.go

# Docker运行
docker build -t voting-system .
docker run -p 8082:8082 voting-system
```

默认管理员: admin / admin123
