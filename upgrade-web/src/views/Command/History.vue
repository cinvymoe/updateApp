<template>
  <div class="command-history">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>执行历史</span>
          <div>
            <el-button @click="handleCleanup">
              <el-icon><Delete /></el-icon>
              清理历史
            </el-button>
            <el-button type="primary" @click="handleRefresh">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>
        </div>
      </template>

      <!-- 统计信息 -->
      <el-row :gutter="20" style="margin-bottom: 20px">
        <el-col :span="6">
          <el-statistic title="总命令数" :value="statistics.total || 0" />
        </el-col>
        <el-col :span="6">
          <el-statistic title="成功" :value="statistics.success_count || 0">
            <template #suffix>
              <span style="color: #67c23a">✓</span>
            </template>
          </el-statistic>
        </el-col>
        <el-col :span="6">
          <el-statistic title="失败" :value="statistics.failed_count || 0">
            <template #suffix>
              <span style="color: #f56c6c">✗</span>
            </template>
          </el-statistic>
        </el-col>
        <el-col :span="6">
          <el-statistic title="成功率" :value="statistics.success_rate || 0" :precision="1">
            <template #suffix>%</template>
          </el-statistic>
        </el-col>
      </el-row>

      <!-- 筛选工具栏 -->
      <div class="toolbar">
        <el-input
          v-model="filters.deviceId"
          placeholder="设备ID"
          style="width: 200px"
          clearable
          @change="handleFilter"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>

        <el-select
          v-model="filters.status"
          placeholder="状态筛选"
          clearable
          style="width: 150px"
          @change="handleFilter"
        >
          <el-option label="待发送" value="pending" />
          <el-option label="已发送" value="sent" />
          <el-option label="成功" value="success" />
          <el-option label="失败" value="failed" />
          <el-option label="已过期" value="expired" />
          <el-option label="已取消" value="cancelled" />
        </el-select>

        <el-date-picker
          v-model="dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          style="width: 300px"
          @change="handleDateChange"
        />
      </div>

      <!-- 命令历史表格 -->
      <el-table :data="commands" v-loading="loading" style="margin-top: 20px">
        <el-table-column prop="command_id" label="命令ID" width="280" show-overflow-tooltip />
        <el-table-column prop="device_id" label="设备ID" width="150" />
        <el-table-column prop="type" label="命令类型" width="150">
          <template #default="{ row }">
            <el-tag :type="getCommandTypeColor(row.type)" size="small">
              {{ getCommandTypeLabel(row.type) }}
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
        <el-table-column prop="priority" label="优先级" width="80" align="center" />
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="executed_at" label="执行时间" width="180">
          <template #default="{ row }">
            {{ row.executed_at ? formatTime(row.executed_at) : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="耗时" width="100">
          <template #default="{ row }">
            <span v-if="row.executed_at && row.sent_at">
              {{ calculateDuration(row.sent_at, row.executed_at) }}
            </span>
            <span v-else style="color: #909399">-</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" size="small" link @click="viewDetail(row)">
              详情
            </el-button>
            <el-button type="danger" size="small" link @click="handleDelete(row.command_id)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :page-sizes="[10, 20, 50, 100]"
        :total="pagination.total"
        layout="total, sizes, prev, pager, next, jumper"
        style="margin-top: 20px; justify-content: flex-end"
        @size-change="handleSizeChange"
        @current-change="handlePageChange"
      />
    </el-card>

    <!-- 命令详情对话框 -->
    <el-dialog v-model="detailDialogVisible" title="命令详情" width="600px">
      <el-descriptions :column="1" border v-if="selectedCommand">
        <el-descriptions-item label="命令ID">{{ selectedCommand.command_id }}</el-descriptions-item>
        <el-descriptions-item label="设备ID">{{ selectedCommand.device_id }}</el-descriptions-item>
        <el-descriptions-item label="命令类型">
          <el-tag :type="getCommandTypeColor(selectedCommand.type)">
            {{ getCommandTypeLabel(selectedCommand.type) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getStatusColor(selectedCommand.status)">
            {{ getStatusLabel(selectedCommand.status) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="优先级">{{ selectedCommand.priority }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ formatTime(selectedCommand.created_at) }}</el-descriptions-item>
        <el-descriptions-item label="发送时间">
          {{ selectedCommand.sent_at ? formatTime(selectedCommand.sent_at) : '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="执行时间">
          {{ selectedCommand.executed_at ? formatTime(selectedCommand.executed_at) : '-' }}
        </el-descriptions-item>
        <el-descriptions-item label="过期时间">{{ formatTime(selectedCommand.expires_at) }}</el-descriptions-item>
        <el-descriptions-item label="参数">
          <pre style="margin: 0">{{ JSON.stringify(selectedCommand.params, null, 2) }}</pre>
        </el-descriptions-item>
        <el-descriptions-item label="执行结果" v-if="selectedCommand.result">
          {{ selectedCommand.result }}
        </el-descriptions-item>
        <el-descriptions-item label="错误信息" v-if="selectedCommand.error_message">
          <span style="color: #f56c6c">{{ selectedCommand.error_message }}</span>
        </el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, reactive } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Delete, Search } from '@element-plus/icons-vue'
import { useAppStore } from '@/stores/app'
import {
  getCommandHistory,
  getCommandStatistics,
  deleteCommandHistory,
  cleanupCommandHistory
} from '@/api/command'
import { formatTime } from '@/utils/format'

const appStore = useAppStore()
const loading = ref(false)
const commands = ref<any[]>([])
const statistics = ref<any>({})
const detailDialogVisible = ref(false)
const selectedCommand = ref<any>(null)
const dateRange = ref<[Date, Date] | null>(null)

const filters = reactive({
  deviceId: '',
  status: ''
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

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
  appStore.setPageTitle('执行历史')
  // 默认显示最近7天
  const end = new Date()
  const start = new Date()
  start.setDate(start.getDate() - 7)
  dateRange.value = [start, end]
  
  fetchData()
  fetchStatistics()
})

async function fetchData() {
  loading.value = true
  try {
    const params: any = {
      page: pagination.page,
      page_size: pagination.pageSize
    }

    if (filters.deviceId) {
      params.device_id = filters.deviceId
    }

    if (filters.status) {
      params.status = filters.status
    }

    const response = await getCommandHistory(params)
    commands.value = response.commands || []
    pagination.total = response.total || 0
  } catch (error: any) {
    ElMessage.error(error.message || '获取命令历史失败')
  } finally {
    loading.value = false
  }
}

async function fetchStatistics() {
  try {
    const params: any = {}

    if (filters.deviceId) {
      params.device_id = filters.deviceId
    }

    if (dateRange.value) {
      params.start_time = dateRange.value[0].toISOString()
      params.end_time = dateRange.value[1].toISOString()
    }

    const response = await getCommandStatistics(params)
    statistics.value = response.statistics || {}
  } catch (error: any) {
    console.error('获取统计信息失败:', error)
  }
}

function handleRefresh() {
  fetchData()
  fetchStatistics()
}

function handleFilter() {
  pagination.page = 1
  fetchData()
  fetchStatistics()
}

function handleDateChange() {
  fetchStatistics()
}

function handlePageChange() {
  fetchData()
}

function handleSizeChange() {
  pagination.page = 1
  fetchData()
}

function viewDetail(command: any) {
  selectedCommand.value = command
  detailDialogVisible.value = true
}

async function handleDelete(commandId: string) {
  try {
    await ElMessageBox.confirm('确定要删除这条命令历史吗？', '删除确认', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    await deleteCommandHistory(commandId)
    ElMessage.success('删除成功')
    fetchData()
    fetchStatistics()
  } catch (error) {
    // 用户取消
  }
}

async function handleCleanup() {
  try {
    const { value } = await ElMessageBox.prompt('请输入要保留的天数（将删除更早的历史记录）', '清理历史', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputPattern: /^\d+$/,
      inputErrorMessage: '请输入有效的天数',
      inputValue: '30'
    })

    const days = parseInt(value)
    const response = await cleanupCommandHistory(days)
    ElMessage.success(response.message || '清理成功')
    fetchData()
    fetchStatistics()
  } catch (error) {
    // 用户取消
  }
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

function calculateDuration(start: string, end: string) {
  const startTime = new Date(start).getTime()
  const endTime = new Date(end).getTime()
  const duration = (endTime - startTime) / 1000

  if (duration < 60) {
    return `${duration.toFixed(1)}秒`
  } else if (duration < 3600) {
    return `${(duration / 60).toFixed(1)}分钟`
  } else {
    return `${(duration / 3600).toFixed(1)}小时`
  }
}
</script>

<style scoped lang="scss">
.command-history {
  padding: 20px;

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .toolbar {
    display: flex;
    gap: 16px;
    align-items: center;
  }
}
</style>
