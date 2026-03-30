# 前端架构设计文档

## 技术栈

- Vue 3.4+ (Composition API)
- Vite 5.x (构建工具)
- Element Plus 2.x (UI 组件库)
- Vue Router 4.x (路由管理)
- Pinia 2.x (状态管理)
- Axios (HTTP 客户端)
- TypeScript 5.x (类型支持)
- ECharts 5.x (数据可视化)

## 项目结构

```
upgrade-web/
├── public/                      # 静态资源
│   └── favicon.ico
├── src/
│   ├── api/                     # API 接口层
│   │   ├── device.ts            # 设备相关接口
│   │   ├── version.ts           # 版本管理接口
│   │   ├── config.ts            # 配置管理接口
│   │   ├── command.ts           # 命令管理接口
│   │   ├── group.ts             # 分组管理接口
│   │   └── upload.ts            # 文件上传接口
│   ├── assets/                  # 资源文件
│   │   ├── styles/              # 样式文件
│   │   │   ├── index.scss       # 全局样式
│   │   │   └── variables.scss   # 样式变量
│   │   └── images/              # 图片资源
│   ├── components/              # 公共组件
│   │   ├── Layout/              # 布局组件
│   │   │   ├── Header.vue       # 顶部导航
│   │   │   ├── Sidebar.vue      # 侧边栏
│   │   │   └── Footer.vue       # 底部
│   │   ├── DeviceCard.vue       # 设备卡片
│   │   ├── StatusTag.vue        # 状态标签
│   │   ├── VersionBadge.vue     # 版本徽章
│   │   └── ConfirmDialog.vue    # 确认对话框
│   ├── composables/             # 组合式函数
│   │   ├── useDevice.ts         # 设备操作
│   │   ├── useVersion.ts        # 版本操作
│   │   ├── useWebSocket.ts      # WebSocket 连接
│   │   └── usePolling.ts        # 轮询刷新
│   ├── router/                  # 路由配置
│   │   └── index.ts
│   ├── stores/                  # 状态管理
│   │   ├── device.ts            # 设备状态
│   │   ├── version.ts           # 版本状态
│   │   ├── user.ts              # 用户状态
│   │   └── app.ts               # 应用状态
│   ├── types/                   # TypeScript 类型定义
│   │   ├── device.ts
│   │   ├── version.ts
│   │   ├── command.ts
│   │   └── api.ts
│   ├── utils/                   # 工具函数
│   │   ├── request.ts           # Axios 封装
│   │   ├── format.ts            # 格式化工具
│   │   ├── validate.ts          # 验证工具
│   │   └── constants.ts         # 常量定义
│   ├── views/                   # 页面组件
│   │   ├── Dashboard/           # 仪表盘
│   │   │   └── index.vue
│   │   ├── Device/              # 设备管理
│   │   │   ├── List.vue         # 设备列表
│   │   │   ├── Detail.vue       # 设备详情
│   │   │   └── Group.vue        # 设备分组
│   │   ├── Version/             # 版本管理
│   │   │   ├── List.vue         # 版本列表
│   │   │   ├── Upload.vue       # 版本上传
│   │   │   └── History.vue      # 升级历史
│   │   ├── Config/              # 配置管理
│   │   │   ├── List.vue         # 配置列表
│   │   │   ├── Editor.vue       # 配置编辑器
│   │   │   └── History.vue      # 配置历史
│   │   ├── Upload/              # 文件管理
│   │   │   ├── Logs.vue         # 日志文件
│   │   │   └── Database.vue     # 数据库文件
│   │   └── Command/             # 命令管理
│   │       ├── Queue.vue        # 命令队列
│   │       └── History.vue      # 执行历史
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

## 核心功能模块

### 1. 仪表盘 (Dashboard)

展示系统整体状态和关键指标。

**功能点：**
- 设备总数统计（在线/离线/升级中）
- 版本分布图表
- 最近升级记录
- 设备状态实时监控
- 告警信息展示

**组件：**
- 统计卡片（设备数量、在线率、升级成功率）
- 饼图（版本分布）
- 折线图（升级趋势）
- 表格（最近活动）

### 2. 设备管理 (Device Management)

管理所有设备的信息和状态。

**功能点：**
- 设备列表（分页、搜索、筛选）
- 设备详情（基本信息、硬件信息、运行状态）
- 设备分组管理
- 批量操作（升级、重启、配置下发）
- 设备在线状态监控
- 心跳记录查看

**页面：**
- 设备列表页
- 设备详情页
- 设备分组页

### 3. 版本管理 (Version Management)

管理产品版本和升级包。

**功能点：**
- 产品列表
- 版本列表（按产品）
- 版本上传（app.bin、app.db、app_config.toml）
- 版本详情（文件信息、校验和）
- 版本删除
- 灰度发布配置

**页面：**
- 版本列表页
- 版本上传页
- 升级历史页

### 4. 配置管理 (Config Management)

管理设备配置文件。

**功能点：**
- 配置文件列表（按设备）
- 配置编辑器（TOML 格式）
- 配置下发（单个/批量）
- 配置获取（从设备拉取）
- 配置历史查看
- 配置回滚

**页面：**
- 配置列表页
- 配置编辑器页
- 配置历史页

### 5. 文件管理 (Upload Management)

管理设备上传的文件。

**功能点：**
- 日志文件列表
- 数据库文件列表
- 文件下载
- 文件删除
- 请求设备上传
- 文件预览（日志）

**页面：**
- 日志文件页
- 数据库文件页

### 6. 命令管理 (Command Management)

管理远程命令队列。

**功能点：**
- 命令队列查看
- 命令下发（升级、重启、配置同步）
- 命令取消
- 命令重试
- 执行历史
- 执行结果查看

**页面：**
- 命令队列页
- 执行历史页

## 数据流设计

### 1. API 层

使用 Axios 封装统一的 HTTP 请求。

```typescript
// src/utils/request.ts
import axios from 'axios'

