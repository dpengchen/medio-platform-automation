<script setup lang="ts">
import {ref, reactive, onMounted} from 'vue'
import {
  ElCard,
  ElForm,
  ElFormItem,
  ElInput,
  ElSelect,
  ElOption,
  ElButton,
  ElAlert,
  ElMessage,
  ElDivider,
  ElIcon,
  ElText
} from 'element-plus'
import {
  Setting,
  Promotion
} from '@element-plus/icons-vue'

import {
  GetSettings,
  SetSettings,
  TestConnection
} from '../../bindings/media-platfrom-automation/services/settingsservice'
import {DatabaseConfig} from '../../bindings/media-platfrom-automation/global'

const form = ref<DatabaseConfig>({
  endPointUrl: '',
  host: 'localhost',
  port: '3306',
  database: '',
  username: '',
  password: '',
  connectionType: 'mysql',
  aiUrl: 'https://api.deepseek.com',
  aiKey: '',
  model: 'deepseek-v4-flash'
})

const formRef = ref()
const isLoading = ref(false)
const showSuccess = ref(false)
const hasSaved = ref(false)

const connectionTypes = [
  {label: 'MySQL', value: 'mysql'},
  {label: 'PostgreSQL', value: 'postgresql'},
  {label: 'SQLite', value: 'sqlite'},
  {label: 'SQL Server', value: 'sqlserver'}
]

const rules = {
  host: [{required: true, message: '请输入数据库地址', trigger: 'blur'}],
  port: [
    {required: true, message: '请输入端口号', trigger: 'blur'},
    {pattern: /^\d+$/, message: '端口号必须为数字', trigger: 'blur'}
  ],
  database: [{required: true, message: '请输入数据库名称', trigger: 'blur'}],
  username: [{required: true, message: '请输入用户名', trigger: 'blur'}],
  password: [{required: true, message: '请输入密码', trigger: 'blur'}],
  connectionType: [{required: true, message: '请选择数据库类型', trigger: 'change'}],
  endPointUrl: [{required: true, message: '代理浏览器url不能为空', trigger: 'blur'}],
}

const handleSubmit = async () => {
  if (!formRef.value) return

  formRef.value.validate(async (valid: boolean) => {
    if (!valid) return

    isLoading.value = true
    showSuccess.value = false

    await new Promise(resolve => setTimeout(resolve, 1500))
    SetSettings(form.value).then(value => {
      if (value.code == 200) {
        ElMessage.success(value.data)
        hasSaved.value = true
        showSuccess.value = true
        showSuccess.value = false
      } else {
        ElMessage.error(value.data)
      }
    }).finally(() => {
      isLoading.value = false
    })
  })
}

const handleTestConnection = async () => {
  if (!formRef.value) return

  formRef.value.validate(async (valid: boolean) => {
    if (!valid) return

    isLoading.value = true

    TestConnection().then(value => {
      if (value.code == 200) {
        ElMessage.success(value.data)
      } else {
        ElMessage.error(value.data)
      }
    }).finally(() => {
      isLoading.value = false
    })
  })
}

const copyCommand = async () => {
  await navigator.clipboard.writeText(`chrome.exe --remote-debugging-port=9222 --user-data-dir="目录"`)
}

onMounted(() => {
  GetSettings().then(value => {
    if (value) {
      form.value = value
    }
  })
})
</script>

<template>
  <div class="flex justify-center items-center h-full">

    <ElCard class="config-card w-full">
      <template #header>
        <div class="card-header">
          <ElIcon :size="18" class="card-icon">
            <Promotion/>
          </ElIcon>
          <span class="card-title">数据库连接配置</span>
        </div>
      </template>

      <div v-if="showSuccess" class="alert-wrapper">
        <ElAlert type="success" title="配置已保存" :closable="true" @close="showSuccess = false"/>
      </div>

      <ElForm ref="formRef" :model="form" :rules="rules" label-width="100px">
        <ElFormItem label="数据库类型" prop="connectionType">
          <ElSelect v-model="form.connectionType" placeholder="请选择数据库类型">
            <ElOption v-for="type in connectionTypes" :key="type.value" :label="type.label" :value="type.value"/>
          </ElSelect>
        </ElFormItem>

        <ElFormItem label="数据库地址" prop="host">
          <ElInput v-model="form.host" placeholder="请输入数据库地址" :disabled="isLoading"/>
        </ElFormItem>

        <ElFormItem label="端口号" prop="port">
          <ElInput v-model="form.port" type="number" placeholder="请输入端口号" :disabled="isLoading"/>
        </ElFormItem>

        <ElFormItem label="数据库名称" prop="database">
          <ElInput v-model="form.database" placeholder="请输入数据库名称" :disabled="isLoading"/>
        </ElFormItem>

        <ElFormItem label="用户名" prop="username">
          <ElInput v-model="form.username" placeholder="请输入用户名" :disabled="isLoading"/>
        </ElFormItem>

        <ElFormItem label="密码" prop="password">
          <ElInput v-model="form.password" type="password" placeholder="请输入密码" :disabled="isLoading"/>
        </ElFormItem>

        <ElFormItem label="endPointUrl" prop="endPointUrl">
          <ElInput v-model="form.endPointUrl" placeholder="代理浏览器地址"/>
        </ElFormItem>

        <ElFormItem label="AiUrl" prop="aiUrl">
          <ElInput v-model="form.aiUrl" placeholder="请输入url" :disabled="isLoading"/>
        </ElFormItem>
        <ElFormItem label="Key" prop="aiKey">
          <ElInput v-model="form.aiKey" type="password" placeholder="请输入密钥" :disabled="isLoading"/>
        </ElFormItem>
        <ElFormItem label="模型" prop="model">
          <ElInput v-model="form.model" :disabled="isLoading"/>
        </ElFormItem>


        <ElText @click="copyCommand">chrome.exe --remote-debugging-port=9222 --user-data-dir="目录"</ElText>
        <ElDivider/>

        <div class="button-group">
          <ElButton type="primary" class="action-btn" @click="handleSubmit" :loading="isLoading">
            保存配置
          </ElButton>
          <ElButton type="success" class="action-btn" @click="handleTestConnection" :loading="isLoading">
            测试连接
          </ElButton>
          <ElButton class="action-btn" :disabled="isLoading || !hasSaved">
            重置
          </ElButton>
        </div>
      </ElForm>
    </ElCard>
  </div>
</template>

<style scoped>
.settings-header {
  display: flex;
  align-items: center;
  gap: 1rem;
  margin-bottom: 1.5rem;
  padding: 1.25rem 1.5rem;
  background: var(--el-fill-color-light);
  border-radius: 8px;
}

.header-icon {
  color: var(--el-color-primary);
}

.header-content {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.title {
  font-size: 1.25rem;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0;
}

.subtitle {
  font-size: 0.875rem;
  color: var(--el-text-color-secondary);
  margin: 0;
}

.config-card {
  max-width: 600px;
  border-radius: 8px;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.card-icon {
  color: var(--el-color-primary);
}

.card-title {
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.alert-wrapper {
  margin-bottom: 1rem;
}

.button-group {
  display: flex;
  gap: 0.75rem;
}


</style>
