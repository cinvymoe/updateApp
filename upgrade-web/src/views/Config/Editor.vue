<template>
  <div class="config-editor">
    <el-card>
      <template #header>
        <div class="card-header">
          <div>
            <el-button @click="handleBack" :icon="ArrowLeft">返回</el-button>
            <span style="margin-left: 16px">配置编辑 - {{ configTypeName }}</span>
          </div>
          <div>
            <el-button v-if="!readonly" @click="handleSave" type="primary" :loading="saving">
              <el-icon><DocumentChecked /></el-icon>
              保存
            </el-button>
            <el-button v-if="!readonly" @click="handleSaveAndDownload" type="success" :loading="saving">
              <el-icon><Download /></el-icon>
              保存并下发
            </el-button>
            <el-button @click="handleRefresh" :loading="loading">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>
        </div>
      </template>

      <el-alert
        v-if="readonly"
        title="只读模式"
        type="info"
        :closable="false"
        style="margin-bottom: 16px"
      >
        当前为只读模式，无法编辑配置
      </el-alert>

      <div class="editor-info">
        <el-descriptions :column="3" border>
          <el-descriptions-item label="设备ID">{{ deviceId }}</el-descriptions-item>
          <el-descriptions-item label="配置类型">
            <el-tag v-if="configType === 'app_config'" type="primary">应用配置</el-tag>
            <el-tag v-else-if="configType === 'client_config'" type="success">客户端配置</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="文件大小">{{ formatFileSize(configSize) }}</el-descriptions-item>
          <el-descriptions-item label="最后修改">{{ formatDateTime(modifiedAt) }}</el-descriptions-item>
        </el-descriptions>
      </div>

      <div class="editor-container" v-loading="loading">
        <el-input
          v-model="configContent"
          type="textarea"
          :rows="25"
          :readonly="readonly"
          placeholder="配置内容（TOML格式）"
          class="config-textarea"
        />
      </div>

      <div class="editor-actions" v-if="!readonly">
        <el-button @click="handleFormat">格式化</el-button>
        <el-button @click="handleValidate">验证语法</el-button>
        <el-button @click="handleHistory">查看历史</el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft, DocumentChecked, Download, Refresh } from '@element-plus/icons-vue'
import { getDeviceConfig, saveDeviceConfig, downloadConfigToDevice } from '@/api/config'
import { formatFileSize, formatDateTime } from '@/utils/format'
import { useAppStore } from '@/stores/app'

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()

const deviceId = ref(route.params.deviceId as string)
const configType = ref((route.query.type as string) || 'app_config')
const readonly = ref(route.query.readonly === 'true')

const loading = ref(false)
const saving = ref(false)
const configContent = ref('')
const configSize = ref(0)
const modifiedAt = ref('')

const configTypeName = computed(() => {
  return configType.value === 'app_config' ? '应用配置' : '客户端配置'
})

// 加载配置
const loadConfig = async () => {
  loading.value = true
  try {
    const res = await getDeviceConfig(deviceId.value, configType.value as any)
    configContent.value = res.content || ''
    configSize.value = res.size || 0
    modifiedAt.value = res.modified_at || ''
  } catch (error: any) {
    ElMessage.error(error.message || '加载配置失败')
  } finally {
    loading.value = false
  }
}

// 保存配置
const handleSave = async () => {
  if (!configContent.value.trim()) {
    ElMessage.warning('配置内容不能为空')
    return
  }

  saving.value = true
  try {
    const res = await saveDeviceConfig(deviceId.value, configContent.value, configType.value as any)
    ElMessage.success(res.message || '配置保存成功')
    await loadConfig()
  } catch (error: any) {
    ElMessage.error(error.message || '保存配置失败')
  } finally {
    saving.value = false
  }
}

// 保存并下发
const handleSaveAndDownload = async () => {
  if (!configContent.value.trim()) {
    ElMessage.warning('配置内容不能为空')
    return
  }

  try {
    await ElMessageBox.confirm(
      '确定要保存配置并下发到设备吗？',
      '确认操作',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    saving.value = true
    
    // 先保存
    await saveDeviceConfig(deviceId.value, configContent.value, configType.value as any)
    
    // 再下发
    const res = await downloadConfigToDevice(deviceId.value, configType.value as any)
    
    ElMessage.success(res.message || '配置已保存并下发')
    await loadConfig()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '操作失败')
    }
  } finally {
    saving.value = false
  }
}

// 刷新
const handleRefresh = () => {
  loadConfig()
}

// 返回
const handleBack = () => {
  router.back()
}

// 格式化（简单实现）
const handleFormat = () => {
  try {
    // 简单的格式化：去除多余空行
    const lines = configContent.value.split('\n')
    const formatted = lines
      .map(line => line.trim())
      .filter((line, index, arr) => {
        // 保留非空行和单个空行
        if (line) return true
        if (index > 0 && !arr[index - 1]) return false
        return true
      })
      .join('\n')
    
    configContent.value = formatted
    ElMessage.success('格式化完成')
  } catch (error) {
    ElMessage.error('格式化失败')
  }
}

// 验证语法（简单实现）
const handleValidate = () => {
  try {
    const lines = configContent.value.split('\n')
    let hasError = false
    let errorLine = 0

    lines.forEach((line, index) => {
      const trimmed = line.trim()
      if (!trimmed || trimmed.startsWith('#')) return

      // 检查节标题
      if (trimmed.startsWith('[') && !trimmed.endsWith(']')) {
        hasError = true
        errorLine = index + 1
      }

      // 检查键值对
      if (!trimmed.startsWith('[') && trimmed.includes('=')) {
        const parts = trimmed.split('=')
        if (parts.length !== 2 || !parts[0].trim() || !parts[1].trim()) {
          hasError = true
          errorLine = index + 1
        }
      }
    })

    if (hasError) {
      ElMessage.warning(`第 ${errorLine} 行可能存在语法错误`)
    } else {
      ElMessage.success('语法验证通过')
    }
  } catch (error) {
    ElMessage.error('验证失败')
  }
}

// 查看历史
const handleHistory = () => {
  router.push({
    name: 'ConfigHistory',
    params: { deviceId: deviceId.value }
  })
}

onMounted(() => {
  appStore.setPageTitle('配置编辑')
  loadConfig()
})
</script>

<style scoped lang="scss">
.config-editor {
  padding: 20px;

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .editor-info {
    margin-bottom: 20px;
  }

  .editor-container {
    margin-bottom: 20px;

    .config-textarea {
      font-family: 'Courier New', Courier, monospace;
      font-size: 14px;

      :deep(textarea) {
        font-family: 'Courier New', Courier, monospace;
        line-height: 1.6;
      }
    }
  }

  .editor-actions {
    display: flex;
    gap: 10px;
  }
}
</style>
