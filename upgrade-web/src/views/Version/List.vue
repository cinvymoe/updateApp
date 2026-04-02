<template>
  <div class="version-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>产品管理</span>
          <el-button type="primary" @click="showCreateDialog">
            <el-icon><Plus /></el-icon>
            创建产品
          </el-button>
        </div>
      </template>

      <el-table :data="products" v-loading="loading" stripe>
        <el-table-column prop="id" label="产品ID" width="150" />
        <el-table-column prop="name" label="产品名称" width="150" />
        <el-table-column prop="description" label="描述" min-width="150" />
        <el-table-column label="最新版本" width="110">
          <template #default="{ row }">
            <el-tag v-if="row.latest_version" type="success" size="small">{{ row.latest_version }}</el-tag>
            <span v-else style="color: #c0c4cc">暂无</span>
          </template>
        </el-table-column>
        <el-table-column label="文件大小" width="100">
          <template #default="{ row }">
            <span v-if="row.latest_version_size">{{ formatFileSize(row.latest_version_size) }}</span>
            <span v-else style="color: #c0c4cc">-</span>
          </template>
        </el-table-column>
        <el-table-column label="发布说明" min-width="160" show-overflow-tooltip>
          <template #default="{ row }">
            <span v-if="row.latest_release_notes">{{ row.latest_release_notes }}</span>
            <span v-else style="color: #c0c4cc">-</span>
          </template>
        </el-table-column>
        <el-table-column label="发布时间" width="170">
          <template #default="{ row }">
            <span v-if="row.latest_version_created_at">{{ formatDate(row.latest_version_created_at) }}</span>
            <span v-else style="color: #c0c4cc">-</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="viewVersions(row)">版本管理</el-button>
            <el-button 
              size="small" 
              type="danger" 
              @click="handleDelete(row)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 创建产品对话框 -->
    <el-dialog
      v-model="dialogVisible"
      title="创建产品"
      width="600px"
    >
      <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
        <el-form-item label="产品ID" prop="id">
          <el-input v-model="form.id" placeholder="例如: product-a" />
        </el-form-item>
        <el-form-item label="产品名称" prop="name">
          <el-input v-model="form.name" placeholder="例如: 产品 A" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input 
            v-model="form.description" 
            type="textarea" 
            :rows="3"
            placeholder="产品描述"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">
          确定
        </el-button>
      </template>
    </el-dialog>

<!-- 版本管理对话框 -->
    <el-dialog
      v-model="versionDialogVisible"
      :title="`${currentProduct?.name} - 版本管理`"
      width="900px"
    >
      <div class="version-actions">
        <el-button type="primary" @click="showPackageUploadDialog">
          <el-icon><Upload /></el-icon>
          上传升级包
        </el-button>
      </div>

      <el-table :data="versions" v-loading="versionLoading" stripe>
        <el-table-column prop="version" label="版本号" width="120" />
        <el-table-column prop="file_size" label="文件大小" width="120">
          <template #default="{ row }">
            {{ formatFileSize(row.file_size) }}
          </template>
        </el-table-column>
        <el-table-column prop="release_notes" label="发布说明" min-width="200" />
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button 
              size="small" 
              @click="handleDownloadVersion(row)"
            >
              下载
            </el-button>
            <el-button 
              size="small" 
              type="danger" 
              @click="handleDeleteVersion(row)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>

    <!-- 压缩包上传对话框 -->
    <el-dialog
      v-model="packageUploadDialogVisible"
      title="上传升级包"
      width="600px"
    >
      <el-form :model="packageUploadForm" :rules="packageUploadRules" ref="packageUploadFormRef" label-width="100px">
        <el-form-item label="版本号" prop="version">
          <el-input v-model="packageUploadForm.version" placeholder="例如: 1.0.1" />
        </el-form-item>
        <el-form-item label="发布说明" prop="release_notes">
          <el-input 
            v-model="packageUploadForm.release_notes" 
            type="textarea" 
            :rows="3"
            placeholder="版本更新说明（可选）"
          />
        </el-form-item>
        <el-form-item label="压缩包" prop="file">
          <PackageUpload
            v-if="currentProduct && packageUploadForm.version"
            ref="packageUploadRef"
            :product-id="currentProduct.id"
            :version="packageUploadForm.version"
            :release-notes="packageUploadForm.release_notes"
            @success="handlePackageUploadSuccess"
            @error="handlePackageUploadError"
          />
          <el-alert
            v-else
            title="请先输入版本号"
            type="info"
            :closable="false"
            show-icon
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="packageUploadDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Upload } from '@element-plus/icons-vue'
import { useAppStore } from '@/stores/app'
import PackageUpload from '@/components/PackageUpload.vue'
import {
  getAllProducts,
  createProduct,
  deleteProduct,
  getProductVersions,
  deleteProductVersion
} from '@/api/version'
import type { Product, ProductVersion, CreateProductRequest } from '@/types/version'