const request = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL,
  timeout: 10000
})

// 请求拦截器
request.interceptors.request.use(config => {
  // 添加 token
  return config
})

// 响应拦截器
request.interceptors.response.use(
  response => response.data,
  error => {
    // 统一错误处理
    return Promise.reject(error)
  }
)
```

### 2. 状态管理

使用 Pinia 管理全局状态。

```typescript
// src/stores/device.ts
import { defineStore } from 'pinia'

export const useDeviceStore = defineStore('device', {
  state: () => ({
    devices: [],
    currentDevice: null,
    loading: false
  }),
  
  actions: {
    async fetchDevices() {
      this.loading = true
      // API 调用
      this.loading = false
    },
    
    async fetchDeviceDetail(deviceId: string) {
      // API 调用
    }
  }
})
```

### 3. 组合式函数

封装可复用的业务逻辑。

```typescript
// src/composables/useDevice.ts
import { ref } from 'vue'
import { getDeviceList } from '@/api/device'

export function useDevice() {
  const devices = ref([])
  const loading = ref(false)
  
  const fetchDevices = async () => {
    loading.value = true
    try {
      devices.value = await getDeviceList()
    } finally {
      loading.value = false
    }
  }
  
  return {
    devices,
    loading,
    fetchDevices
  }
}
```

## 路由设计

```typescript
// src/router/index.ts
import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    redirect: '/dashboard'
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/views/Dashboard/index.vue'),
    meta: { title: '仪表盘' }
  },
  {
    path: '/device',
    name: 'Device',
    children: [
      {
        path: 'list',
        name: 'DeviceList',
        component: () => import('@/views/Device/List.vue'),
        meta: { title: '设备列表' }
      },
      {
        path: 'detail/:id',
        name: 'DeviceDetail',
        component: () => import('@/views/Device/Detail.vue'),
        meta: { title: '设备详情' }
      },
      {
        path: 'group',
        name: 'DeviceGroup',
        component: () => import('@/views/Device/Group.vue'),
        meta: { title: '设备分组' }
      }
    ]
  },
  {
    path: '/version',
    name: 'Version',
    children: [
      {
        path: 'list',
        name: 'VersionList',
        component: () => import('@/views/Version/List.vue'),
        meta: { title: '版本列表' }
      },
      {
        path: 'upload',
        name: 'VersionUpload',
        component: () => import('@/views/Version/Upload.vue'),
        meta: { title: '版本上传' }
      },
      {
        path: 'history',
        name: 'VersionHistory',
        component: () => import('@/views/Version/History.vue'),
        meta: { title: '升级历史' }
      }
    ]
  },
  {
    path: '/config',
    name: 'Config',
    children: [
      {
        path: 'list',
        name: 'ConfigList',
        component: () => import('@/views/Config/List.vue'),
        meta: { title: '配置列表' }
      },
      {
        path: 'editor/:deviceId',
        name: 'ConfigEditor',
        component: () => import('@/views/Config/Editor.vue'),
        meta: { title: '配置编辑' }
      },
      {
        path: 'history/:deviceId',
        name: 'ConfigHistory',
        component: () => import('@/views/Config/History.vue'),
        meta: { title: '配置历史' }
      }
    ]
  },
  {
    path: '/upload',
    name: 'Upload',
    children: [
      {
        path: 'logs',
        name: 'UploadLogs',
        component: () => import('@/views/Upload/Logs.vue'),
        meta: { title: '日志文件' }
      },
      {
        path: 'database',
        name: 'UploadDatabase',
        component: () => import('@/views/Upload/Database.vue'),
        meta: { title: '数据库文件' }
      }
    ]
  },
  {
    path: '/command',
    name: 'Command',
    children: [
      {
        path: 'queue',
        name: 'CommandQueue',
        component: () => import('@/views/Command/Queue.vue'),
        meta: { title: '命令队列' }
      },
      {
        path: 'history',
        name: 'CommandHistory',
        component: () => import('@/views/Command/History.vue'),
        meta: { title: '执行历史' }
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
```

## UI 设计规范

### 1. 布局

- 采用经典的左侧边栏 + 顶部导航 + 内容区布局
- 侧边栏宽度：200px（可折叠）
- 顶部导航高度：60px
- 内容区：自适应，带内边距

### 2. 颜色

- 主色：Element Plus 默认蓝色 (#409EFF)
- 成功：绿色 (#67C23A)
- 警告：橙色 (#E6A23C)
- 危险：红色 (#F56C6C)
- 信息：灰色 (#909399)

### 3. 状态标识

**设备状态：**
- 在线：绿色圆点 + "在线"
- 离线：灰色圆点 + "离线"
- 升级中：蓝色圆点 + "升级中"
- 异常：红色圆点 + "异常"

**命令状态：**
- 待执行：蓝色标签
- 执行中：橙色标签
- 成功：绿色标签
- 失败：红色标签
- 已取消：灰色标签

### 4. 图标

使用 Element Plus 内置图标库：
- 设备：Monitor
- 版本：Box
- 配置：Setting
- 文件：Document
- 命令：Operation

## 实时更新机制

### 方案 1：轮询（推荐）

简单可靠，适合设备数量不多的场景。

```typescript
// src/composables/usePolling.ts
import { onMounted, onUnmounted } from 'vue'

export function usePolling(callback: () => void, interval = 5000) {
  let timer: number
  
  onMounted(() => {
    callback() // 立即执行一次
    timer = setInterval(callback, interval)
  })
  
  onUnmounted(() => {
    clearInterval(timer)
  })
}
```

### 方案 2：WebSocket（可选）

实时性更好，适合设备数量多的场景。

```typescript
// src/composables/useWebSocket.ts
import { ref, onMounted, onUnmounted } from 'vue'

export function useWebSocket(url: string) {
  const ws = ref<WebSocket | null>(null)
  const connected = ref(false)
  
  const connect = () => {
    ws.value = new WebSocket(url)
    
    ws.value.onopen = () => {
      connected.value = true
    }
    
    ws.value.onmessage = (event) => {
      // 处理消息
    }
    
    ws.value.onclose = () => {
      connected.value = false
      // 重连逻辑
    }
  }
  
  onMounted(connect)
  onUnmounted(() => ws.value?.close())
  
  return { ws, connected }
}
```

## 性能优化

### 1. 代码分割

- 路由懒加载
- 组件按需导入
- Element Plus 按需引入

### 2. 列表优化

- 虚拟滚动（设备数量 > 1000）
- 分页加载
- 搜索防抖

### 3. 缓存策略

- API 响应缓存
- 路由缓存（keep-alive）
- 静态资源缓存

## 开发规范

### 1. 命名规范

- 组件：PascalCase（DeviceList.vue）
- 文件夹：kebab-case（device-management）
- 变量/函数：camelCase（fetchDevices）
- 常量：UPPER_SNAKE_CASE（API_BASE_URL）

### 2. 代码风格

- 使用 Composition API
- 使用 TypeScript
- 使用 ESLint + Prettier
- 单文件组件顺序：template → script → style

### 3. 注释规范

- 组件顶部添加功能说明
- 复杂逻辑添加注释
- API 接口添加 JSDoc

## 部署方案

### 1. 开发环境

```bash
npm run dev
```

访问：http://localhost:5173

### 2. 生产构建

```bash
npm run build
```

输出目录：dist/

### 3. 部署方式

**方式 1：静态文件服务器**
- Nginx
- Apache
- Caddy

**方式 2：与后端集成**
- 将 dist/ 目录放到 upgrade-server/static/
- 后端提供静态文件服务

**方式 3：CDN**
- 上传到 OSS/S3
- 配置 CDN 加速

## 环境配置

### .env.development

```env
VITE_API_BASE_URL=http://localhost:8080/api
VITE_WS_URL=ws://localhost:8080/ws
```

### .env.production

```env
VITE_API_BASE_URL=/api
VITE_WS_URL=/ws
```

## 下一步

1. 初始化项目脚手架
2. 配置开发环境
3. 实现基础布局
4. 开发核心功能模块
5. 集成后端 API
6. 测试和优化
7. 部署上线

