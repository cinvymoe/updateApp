<template>
  <div class="package-upload">
    <el-upload
      ref="uploadRef"
      :auto-upload="false"
      :limit="1"
      :drag="drag"
      :accept="'.tar.gz,.gz'"
      :on-change="handleFileChange"
      :on-remove="handleFileRemove"
      :file-list="fileList"
      :disabled="uploading"
      :class="{ 'is-dragging': isDragging }"
      @dragenter="isDragging = true"
      @dragleave="isDragging = false"
      @drop="isDragging = false"
    >
      <el-button type="primary" :icon="Upload">
        {{ buttonText }}
      </el-button>
      <template #tip>
        <div class="el-upload__tip">
          {{ tipText }}
        </div>
      </template>
    </el-upload>

    <el-progress
      v-if="uploading && uploadProgress > 0"
      :percentage="uploadProgress"
      :stroke-width="20"
      :text-inside="true"
      class="upload-progress"
    />

    <div v-if="uploadSuccess" class="upload-success">
      <el-result
        icon="success"
        title="上传成功"
        :sub-title="`文件已成功上传，大小: ${formatFileSize(uploadedSize)}`"
      >
        <template #extra>
          <el-button type="primary" @click="resetUpload">继续上传</el-button>
        </template>
      </el-result>
    </div>

    <div v-if="uploadError" class="upload-error">
      <el-alert
        :title="uploadError"
        type="error"
        show-icon
        closable
        @close="uploadError = ''"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { ElMessage, type UploadFile } from 'element-plus'
import { Upload } from '@element-plus/icons-vue'
import axios from 'axios'

interface PackageUploadProps {
  productId: string
  version: string
  releaseNotes?: string
  buttonText?: string
  tipText?: string
  drag?: boolean
  uploadUrl?: string
}

interface PackageUploadEmits {
  (e: 'success', data: UploadResult): void
  (e: 'error', error: Error): void
  (e: 'progress', percent: number): void
}

interface UploadResult {
  packagePath: string
  checksum: string
  size: number
}

const props = withDefaults(defineProps<PackageUploadProps>(), {
  buttonText: '选择压缩包',
  tipText: '请上传 .tar.gz 或 .gz 格式的压缩包文件',
  drag: true,
  uploadUrl: '/api/products',
  releaseNotes: ''
})

const emit = defineEmits<PackageUploadEmits>()

const uploadRef = ref()
const fileList = ref<UploadFile[]>([])
const uploading = ref(false)
const uploadProgress = ref(0)
const uploadSuccess = ref(false)
const uploadError = ref('')
const uploadedSize = ref(0)
const isDragging = ref(false)

const maxFileSize = 500 * 1024 * 1024 // 500MB

function validateFile(file: File): boolean {
  const validExtensions = ['.tar.gz', '.gz', '.tgz']
  const fileName = file.name.toLowerCase()
  
  const isValidExtension = validExtensions.some(ext => fileName.endsWith(ext))
  if (!isValidExtension) {
    ElMessage.error('文件格式不正确，请上传 .tar.gz 或 .gz 格式的压缩包')
    return false
  }

  if (file.size > maxFileSize) {
    ElMessage.error(`文件大小超过限制（最大 ${formatFileSize(maxFileSize)}）`)
    return false
  }

  if (file.size === 0) {
    ElMessage.error('文件为空，请选择有效的压缩包文件')
    return false
  }

  return true
}

async function handleUploadPackage(file: File): Promise<string> {
  const formData = new FormData()
  formData.append('file', file)
  
  // 添加发布说明到表单数据
  if (props.releaseNotes) {
    formData.append('release_notes', props.releaseNotes)
  }

  const url = `${props.uploadUrl}/${props.productId}/upload-package?version=${encodeURIComponent(props.version)}`

  try {
    const response = await axios.post(url, formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      },
      onUploadProgress: (progressEvent) => {
        if (progressEvent.total) {
          const percentCompleted = Math.round((progressEvent.loaded * 100) / progressEvent.total)
          uploadProgress.value = percentCompleted
          emit('progress', percentCompleted)
        }
      }
    })

    if (response.data.success) {
      uploadSuccess.value = true
      uploadedSize.value = response.data.size || file.size
      
      const result: UploadResult = {
        packagePath: response.data.package_path,
        checksum: response.data.checksum,
        size: response.data.size || file.size
      }
      
      emit('success', result)
      
      ElMessage.success(`上传成功，校验和: ${response.data.checksum?.substring(0, 16)}...`)
      
      return response.data.checksum
    } else {
      throw new Error(response.data.error || '上传失败')
    }
  } catch (error: any) {
    const errorMessage = error.response?.data?.error || error.message || '上传失败'
    uploadError.value = errorMessage
    ElMessage.error(`上传失败: ${errorMessage}`)
    
    const err = new Error(errorMessage)
    emit('error', err)
    throw err
  }
}

function handleFileChange(uploadFile: UploadFile) {
  if (uploadFile.raw) {
    if (!validateFile(uploadFile.raw as File)) {
      fileList.value = []
      uploadRef.value?.clearFiles()
      return
    }
    
    fileList.value = [uploadFile]
    
    doUpload(uploadFile.raw as File)
  }
}

function handleFileRemove() {
  fileList.value = []
}

async function doUpload(file: File) {
  if (!props.productId) {
    ElMessage.error('产品ID不能为空')
    fileList.value = []
    return
  }
  
  if (!props.version) {
    ElMessage.error('版本号不能为空')
    fileList.value = []
    return
  }

  uploading.value = true
  uploadProgress.value = 0
  uploadError.value = ''
  
  try {
    await handleUploadPackage(file)
  } finally {
    uploading.value = false
  }
}

function resetUpload() {
  fileList.value = []
  uploadProgress.value = 0
  uploadSuccess.value = false
  uploadError.value = ''
  uploadedSize.value = 0
  uploadRef.value?.clearFiles()
}

function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

defineExpose({
  resetUpload,
  clearFiles: () => {
    fileList.value = []
    uploadRef.value?.clearFiles()
  }
})
</script>

<style scoped>
.package-upload {
  padding: 0;
}

.upload-progress {
  margin-top: 16px;
}

.upload-success {
  margin-top: 16px;
}

.upload-error {
  margin-top: 16px;
}

.is-dragging :deep(.el-upload-dragger) {
  border-color: var(--el-color-primary);
  background-color: var(--el-color-primary-light-9);
}
</style>