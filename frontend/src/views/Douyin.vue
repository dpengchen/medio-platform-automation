<script setup lang="ts">
import {ref, reactive} from 'vue'
import {Icon} from '@iconify/vue'
import {
  FormRules, FormInstance, ElMessage,
} from 'element-plus'
import {Position} from '@element-plus/icons-vue'
import {Events} from '@wailsio/runtime'
import {TikTokService, SearchForm} from '../../bindings/media-platfrom-automation/services/index'

const visible = reactive({
  loginImageDialogVisible: false,
  executionLoading: false,
})
//监听控制台
const consoleLog = ref('')
Events.On("tiktok-log", (value) => {
  consoleLog.value = `${value.data}\n` + consoleLog.value
  console.log(value.data)
})
// 是否显示登录验证码弹框
const imageSrc = ref('')
Events.On("tiktok-login-img", (value) => {
  if (value.data.type == 'image') {
    imageSrc.value = value.data.data
    visible.loginImageDialogVisible = true
  } else {
    visible.loginImageDialogVisible = false
  }
})

const form = reactive<SearchForm>({
  mode: false,
  keywords: '',
  videoStartTime: '',
  commentStartTime: '',
  replyPrompt: '',
  aiReply: false,
})
const formRef = ref<FormInstance | null>(null)
const formRules = reactive<FormRules<SearchForm>>({
  keywords: [{
    validator: (rule, value, callback) => {
      console.log(`value: ${value}`)
      if (form.mode) {
        callback()
      }
      if (!value) {
        callback(new Error("关键字模式关键词不能为空"))
        return
      } else {
        callback()
      }
    }, trigger: 'blur'
  }],
  videoStartTime: [{required: true, message: '视频最早发布时间不能为空', trigger: 'blur'}],
  commentStartTime: [{required: true, message: '评论最早发布时间不能为空', trigger: 'blur'}],
  replyPrompt: [{required: true, message: '回复内容不能为空', trigger: 'blur'}],
})
const executionTask = (formEl: FormInstance | null) => {
  if (!formEl) return
  formEl.validate((valid) => {
    if (valid) {
      visible.executionLoading = true
      //通过
      TikTokService.SearchKeywordGetCustomer(form).then(value => {
        if (value.code == 200) {
          ElMessage.success(value.data)
        } else {
          ElMessage.error(value.data)
        }
      })
    }
  }).finally(() => {
    visible.executionLoading = false
  })
}
</script>

<template>
  <div class="p-4">

    <el-card>
      <el-form ref="formRef" label-width="100" :model="form" :rules="formRules" hide-required-asterisk>
        <div class="flex  justify-between pb-4">
          <el-icon :size="30">
            <Icon icon="line-md:tiktok"/>
          </el-icon>
          <el-button type="primary" :loading="visible.executionLoading" :disabled="visible.executionLoading"
                     :icon="Position"
                     @click="executionTask(formRef)">开始执行
          </el-button>
        </div>
        <!--    填写表单时显示    -->
        <div v-if="!visible.executionLoading">
          <el-row>
            <el-form-item :label="form.mode? '大V模式' : '关键字模式'" prop="mode">
              <el-switch v-model="form.mode"></el-switch>
            </el-form-item>
            <el-form-item label="AI回复" prop="aiReply">
              <el-switch v-model="form.aiReply"></el-switch>
            </el-form-item>
          </el-row>

          <el-row v-if="!form.mode">
            <el-col :span="8" :sm="12" :md="8">
              <el-form-item label="搜索关键词" prop="keywords">
                <el-input placeholder="例如：贵阳买房、卖房" v-model="form.keywords"></el-input>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row>
            <el-col :sm="12" :md="8">
              <el-form-item label="视频发布时间" prop="videoStartTime">
                <el-date-picker format="YYYY/MM/DD" v-model="form.videoStartTime"
                                placeholder="视频发布的最早时间到目前时间"/>
              </el-form-item>
            </el-col>
            <el-col :sm="12" :md="8">
              <el-form-item label="评论发布时间" prop="commentStartTime">
                <el-date-picker format="YYYY/MM/DD" v-model="form.commentStartTime"
                                placeholder="评论发布的最早时间到目前时间"/>
              </el-form-item>
            </el-col>
          </el-row>
          <el-form-item label="回复提示词" prop="replyPrompt">
            <el-input type="textarea" v-model="form.replyPrompt"
                      placeholder="如果没有开启AI回复则这里的内容就是直接回复客户的内容" :rows="5"></el-input>
          </el-form-item>
        </div>
        <div v-else class="bg-black p-2 h-50 overflow-scroll rounded">
          <pre>
            {{ consoleLog }}
          </pre>
        </div>
      </el-form>
    </el-card>

    <el-card class="my-4">
      <el-table>
        <el-table-column label="视频id"></el-table-column>
        <el-table-column label="评论id"></el-table-column>
        <el-table-column label="用户id"></el-table-column>
        <el-table-column label="点赞量"></el-table-column>
        <el-table-column label="视频链接"></el-table-column>
      </el-table>
    </el-card>
    <el-dialog title="扫码登录抖音" v-model="visible.loginImageDialogVisible">
      <el-image :src="imageSrc"></el-image>
    </el-dialog>
  </div>
</template>

<style scoped>

</style>
