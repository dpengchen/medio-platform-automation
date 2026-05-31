<script setup lang="ts">
import { ref, reactive } from 'vue'
import { Icon } from '@iconify/vue'
import {
  ElInput,
  ElDatePicker,
  ElButton,
  ElTable,
  ElTableColumn,
  ElTabs,
  ElTabPane,
  ElMessage,
  ElSwitch,
} from 'element-plus'

interface SearchForm {
  keywords: string
  videoStartTime: string
  commentStartTime: string
  replyPrompt: string
  aiReply: boolean
}

interface BigVForm {
  videoStartTime: string
  commentStartTime: string
  replyPrompt: string
  aiReply: boolean
}

const activeTab = ref('search')
const isRunning = ref(false)
const searchForm = reactive<SearchForm>({
  keywords: '',
  videoStartTime: '',
  commentStartTime: '',
  replyPrompt: '',
  aiReply: false
})

const bigVForm = reactive<BigVForm>({
  videoStartTime: '',
  commentStartTime: '',
  replyPrompt: '',
  aiReply: false
})

const tableData = ref([
  {
    commentId: 'C001',
    workId: 'W1001',
    avatar: 'https://neeko-copilot.bytedance.net/api/text_to_image?prompt=professional%20user%20avatar%20portrait%20minimal&image_size=square',
    nickname: '用户A',
    content: '这个内容太棒了，非常喜欢！',
    commentTime: '2024-01-15 14:30:00',
    workLink: 'https://www.xiaohongshu.com/item/xxx',
    type: 'search'
  },
  {
    commentId: 'C002',
    workId: 'W1002',
    avatar: 'https://neeko-copilot.bytedance.net/api/text_to_image?prompt=professional%20user%20avatar%20portrait%20minimal&image_size=square',
    nickname: '用户B',
    content: '支持博主，期待更多精彩内容！',
    commentTime: '2024-01-15 15:45:00',
    workLink: 'https://www.xiaohongshu.com/item/yyy',
    type: 'bigv'
  },
  {
    commentId: 'C003',
    workId: 'W1003',
    avatar: 'https://neeko-copilot.bytedance.net/api/text_to_image?prompt=professional%20user%20avatar%20portrait%20minimal&image_size=square',
    nickname: '用户C',
    content: '学习了，感谢分享！',
    commentTime: '2024-01-15 16:20:00',
    workLink: 'https://www.xiaohongshu.com/item/zzz',
    type: 'search'
  }
])

const handleExecute = () => {
  isRunning.value = true

  setTimeout(() => {
    isRunning.value = false
    ElMessage.success('执行完成')
  }, 2000)
}
</script>

<template>
  <div class="platform-container">
    <div class="content-wrapper">
      <div class="section">
        <div class="section-header">
          <Icon icon="mdi:search" :size="20" />
          <h2>小红书爬虫模式</h2>
        </div>

        <div class="tabs-container">
          <ElTabs v-model="activeTab" class="main-tabs">
            <ElTabPane label="关键词搜索" name="search">
              <div class="form-wrapper">
                <div class="form-row">
                  <div class="form-group">
                    <label>搜索关键词</label>
                    <div class="input-group">
                      <Icon icon="mdi:search" :size="18" />
                      <ElInput v-model="searchForm.keywords" placeholder="请输入搜索关键词" />
                    </div>
                  </div>
                </div>

                <div class="form-row">
                  <div class="form-group">
                    <label>视频发布时间（最早）</label>
                    <div class="input-group">
                      <Icon icon="mdi:clock" :size="18" />
                      <ElDatePicker v-model="searchForm.videoStartTime" type="datetime" placeholder="选择日期时间" />
                    </div>
                  </div>
                  <div class="form-group">
                    <label>评论发布时间（最早）</label>
                    <div class="input-group">
                      <Icon icon="mdi:clock" :size="18" />
                      <ElDatePicker v-model="searchForm.commentStartTime" type="datetime" placeholder="选择日期时间" />
                    </div>
                  </div>
                </div>

                <div class="form-row">
                  <div class="form-group full">
                    <label>回复提示词</label>
                    <div class="textarea-group">
                      <Icon icon="mdi:file-text" :size="18" />
                      <ElInput v-model="searchForm.replyPrompt" type="textarea" :rows="3" placeholder="请输入自动回复的提示词内容" />
                    </div>
                  </div>
                </div>

                <div class="form-row">
                  <div class="form-group">
                    <label>AI智能回复</label>
                    <div class="switch-group">
                      <ElSwitch v-model="searchForm.aiReply" active-text="开启" inactive-text="关闭" />
                    </div>
                  </div>
                </div>
              </div>
            </ElTabPane>

            <ElTabPane label="关注大V获客" name="bigv">
              <div class="form-wrapper">
                <div class="form-row">
                  <div class="form-group">
                    <label>视频发布时间（最早）</label>
                    <div class="input-group">
                      <Icon icon="mdi:clock" :size="18" />
                      <ElDatePicker v-model="bigVForm.videoStartTime" type="datetime" placeholder="选择日期时间" />
                    </div>
                  </div>
                  <div class="form-group">
                    <label>评论发布时间（最早）</label>
                    <div class="input-group">
                      <Icon icon="mdi:clock" :size="18" />
                      <ElDatePicker v-model="bigVForm.commentStartTime" type="datetime" placeholder="选择日期时间" />
                    </div>
                  </div>
                </div>

                <div class="form-row">
                  <div class="form-group full">
                    <label>回复提示词</label>
                    <div class="textarea-group">
                      <Icon icon="mdi:file-text" :size="18" />
                      <ElInput v-model="bigVForm.replyPrompt" type="textarea" :rows="3" placeholder="请输入自动回复的提示词内容" />
                    </div>
                  </div>
                </div>

                <div class="form-row">
                  <div class="form-group">
                    <label>AI智能回复</label>
                    <div class="switch-group">
                      <ElSwitch v-model="bigVForm.aiReply" active-text="开启" inactive-text="关闭" />
                    </div>
                  </div>
                </div>
              </div>
            </ElTabPane>
          </ElTabs>

          <div class="action-row">
            <ElButton type="primary" @click="handleExecute" :loading="isRunning" class="execute-btn">
              <Icon icon="mdi:play" :size="18" />
              {{ isRunning ? '执行中...' : '开始执行' }}
            </ElButton>
          </div>
        </div>
      </div>

      <div class="section">
        <div class="section-header">
          <Icon icon="mdi:file-text" :size="20" />
          <h2>评论数据</h2>
          <span class="count">共 {{ tableData.length }} 条</span>
        </div>

        <div class="table-wrapper">
          <ElTable :data="tableData" class="data-table">
            <ElTableColumn prop="commentId" label="评论ID" width="100" />
            <ElTableColumn prop="workId" label="作品ID" width="100" />
            <ElTableColumn prop="avatar" label="头像" width="80">
              <template #default="scope">
                <img :src="scope.row.avatar" class="avatar" />
              </template>
            </ElTableColumn>
            <ElTableColumn prop="nickname" label="昵称" width="120" />
            <ElTableColumn prop="content" label="评论内容" min-width="200" />
            <ElTableColumn prop="commentTime" label="评论时间" width="160" />
            <ElTableColumn prop="type" label="来源" width="100">
              <template #default="scope">
                <Tag :type="scope.row.type === 'search' ? 'primary' : 'success'" class="type-tag">
                  {{ scope.row.type === 'search' ? '关键词' : '大V' }}
                </Tag>
              </template>
            </ElTableColumn>
            <ElTableColumn prop="workLink" label="作品链接" width="120">
              <template #default="scope">
                <a :href="scope.row.workLink" target="_blank" class="link">
                  <Icon icon="mdi:external-link" :size="14" />
                  查看
                </a>
              </template>
            </ElTableColumn>
          </ElTable>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.platform-container {
  min-height: 100vh;
  background: #f5f7fa;
}

