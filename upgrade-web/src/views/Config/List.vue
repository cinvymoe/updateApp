<template>
  <div class="config-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>配置管理</span>
          <el-button type="primary" @click="handleRefresh" :loading="loading">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>

      <!-- 设备选择 -->
      <el-form :inline="true" class="filter-form">
        <el-form-item label="选择设备">
          <el-select
            v-model="selectedDeviceId"
            placeholder="请选择设备"
            filterable
            @change="handleDeviceChange"
            style="width: 300px"
          >
            <el-option
              v-for="device in devices"
              :key="device.device_id"
              :label="`${device.device_name} (${device.device_id})`"
              :value="device.device_id"
            />
          </el-select>
        </el-form-item>
      </el-form>

      <!-- 配置列表 -->
      <el-table
        v-if="selectedDeviceId"
        :data="configs"
        v-loading="loading"
        style="width: 100%"
      >
        <el-table-column prop="name" label="配置文件" width="200" />
        <el-table-column prop="type" label="类型" width="150">
          <template #default="{ row }">
            <el-tag v-if="row.type === 'app_config'" type="primary">应用配置</el-tag>
            <el-tag v-else-if="row.type === 'client_config'" type="success">客户端配置</el-tag>
            <el-tag v-else>{{ row.type }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="size" label="文件大小" width="120">
          <template #default="{ row }">
            {{ formatFileSize(row.size) }}
          </template>
        </el-table-column>
        <el-table-column prop="modified_at" label="修改时间" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.modified_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" fixed="right" width="400">
          <template #default="{ row }">
            <el-button-group>
              <el-button size="small" @click="handleView(row)">
                <el-icon><View /></el-icon>
                查看
              </el-button>
              <el-button size="small" type="primary" @click="handleEdit(row)">
                <el-icon><Edit /></el-icon>
                编辑
              </el-button>
              <el-button size="small" type="success" @click="handleDownload(row)">
                <el-icon><Download /></el-icon>
                下发
              </el-button>
              <el-button size="small" type="warning" @click="handleRequest(row)">
                <el-icon><Upload /></el-icon>
                获取
              </el-button>
            </el-button-group>
          </template>
        </el-table-column>
      </el-table>

      <el-empty v-else description="请选择设备查看配置" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, View, Edit, Download, Upload } from '@element-plus/icons-vue'
import { listDevices } from '@/api/device'
import { listDeviceConfigs, downloadConfigToDevice, requestConfigFromDevice } from '@/api/config'
import { formatFileSize, formatDateTime } from '@/utils/format'
import { useAppStore } from '@/stores/app'

const router = useRouter()
const appStore = useAppStore()

const loading = ref(false)
const devices = ref<any[]>([])
const selectedDeviceId = ref('')
const configs = ref<any[]>([])

// 加载设备列表
const loadDevices = async () => {
  try {
    const res = await listDevices()
    devices.value = res.devices || []
  } catch (error: any) {
    ElMessage.error(error.message || '加载设备列表失败')
  }
}

// 加载配置列表
const loadConfigs = async () => {
  if (!selectedDeviceId.value) return
  
  loading.value = true
  try {
    const res = await listDeviceConfigs(selectedDeviceId.value)
    configs.value = res.configs || []
  } catch (error: any) {
    ElMessage.error(error.message || '加载配置列表失败')
  } finally {
    loading.value = false
  }
}

// 设备切换
const handleDeviceChange = () => {
  loadConfigs()
}

// 刷新
const handleRefresh = () => {
  loadConfigs()
}

// 查看配置
const handleView = (row: any) => {
  router.push({
    name: 'ConfigEditor',
    params: { deviceId: selectedDeviceId.value },
    query: { type: row.type, readonly: 'true' }
  })
}

// 编辑配置
const handleEdit = (row: any) => {
  router.push({
    name: 'ConfigEditor',
    params: { deviceId: selectedDeviceId.value },
    query: { type: row.type }
  })
}

// 下发配置
const handleDownload = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要将 ${row.name} 下发到设备吗？`,
      '确认下发',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    loading.value = true
    const res = await downloadConfigToDevice(selectedDeviceId.value, row.type)
    ElMessage.success(res.message || '配置下发命令已创建')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '下发配置失败')
    }
  } finally {
    loading.value = false
  }
}

// 获取配置
const handleRequest = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要从设备获取 ${row.name} 吗？`,
      '确认获取',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'info'
      }
    )

    loading.value = true
    const res = await requestConfigFromDevice(selectedDeviceId.value, row.type)
    ElMessage.success(res.message || '配置获取命令已创建')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '获取配置失败')
    }
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  appStore.setPageTitle('配置管理')
  loadDevices()
})
</script>

<style scoped lang="scss">
.config-list {
  padding: 20px;

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .filter-form {
    margin-bottom: 20px;
  }
}
</style>