const appStore = useAppStore()

const loading = ref(false)
const products = ref<Product[]>([])

const dialogVisible = ref(false)
const formRef = ref<FormInstance>()
const submitting = ref(false)

const form = ref<CreateProductRequest>({
  id: '',
  name: '',
  description: ''
})

const rules: FormRules = {
  id: [{ required: true, message: '请输入产品ID', trigger: 'blur' }],
  name: [{ required: true, message: '请输入产品名称', trigger: 'blur' }]
}

// 版本管理
const versionDialogVisible = ref(false)
const versionLoading = ref(false)
const currentProduct = ref<Product>()
const versions = ref<ProductVersion[]>([])

// 压缩包上传
const packageUploadDialogVisible = ref(false)
const packageUploadFormRef = ref<FormInstance>()
const packageUploadRef = ref<InstanceType<typeof PackageUpload>>()
const packageUploadForm = ref({
  version: '',
  release_notes: ''
})

const packageUploadRules: FormRules = {
  version: [{ required: true, message: '请输入版本号', trigger: 'blur' }]
}

onMounted(() => {
  appStore.setPageTitle('产品管理')
  loadProducts()
})

async function loadProducts() {
  loading.value = true
  try {
    const res = await getAllProducts()
    products.value = res.products || []
  } catch (error) {
    ElMessage.error('加载产品列表失败')
  } finally {
    loading.value = false
  }
}

function showCreateDialog() {
  form.value = {
    id: '',
    name: '',
    description: ''
  }
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!formRef.value) return
  
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    
    submitting.value = true
    try {
      await createProduct(form.value)
      ElMessage.success('创建成功')
      dialogVisible.value = false
      loadProducts()
    } catch (error: any) {
      ElMessage.error(error.message || '操作失败')
    } finally {
      submitting.value = false
    }
  })
}

function handleDelete(product: Product) {
  ElMessageBox.confirm(
    `确定要删除产品 "${product.name}" 吗？此操作将删除该产品的所有版本记录。`,
    '警告',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  ).then(async () => {
    try {
      await deleteProduct(product.id)
      ElMessage.success('删除成功')
      loadProducts()
    } catch (error: any) {
      ElMessage.error(error.message || '删除失败')
    }
  })
}

async function viewVersions(product: Product) {
  currentProduct.value = product
  versionDialogVisible.value = true
  await loadVersions()
}

async function loadVersions() {
  if (!currentProduct.value) return
  
  versionLoading.value = true
  try {
    const res = await getProductVersions(currentProduct.value.id)
    versions.value = res.versions || []
  } catch (error) {
    ElMessage.error('加载版本列表失败')
  } finally {
    versionLoading.value = false
  }
}

function showPackageUploadDialog() {
  packageUploadForm.value = {
    version: '',
    release_notes: ''
  }
  packageUploadDialogVisible.value = true
}

function handlePackageUploadSuccess(data: any) {
  ElMessage.success(`升级包上传成功，校验和: ${data.checksum?.substring(0, 16)}...`)
  packageUploadDialogVisible.value = false
  loadVersions()
  loadProducts() // 刷新产品列表以更新最新版本信息
}

function handleDownloadVersion(version: ProductVersion) {
  if (!currentProduct.value) return
  
  const baseURL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'
  const downloadUrl = `${baseURL}/api/v1/packages/${currentProduct.value.id}/${version.version}/download`
  
  // 创建一个隐藏的 a 标签来触发下载
  const link = document.createElement('a')
  link.href = downloadUrl
  link.download = `${currentProduct.value.id}-${version.version}.tar.gz`
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  
  ElMessage.success('开始下载')
}

function handlePackageUploadError(error: Error) {
  ElMessage.error(`上传失败: ${error.message}`)
}

function handleDeleteVersion(version: ProductVersion) {
  ElMessageBox.confirm(
    `确定要删除版本 "${version.version}" 吗？`,
    '警告',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  ).then(async () => {
    if (!currentProduct.value) return
    
    try {
      await deleteProductVersion(currentProduct.value.id, version.version)
      ElMessage.success('删除成功')
      loadVersions()
    } catch (error: any) {
      ElMessage.error(error.message || '删除失败')
    }
  })
}

function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i]
}

function formatDate(dateStr: string): string {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN')
}
</script>

<style scoped lang="scss">
.version-list {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.version-actions {
  margin-bottom: 16px;
}
</style>
