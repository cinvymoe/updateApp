import { createRouter, createWebHistory, RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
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
    redirect: '/device/list',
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
    redirect: '/version/list',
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
    redirect: '/config/list',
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
    redirect: '/upload/logs',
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
    redirect: '/command/queue',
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

// 路由守卫
router.beforeEach((to, from, next) => {
  // 设置页面标题
  if (to.meta.title) {
    document.title = `${to.meta.title} - 设备升级管理系统`
  }
  next()
})

export default router
