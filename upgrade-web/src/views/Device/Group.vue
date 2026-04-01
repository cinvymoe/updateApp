<template>
  <div class="device-group">
    <!-- 左侧：分组列表 -->
    <el-card class="group-list-card">
      <template #header>
        <div class="card-header">
          <span>设备分组</span>
          <el-button type="primary" size="small" @click="openCreateDialog">
            <el-icon><Plus /></el-icon> 新建分组
          </el-button>
        </div>
      </template>

      <div class="filter-bar">
        <el-select v-model="filterProductId" placeholder="按产品筛选" clearable style="width: 100%" @change="loadGroups">
          <el-option v-for="p in products" :key="p.id" :label="p.name" :value="p.id" />
        </el-select>
      </div>

      <div v-loading="groupLoading" class="group-items">
        <el-empty v-if="groups.length === 0" description="暂无分组" :image-size="60" />
        <div
          v-for="g in groups"
          :key="g.group_id"
          class="group-item"
          :class="{ active: selectedGroup?.group_id === g.group_id }"
          @click="selectGroup(g)"
        >
          <div class="group-item-name">{{ g.name }}</div>
          <div class="group-item-meta">
            <el-tag size="small" type="info">{{ g.product_id }}</el-tag>
            <el-tag size="small">{{ (g.devices || []).length }} 台设备</el-tag>
          </div>
          <div class="group-item-actions" @click.stop>
            <el-button link size="small" type="primary" @click="openEditDialog(g)">编辑</el-button>
            <el-button link size="small" type="danger" @click="handleDeleteGroup(g)">删除</el-button>
          </div>
        </div>
      </div>
    </el-card>

    <!-- 右侧：分组详情 -->
    <el-card class="group-detail-card">
      <template #header>
        <div class="card-header">
          <span v-if="selectedGroup">{{ selectedGroup.name }} - 设备管理</span>
          <span v-else>请选择分组</span>
          <div v-if="selectedGroup" style="display: flex; gap: 8px">
            <el-dropdown @command="handleBatchOp" :disabled="selectedDeviceIds.length === 0">
              <el-button type="primary" size="small" :disabled="selectedDeviceIds.length === 0">
                批量操作 ({{ selectedDeviceIds.length }})
                <el-icon class="el-icon--right"><ArrowDown /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="restart">批量重启</el-dropdown-item>
                  <el-dropdown-item command="collect_logs">批量收集日志</el-dropdown-item>
                  <el-dropdown-item command="upload_databases">批量上传数据库</el-dropdown-item>
                  <el-dropdown-item command="upload_configs">批量获取配置</el-dropdown-item>
                  <el-dropdown-item command="app_config_download">批量下发配置</el-dropdown-item>
                  <el-dropdown-item divided command="upgrade">批量升级...</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
            <el-button size="small" @click="openManageDevicesDialog">管理设备</el-button>
          </div>
        </div>
      </template>

      <el-empty v-if="!selectedGroup" description="请从左侧选择一个分组" />

      <template v-else>
        <!-- 分组信息 -->
        <el-descriptions :column="3" border size="small" style="margin-bottom: 16px">
          <el-descriptions-item label="分组ID">{{ selectedGroup.group_id }}</el-descriptions-item>
          <el-descriptions-item label="产品ID">{{ selectedGroup.product_id }}</el-descriptions-item>
          <el-descriptions-item label="目标版本">{{ selectedGroup.target_version || '-' }}</el-descriptions-item>
          <el-descriptions-item label="描述" :span="2">{{ selectedGroup.description || '-' }}</el-descriptions-item>
          <el-descriptions-item label="自动升级">
            <el-tag :type="selectedGroup.auto_upgrade ? 'success' : 'info'" size="small">
              {{ selectedGroup.auto_upgrade ? '开启' : '关闭' }}
            </el-tag>
          </el-descriptions-item>
        </el-descriptions>

        <!-- 设备列表 -->
        <el-table
          :data="groupDevices"
          v-loading="deviceLoading"
          @selection-change="handleSelectionChange"
          style="width: 100%"
        >
          <el-table-column type="selection" width="50" />
          <el-table-column prop="device_id" label="设备ID" width="160" />
          <el-table-column prop="device_name" label="设备名称" min-width="120" />
          <el-table-column prop="current_version" label="当前版本" width="110" />
          <el-table-column prop="status" label="状态" width="90">
            <template #default="{ row }">
              <el-tag :type="getStatusType(row.status)" size="small">
                {{ getStatusLabel(row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="IP地址" width="140">
            <template #default="{ row }">
              {{ row.network_info?.ip_address || row.ip_address || '-' }}
            </template>
          </el-table-column>
          <el-table-column prop="last_heartbeat" label="最后心跳" width="170">
            <template #default="{ row }">{{ formatTime(row.last_heartbeat) }}</template>
          </el-table-column>
          <el-table-column label="操作" width="80" fixed="right">
            <template #default="{ row }">
              <el-button link size="small" type="danger" @click="removeDevice(row.device_id)">移除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </template>
    </el-card>

    <!-- 新建/编辑分组对话框 -->
    <el-dialog v-model="groupDialogVisible" :title="editingGroup ? '编辑分组' : '新建分组'" width="480px">
      <el-form :model="groupForm" :rules="groupRules" ref="groupFormRef" label-width="90px">
        <el-form-item label="分组ID" prop="group_id" v-if="!editingGroup">
          <el-input v-model="groupForm.group_id" placeholder="如: group-001" />
        </el-form-item>
        <el-form-item label="分组名称" prop="name">
          <el-input v-model="groupForm.name" placeholder="分组名称" />
        </el-form-item>
        <el-form-item label="产品" prop="product_id" v-if="!editingGroup">
          <el-select v-model="groupForm.product_id" placeholder="选择产品" style="width: 100%">
            <el-option v-for="p in products" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="目标版本">
          <el-select v-model="groupForm.target_version" placeholder="选择目标版本" clearable style="width: 100%">
            <el-option v-for="v in availableVersions" :key="v" :label="v" :value="v" />
          </el-select>
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="groupForm.description" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="自动升级">
          <el-switch v-model="groupForm.auto_upgrade" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="groupDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveGroup">保存</el-button>
      </template>
    </el-dialog>

    <!-- 管理设备对话框 -->
    <el-dialog v-model="manageDevicesVisible" title="管理分组设备" width="700px">
      <div class="manage-devices-tip">
        从同产品（{{ selectedGroup?.product_id }}）的设备中选择，勾选后保存即可更新分组成员。
      </div>
      <el-table
        :data="allProductDevices"
        v-loading="allDevicesLoading"
        @selection-change="handleManageSelectionChange"
        ref="manageTableRef"
        max-height="400"
      >
        <el-table-column type="selection" width="50" />
        <el-table-column prop="device_id" label="设备ID" width="160" />
        <el-table-column prop="device_name" label="设备名称" min-width="120" />
        <el-table-column prop="current_version" label="版本" width="100" />
        <el-table-column prop="status" label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">{{ getStatusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button @click="manageDevicesVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveGroupDevices">保存 ({{ pendingDeviceIds.length }} 台)</el-button>
      </template>
    </el-dialog>

    <!-- 批量升级对话框 -->
    <el-dialog v-model="upgradeDialogVisible" title="批量升级" width="400px">
      <el-form label-width="80px">
        <el-form-item label="目标版本">
          <el-select v-model="upgradeVersion" placeholder="选择版本" style="width: 100%">
            <el-option v-for="v in availableVersions" :key="v" :label="v" :value="v" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="upgradeDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="confirmUpgrade">确认升级</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, ArrowDown } from '@element-plus/icons-vue'
import { useAppStore } from '@/stores/app'
import { listGroups, createGroup, updateGroup, deleteGroup, setGroupDevices, groupBatchOperation } from '@/api/group'
import { getDeviceList } from '@/api/device'
import { getAllProducts, getProductVersions } from '@/api/version'
import { formatTime } from '@/utils/format'
import { DEVICE_STATUS_LABELS, DEVICE_STATUS_COLORS } from '@/utils/constants'
import type { DeviceGroup, Device } from '@/types/device'

const appStore = useAppStore()

onMounted(() => {
  appStore.setPageTitle('设备分组')
  loadProducts()
  loadGroups()
  loadAllDevices()
})

// ===== 产品 =====
const products = ref<any[]>([])
const filterProductId = ref('')

async function loadProducts() {
  try {
    const res = await getAllProducts()
    products.value = (res as any)?.products || []
  } catch {}
}

// ===== 分组列表 =====
const groups = ref<DeviceGroup[]>([])
const groupLoading = ref(false)
const selectedGroup = ref<DeviceGroup | null>(null)

async function loadGroups() {
  groupLoading.value = true
  try {
    const res = await listGroups(filterProductId.value || undefined)
    groups.value = (res as any)?.groups || []
    // 如果当前选中的分组还在列表中，刷新它
    if (selectedGroup.value) {
      const updated = groups.value.find(g => g.group_id === selectedGroup.value!.group_id)
      if (updated) selectedGroup.value = updated
    }
  } finally {
    groupLoading.value = false
  }
}

function selectGroup(g: DeviceGroup) {
  selectedGroup.value = g
}

// ===== 分组内设备 =====
const allDevices = ref<Device[]>([])
const deviceLoading = ref(false)
const selectedDeviceIds = ref<string[]>([])

const groupDevices = computed(() => {
  if (!selectedGroup.value) return []
  const ids = new Set(selectedGroup.value.devices || [])
  return allDevices.value.filter(d => ids.has(d.device_id))
})

async function loadAllDevices() {
  try {
    const res = await getDeviceList()
    allDevices.value = (res as any)?.devices || []
  } catch {}
}

function handleSelectionChange(rows: Device[]) {
  selectedDeviceIds.value = rows.map(r => r.device_id)
}

function getStatusLabel(status: string) {
  return DEVICE_STATUS_LABELS[status] || status
}

function getStatusType(status: string) {
  return DEVICE_STATUS_COLORS[status] || ''
}

async function removeDevice(deviceId: string) {
  if (!selectedGroup.value) return
  const newIds = (selectedGroup.value.devices || []).filter(id => id !== deviceId)
  try {
    await setGroupDevices(selectedGroup.value.group_id, newIds)
    selectedGroup.value.devices = newIds
    ElMessage.success('已移除设备')
  } catch {
    ElMessage.error('移除失败')
  }
}

// ===== 新建/编辑分组 =====
const groupDialogVisible = ref(false)
const editingGroup = ref<DeviceGroup | null>(null)
const saving = ref(false)
const groupFormRef = ref()
const groupForm = ref({
  group_id: '',
  name: '',
  product_id: '',
  target_version: '',
  description: '',
  auto_upgrade: false,
})
const groupRules = {
  group_id: [{ required: true, message: '请输入分组ID', trigger: 'blur' }],
  name: [{ required: true, message: '请输入分组名称', trigger: 'blur' }],
  product_id: [{ required: true, message: '请选择产品', trigger: 'change' }],
}

// ===== 版本列表 =====
const availableVersions = ref<string[]>([])

watch(() => groupForm.value.product_id, async (pid) => {
  if (!pid) { availableVersions.value = []; return }
  try {
    const res = await getProductVersions(pid)
    availableVersions.value = ((res as any)?.versions || []).map((v: any) => v.version)
  } catch { availableVersions.value = [] }
})

watch(selectedGroup, async (g) => {
  if (!g) return
  try {
    const res = await getProductVersions(g.product_id)
    availableVersions.value = ((res as any)?.versions || []).map((v: any) => v.version)
  } catch { availableVersions.value = [] }
})

function openCreateDialog() {
  editingGroup.value = null
  groupForm.value = { group_id: '', name: '', product_id: '', target_version: '', description: '', auto_upgrade: false }
  groupDialogVisible.value = true
}

function openEditDialog(g: DeviceGroup) {
  editingGroup.value = g
  groupForm.value = {
    group_id: g.group_id,
    name: g.name,
    product_id: g.product_id,
    target_version: g.target_version || '',
    description: g.description || '',
    auto_upgrade: g.auto_upgrade,
  }
  groupDialogVisible.value = true
}

async function saveGroup() {
  await groupFormRef.value?.validate()
  saving.value = true
  try {
    if (editingGroup.value) {
      await updateGroup(editingGroup.value.group_id, {
        name: groupForm.value.name,
        description: groupForm.value.description,
        target_version: groupForm.value.target_version,
        auto_upgrade: groupForm.value.auto_upgrade,
      })
      ElMessage.success('分组已更新')
    } else {
      await createGroup(groupForm.value)
      ElMessage.success('分组已创建')
    }
    groupDialogVisible.value = false
    await loadGroups()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.error || '操作失败')
  } finally {
    saving.value = false
  }
}

async function handleDeleteGroup(g: DeviceGroup) {
  await ElMessageBox.confirm(`确认删除分组「${g.name}」？`, '删除确认', { type: 'warning' })
  try {
    await deleteGroup(g.group_id)
    ElMessage.success('已删除')
    if (selectedGroup.value?.group_id === g.group_id) selectedGroup.value = null
    await loadGroups()
  } catch {
    ElMessage.error('删除失败')
  }
}

// ===== 管理设备 =====
const manageDevicesVisible = ref(false)
const allDevicesLoading = ref(false)
const pendingDeviceIds = ref<string[]>([])
const manageTableRef = ref()

const allProductDevices = computed(() => {
  if (!selectedGroup.value) return []
  return allDevices.value.filter(d => d.product_id === selectedGroup.value!.product_id)
})

async function openManageDevicesDialog() {
  manageDevicesVisible.value = true
  pendingDeviceIds.value = [...(selectedGroup.value?.devices || [])]
  // 等待表格渲染后设置选中行
  await nextTick()
  await nextTick()
  const currentIds = new Set(selectedGroup.value?.devices || [])
  manageTableRef.value?.clearSelection()
  allProductDevices.value.forEach(row => {
    if (currentIds.has(row.device_id)) {
      manageTableRef.value?.toggleRowSelection(row, true)
    }
  })
}

function handleManageSelectionChange(rows: Device[]) {
  pendingDeviceIds.value = rows.map(r => r.device_id)
}

async function saveGroupDevices() {
  if (!selectedGroup.value) return
  saving.value = true
  try {
    await setGroupDevices(selectedGroup.value.group_id, pendingDeviceIds.value)
    selectedGroup.value.devices = [...pendingDeviceIds.value]
    manageDevicesVisible.value = false
    ElMessage.success('设备列表已更新')
    await loadGroups()
  } catch {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

// ===== 批量操作 =====
const upgradeDialogVisible = ref(false)
const upgradeVersion = ref('')
const pendingOperation = ref('')

async function handleBatchOp(op: string) {
  if (!selectedGroup.value || selectedDeviceIds.value.length === 0) return
  if (op === 'upgrade') {
    upgradeVersion.value = selectedGroup.value.target_version || ''
    pendingOperation.value = op
    upgradeDialogVisible.value = true
    return
  }
  await executeBatchOp(op)
}

async function confirmUpgrade() {
  if (!upgradeVersion.value) {
    ElMessage.warning('请选择目标版本')
    return
  }
  upgradeDialogVisible.value = false
  await executeBatchOp('upgrade', { target_version: upgradeVersion.value })
}

async function executeBatchOp(op: string, params?: Record<string, any>) {
  if (!selectedGroup.value) return
  // 只对选中的设备操作：先临时设置分组为选中设备，操作完恢复
  // 实际上我们直接用 /devices/batch 接口对选中设备操作
  const { batchOperation } = await import('@/api/command')
  saving.value = true
  try {
    const res = await batchOperation({
      device_ids: selectedDeviceIds.value,
      operation: op as any,
      params,
    })
    const data = res as any
    ElMessage.success(data?.message || '操作已下发')
  } catch {
    ElMessage.error('操作失败')
  } finally {
    saving.value = false
  }
}
</script>

<style scoped lang="scss">
.device-group {
  padding: 20px;
  display: flex;
  gap: 16px;
  height: calc(100vh - 120px);

  .group-list-card {
    width: 280px;
    flex-shrink: 0;
    display: flex;
    flex-direction: column;

    :deep(.el-card__body) {
      flex: 1;
      overflow: hidden;
      display: flex;
      flex-direction: column;
      padding: 12px;
    }
  }

  .group-detail-card {
    flex: 1;
    overflow: hidden;

    :deep(.el-card__body) {
      overflow: auto;
    }
  }

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .filter-bar {
    margin-bottom: 12px;
  }

  .group-items {
    flex: 1;
    overflow-y: auto;
  }

  .group-item {
    padding: 10px 12px;
    border-radius: 6px;
    cursor: pointer;
    border: 1px solid #e4e7ed;
    margin-bottom: 8px;
    transition: all 0.2s;

    &:hover {
      border-color: #409eff;
      background: #f0f7ff;
    }

    &.active {
      border-color: #409eff;
      background: #ecf5ff;
    }

    .group-item-name {
      font-weight: 500;
      margin-bottom: 6px;
    }

    .group-item-meta {
      display: flex;
      gap: 6px;
      margin-bottom: 6px;
    }

    .group-item-actions {
      display: flex;
      gap: 4px;
    }
  }

  .manage-devices-tip {
    color: #909399;
    font-size: 13px;
    margin-bottom: 12px;
  }
}
</style>
