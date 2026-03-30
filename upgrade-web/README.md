# 设备升级管理系统 - Web 前端

基于 Vue 3 + Element Plus 的设备升级管理系统前端界面。

## 技术栈

- Vue 3.4+ (Composition API)
- Vite 5.x (构建工具)
- Element Plus 2.x (UI 组件库)
- Vue Router 4.x (路由管理)
- Pinia 2.x (状态管理)
- Axios (HTTP 客户端)
- TypeScript 5.x (类型支持)
- ECharts 5.x (数据可视化)

## 功能模块

- ✅ 仪表盘 - 系统状态监控
- ✅ 设备管理 - 设备列表、详情、分组
- 🚧 版本管理 - 版本列表、上传、升级历史
- 🚧 配置管理 - 配置编辑、下发、历史
- 🚧 文件管理 - 日志和数据库文件管理
- 🚧 命令管理 - 命令队列和执行历史

## 快速开始

### 1. 安装依赖

```bash
npm install
```

### 2. 启动开发服务器

```bash
npm run dev
```

访问：http://localhost:5173

### 3. 构建生产版本

```bash
npm run build
```

输出目录：`dist/`

### 4. 预览生产构建

```bash
npm run preview
```

## 开发

### 代码格式化

```bash
npm run format
```

### 代码检查

```bash
npm run lint
```

## 项目结构

```
upgrade-web/
├── public/                      # 静态资源
├── src/
│   ├── api/                     # API 接口层
│   ├── assets/                  # 资源文件
│   ├── components/              # 公共组件
│   ├── router/                  # 路由配置
│   ├── stores/                  # 状态管理
│   ├── types/                   # TypeScript 类型
│   ├── utils/                   # 工具函数
│   ├── views/                   # 页面组件
│   ├── App.vue                  # 根组件
│   └── main.ts                  # 入口文件
├── .env.development             # 开发环境配置
├── .env.production              # 生产环境配置
├── index.html
├── package.json
├── tsconfig.json
├── vite.config.ts
└── README.md
```

## 环境配置

### 开发环境

编辑 `.env.development` 文件：

```env
VITE_API_BASE_URL=http://localhost:8080/api
VITE_WS_URL=ws://localhost:8080/ws
```

### 生产环境

编辑 `.env.production` 文件：

```env
VITE_API_BASE_URL=/api
VITE_WS_URL=/ws
```

## 部署

### 方式 1：静态文件服务器

将 `dist/` 目录部署到 Nginx、Apache 或 Caddy 等静态文件服务器。

Nginx 配置示例：

```nginx
server {
    listen 80;
    server_name your-domain.com;
    root /path/to/dist;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /api {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### 方式 2：与后端集成

将 `dist/` 目录复制到后端服务器的静态文件目录。

### 方式 3：CDN

上传到 OSS/S3，配置 CDN 加速。

## 开发规范

### 命名规范

- 组件：PascalCase（DeviceList.vue）
- 文件夹：kebab-case（device-management）
- 变量/函数：camelCase（fetchDevices）
- 常量：UPPER_SNAKE_CASE（API_BASE_URL）

### 代码风格

- 使用 Composition API
- 使用 TypeScript
- 使用 ESLint + Prettier
- 单文件组件顺序：template → script → style

## 浏览器支持

- Chrome >= 87
- Firefox >= 78
- Safari >= 14
- Edge >= 88

## 许可证

MIT License
