<template>
  <div class="command-queue">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>命令队列</span>
          <el-button type="primary" @click="handleRefresh">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>

      <el-alert
        title="命令队列说明"
        type="info"
        :closable="false"
        style="margin-bottom: 20px"
      >
        显示所有设备当前待处理的命令，这些命令将在设备下次心跳时下发
      </el-alert>

      <div v-loading="loading">
        <div v-if="Object.keys(pendingCommands).length === 0" style="text-align: center; padding: 40px">
          <el-empty description="当前没有待处理的命令" />
        </div>

        <div v-else>
          <el-collapse v-model="activeDevices">
            <el-collapse-item
              v-for="(data, deviceId) in pendingCommands"
              :key="deviceId"
              :name="deviceId"
            >
              <template #title>
                <div style="display: flex; align-items: center; width: 100%">
                  <el-tag type="primary" style="margin-right: 10px">{{ deviceId }}</el-tag>
                  <span style="margin-right: 10px">{{ data.device_name }}</span>
                  <el-badge :value="data.commands.length" type="warning" />
                </div>
              </template>

              <el-table :data="data.commands" style="width: 100%">
                <el-table-column prop="id" label="命令ID" width="280" />
                <el-table-column prop="type" label="命令类型" width="180">
                  <template #default="{ row }">
                    <el-tag :type="getCommandTypeColor(row.type)">
                      {{ getCommandTypeLabel(row.type) }}
                    </el-tag>
                  </template>
                </el-table-column>
                <el-table-column prop="priority" label="优先级" width="100" align="center">
                  <template #default="{ row }">
                    <el-tag :type="getPriorityColor(row.priority)" size="small">
                      {{ row.priority }}
                    </el-tag>
                  </template>
                </el-table-column>
                <el-table-column prop="status" label="状态" width="100">
                  <template #default="{ row }">
                    <el-tag :type="getStatusColor(row.status)" size="small">
                      {{ getStatusLabel(row.status) }}
                    </el-tag>
                  </template>
                </el-table-column>
                <el-table-column label="参数" min-width="200">
                  <template #default="{ row }">
                    <div v-if="row.params" style="font-size: 12px; color: #606266">
                      {{ JSON.stringify(row.params) }}
                    </div>
                    <span v-else style="color: #909399">-</span>
                  </template>
                </el-table-column>
                <el-table-column prop="created_at" label="创建时间" width="180">
                  <template #default="{ row }">
                    {{ formatTime(row.created_at) }}
                  </template>
                </el-table-column>
                <el-table-column prop="expires_at" label="过期时间" width="180">
                  <template #default="{ row }">
                    {{ formatTime(row.expires_at) }}
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="100" fixed="right">
                  <template #default="{ row }">
                    <el-button
                      type="danger"
                      size="small"
                      link
                      @click="handleCancelCommand(row.id)"
                    >
                      取消
                    </el-button>
                  </template>
                </el-table-column>
              </el-table>
            </el-collapse-item>
          </el-collapse>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import { useAppStore } from '@/stores/app'
import { getAllPendingCommands, cancelCommand } from '@/api/command'
import { formatTime } from '@/utils/format'

const appStore = useAppStore()
const loading = ref(false)
const pendingCommands = ref<Record<string, any>>({})
const activeDevices = ref<string[]>([])

const commandTypeLabels: Record<string, string> = {
  upgrade: '升级',
  restart: '重启',
  client_config_download: '客户端配置下载',
  client_config_upload: '客户端配置上传',
  app_config_download: '应用配置下载',
  app_config_upload: '应用配置上传',
  db_upload: '数据库上传',
  collect_logs: '收集日志'
}

onMounted(() => {
  appStore.setPageTitle('命令队列')
  fetchData()
})

async function fetchData() {
  loading.value = true
  try {
    const response = await getAllPendingCommands()
    pendingCommands.value = response.pending_commands || {}
    // 默认展开第一个设备
    if (Object.keys(pendingCommands.value).length > 0) {
      activeDevices.value = [Object.keys(pendingCommands.value)[0]]
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取命令队列失败')
  } finally {
    loading.value = false
  }
}

function handleRefresh() {
  fetchData()
}

function getCommandTypeLabel(type: string) {
  return commandTypeLabels[type] || type
}

function getCommandTypeColor(type: string) {
  const colors: Record<string, string> = {
    upgrade: 'danger',
    restart: 'warning',
    client_config_download: 'primary',
    app_config_download: 'primary',
    collect_logs: 'info',
    db_upload: 'info'
  }
  return colors[type] || ''
}

function getPriorityColor(priority: number) {
  if (priority >= 10) return 'danger'
  if (priority >= 7) return 'warning'
  if (priority >= 5) return 'primary'
  return 'info'
}

function getStatusLabel(status: string) {
  const labels: Record<string, string> = {
    pending: '待发送',
    sent: '已发送',
    success: '成功',
    failed: '失败',
    expired: '已过期',
    cancelled: '已取消'
  }
  return labels[status] || status
}

function getStatusColor(status: string) {
  const colors: Record<string, string> = {
    pending: 'warning',
    sent: 'primary',
    success: 'success',
    failed: 'danger',
    expired: 'info',
    cancelled: 'info'
  }
  return colors[status] || ''
}

async function handleCancelCommand(commandId: string) {
  try {
    await ElMessageBox.confirm('确定要取消这个命令吗？', '取消命令', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await cancelCommand(commandId)
    ElMessage.success('命令已取消')
    fetchData()
  } catch (error) {
    // 用户取消
  }
}
</script>

<style scoped lang="scss">
.command-queue {
  padding: 20px;

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}
</style>
