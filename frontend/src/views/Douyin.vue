<script setup lang="ts">
import {ref, reactive, onMounted} from 'vue'
import {Icon} from '@iconify/vue'
import {
  FormRules, FormInstance, ElMessage,
} from 'element-plus'
import {ArrowDown, ArrowUp, DeleteFilled, Position, Share} from '@element-plus/icons-vue'
import {Events} from '@wailsio/runtime'
import {TikTokService, SearchForm} from '../../bindings/media-platfrom-automation/services/index'
import {VideoData} from "../../bindings/media-platfrom-automation/global";

const visible = reactive({
  loginImageDialogVisible: false,
  executionLoading: false,
  panelVisible: false,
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
  sortBy: 0,
  keywords: '',
  spiderNumber: 100,
  commentStartTime: '',
  replyPrompt: '',
  aiReply: false,
})
const formRef = ref<FormInstance | null>(null)
const formRules = reactive<FormRules<SearchForm>>({
  keywords: [{required: true, message: '关键词不能为空', trigger: 'blur'}],
  spiderNumber: [{required: true, message: '爬虫视频数量不能为空', trigger: 'blur'},
    {
      validator: (rule, value, callback) => {
        if (form.spiderNumber <= 0) {
          callback(new Error("爬虫数量不能小于等于0"))
          return
        }
        callback()
      }, trigger: 'blur'
    }

  ],
  commentStartTime: [{required: true, message: '评论最早发布时间不能为空', trigger: 'blur'}],
  replyPrompt: [{required: true, message: '回复内容不能为空', trigger: 'blur'}],
})
const executionTask = async (formEl: FormInstance | null) => {
  if (!formEl) return
  const valid = await formEl.validate().catch(() => false)
  if (valid) {
    visible.executionLoading = true
    try {
      const value = await TikTokService.SearchKeywordGetCustomer(form)
      if (value.code == 200) {
        ElMessage.success(value.data)
      } else {
        ElMessage.error(value.data)
      }
    } finally {
      visible.executionLoading = false
    }
  } else {
    if (!visible.panelVisible) {
      visible.panelVisible = true
      ElMessage.warning('请先填写表单')
    }
  }
}

const copyVideoUrl = (row: VideoData) => {
  navigator.clipboard.writeText(`https://douyin.com/video/${row.aweme_id}`)
  ElMessage.success("拷贝成功")
}

//获取列表
const list = ref<VideoData[]>([])
const getList = () => {
  TikTokService.GetVideoRecords().then(res => {
    list.value = res
    console.log(res)
  })
}

onMounted(() => {
  getList()
})
</script>

<template>
  <div class="p-4">

    <el-card>
      <el-form ref="formRef" label-width="100" :model="form" :rules="formRules" hide-required-asterisk>
        <div class="flex  justify-between" :class="{'pb-4': visible.panelVisible}">
          <el-icon :size="30">
            <Icon icon="line-md:tiktok"/>
          </el-icon>
          <div>
            <el-button style="min-width: 120px" @click="visible.panelVisible = !visible.panelVisible">
              {{ !visible.panelVisible ? '显示表单' : '隐藏表单' }}
              <template #icon>
                <el-icon :size="20">
                  <ArrowDown v-if="visible.panelVisible"/>
                  <ArrowUp v-else/>
                </el-icon>
              </template>
            </el-button>
            <el-button type="primary" :loading="visible.executionLoading" :disabled="visible.executionLoading"
                       :icon="Position"
                       @click="executionTask(formRef)">开始执行
            </el-button>
          </div>
        </div>
        <!--    填写表单时显示    -->
        <div v-show="visible.panelVisible">
          <div v-show="!visible.executionLoading">
            <el-row>
              <el-form-item label="AI回复" prop="aiReply">
                <el-switch v-model="form.aiReply"></el-switch>
              </el-form-item>
            </el-row>

            <el-row >
              <el-col  :sm="12" :md="8">
                <el-form-item label="搜索关键词" prop="keywords">
                  <el-input placeholder="例如：贵阳买房、卖房" v-model="form.keywords"></el-input>
                </el-form-item>
              </el-col>
              <el-col :sm="12" :md="8">
                <el-form-item label="归类标签" prop="sortBy">
                  <el-select v-model.number="form.sortBy"
                             placeholder="归类标签">
                  </el-select>

                </el-form-item>
              </el-col>
              <el-col :sm="12" :md="8">
                <el-form-item label="视频排序" prop="sortBy">
                  <el-select v-model.number="form.sortBy"
                             placeholder="是否排序">
                    <el-option :value="0" label="综合排序"/>
                    <el-option :value="1" label="时间排序"/>
                    <el-option :value="2" label="点赞排序"/>
                  </el-select>

                </el-form-item>
              </el-col>
              <el-col :sm="12" :md="8">
                <el-form-item label="爬虫个数" prop="spiderCount">
                  <el-input-number v-model.number="form.spiderNumber"
                                   placeholder="视频爬虫数量请填写整数"/>
                </el-form-item>
              </el-col>
            </el-row>

            <el-row>
              <el-col :sm="12" :md="8">
                <el-form-item label="评论发布时间" prop="commentStartTime">
                  <el-select v-model="form.commentStartTime" placeholder="评论发布的最早时间到目前时间">
                    <el-option value="一周内"/>
                    <el-option value="半月内"/>
                    <el-option value="一月内"/>
                    <el-option value="两月内"/>
                    <el-option value="三月内"/>
                    <el-option value="半年内"/>
                    <el-option value="一年内"/>
                  </el-select>
                </el-form-item>
              </el-col>
            </el-row>
            <el-form-item label="回复提示词" prop="replyPrompt">
              <el-input type="textarea" v-model="form.replyPrompt"
                        placeholder="如果没有开启AI回复则这里的内容就是直接回复客户的内容" :rows="5"></el-input>
            </el-form-item>
          </div>
          <div v-show="visible.executionLoading" class="bg-black p-2 h-50 overflow-scroll rounded text-left">
            <pre class="w-full text-white">{{ consoleLog }}</pre>
          </div>
        </div>
      </el-form>
    </el-card>

    <el-card class="my-4">
      <el-table :data="list">
        <el-table-column label="视频标题" prop="share_title" show-overflow-tooltip></el-table-column>
        <el-table-column label="操作" prop="share_url" class="hover:underline" width="160">
          <template #default="scope">
            <el-button link @click="copyVideoUrl(scope.row)" style="min-width: 26px;margin:0px">
              <el-icon>
                <Share/>
              </el-icon>
            </el-button>
            <el-button type="danger" link @click="copyVideoUrl(scope.row)" style="min-width: 26px;margin:0px">
              <el-icon>
                <DeleteFilled/>
              </el-icon>
            </el-button>
          </template>
        </el-table-column>
        <el-table-column label="点赞量" prop="digg_count" width="80" sortable></el-table-column>
        <el-table-column label="评论量" prop="comment_count" width="80" sortable></el-table-column>
        <el-table-column label="分享量" prop="share_count" width="80" sortable></el-table-column>
        <el-table-column label="时间" prop="video_time" width="180" sortable></el-table-column>
      </el-table>
    </el-card>
    <el-dialog title="扫码登录抖音" v-model="visible.loginImageDialogVisible">
      <el-image :src="imageSrc" class="w-[200px]"></el-image>
    </el-dialog>
  </div>
</template>

<style scoped>

</style>