.content-wrapper {
  padding: 1.5rem;
  max-width: 1400px;
  margin: 0 auto;
}

.section {
  background: #fff;
  border-radius: 4px;
  padding: 1.25rem;
  margin-bottom: 1rem;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
}

.section-header {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 1.25rem;
  padding-bottom: 0.75rem;
  border-bottom: 1px solid #ebeef5;
}

.section-header h2 {
  margin: 0;
  font-size: 16px;
  font-weight: 500;
  color: #303133;
}

.section-header .count {
  margin-left: auto;
  font-size: 14px;
  color: #909399;
}

.main-tabs {
  --el-tabs-header-text-color: #606266;
  --el-tabs-header-text-color-active: #409eff;
  --el-tabs-active-color: #409eff;
  --el-tabs-border-color: #dcdfe6;
}

.form-wrapper {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.form-row {
  display: flex;
  gap: 1rem;
}

.form-group {
  flex: 1;
}

.form-group.full {
  flex: 1 1 100%;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-size: 14px;
  font-weight: 400;
  color: #606266;
}

.input-group,
.textarea-group {
  display: flex;
  align-items: center;
  background: #fff;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  padding: 0;
  transition: border-color 0.2s;
}

.input-group:focus-within,
.textarea-group:focus-within {
  border-color: #409eff;
}

.input-group :deep(.el-input),
.textarea-group :deep(.el-textarea) {
  flex: 1;
  border: none;
  box-shadow: none;
  background: transparent;
}

.input-group :deep(.el-input__wrapper),
.textarea-group :deep(.el-textarea__inner) {
  box-shadow: none !important;
  border: none !important;
  background: transparent !important;
}

.input-group :deep(.el-date-editor) {
  background: transparent !important;
}

.input-group svg,
.textarea-group svg {
  padding: 0 12px;
  color: #909399;
}

.switch-group {
  display: flex;
  align-items: center;
  height: 32px;
}

.action-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 1.5rem;
  padding-top: 1rem;
  border-top: 1px solid #ebeef5;
}

.execute-btn {
  background: #409eff;
  border-color: #409eff;
  padding: 0.75rem 1.5rem;
  border-radius: 4px;
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.execute-btn:hover:not(:disabled) {
  background: #66b1ff;
  border-color: #66b1ff;
}

.table-wrapper {
  overflow-x: auto;
}

.data-table {
  --el-table-header-text-color: #606266;
  --el-table-row-hover-bg-color: #f5f7fa;
  --el-table-border-color: #ebeef5;
}

.data-table :deep(.el-table__header th) {
  font-weight: 500;
  padding: 0.75rem 0;
}

.data-table :deep(.el-table__body td) {
  padding: 0.75rem 0;
}

.avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
}

.type-tag {
  font-size: 12px;
}

.link {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  color: #409eff;
  text-decoration: none;
  font-size: 14px;
}

.link:hover {
  text-decoration: underline;
}
</style>
