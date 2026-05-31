<script setup lang="ts">
import {Icon} from '@iconify/vue'
import {ref, computed, KeepAlive} from 'vue'
import {useDark, useToggle} from '@vueuse/core'
import {House, Operation, Setting, VideoPlay, Sunny, MoonNight} from '@element-plus/icons-vue'
import {ElButton, ElMain, ElContainer, ElMenu, ElMenuItem, ElIcon} from 'element-plus'

const includeList = ['Home', 'Douyin', 'Kuaishou', 'Xiaohongshu', 'Settings']

//控制主题
const isDark = useDark({
  storageKey: 'vitepress-theme-appearance',
})
const toggleTheme = useToggle(isDark)
const themeIcon = computed(() => isDark.value ? MoonNight : Sunny)

//控制面板折叠
const isCollapse = ref(true)
const changeCollapse = () => {
  isCollapse.value = !isCollapse.value
}

</script>

<template>
  <el-container class="w-screen h-screen el-bg-color">
    <el-menu class="h-full relative el-menu-vertical" :collapse="isCollapse" router>
      <el-menu-item index="/">
        <el-icon>
          <House/>
        </el-icon>
        <template #title>
          主页
        </template>
      </el-menu-item>
      <el-sub-menu index="spider">
        <template #title>
          <el-icon>
            <VideoPlay/>
          </el-icon>
          <span>视频平台</span>
        </template>
        <el-menu-item index="/spider/douyin">
          <template #title>抖音</template>
          <el-icon>
            <Icon icon="line-md:tiktok"/>
          </el-icon>
        </el-menu-item>
        <el-menu-item index="/spider/xiaohongshu">
          <template #title>小红书</template>
          <el-icon>
            <Icon icon="arcticons:xhs"/>
          </el-icon>
        </el-menu-item>
        <el-menu-item index="/spider/kuaishou">
          <template #title>快手</template>
          <el-icon>
            <Icon icon="simple-icons:kuaishou"/>
          </el-icon>
        </el-menu-item>
      </el-sub-menu>
      <el-menu-item index="/settings">
        <el-icon>
          <Setting/>
        </el-icon>
        <template #title>设置</template>
      </el-menu-item>

      <div class="w-full absolute bottom-0 right-0 flex flex-col items-center justify-center">
        <el-button style="margin-left:0px ;padding: 20px 0 " @click="toggleTheme()" type="text">
          <template #icon>
            <el-icon :size="22">
              <themeIcon/>
            </el-icon>
          </template>
        </el-button>

        <el-button style="margin-left: 0px;padding:20px 0; margin-bottom: 10px;" @click="changeCollapse" type="text">
          <template #icon>
            <el-icon :size="22">
              <Operation/>
            </el-icon>
          </template>
        </el-button>
      </div>
    </el-menu>
    <el-main class="el-bg-color h-full w-full" style="padding:0px">
      <KeepAlive :include="includeList">
        <RouterView/>
      </KeepAlive>
    </el-main>
  </el-container>
</template>
<style lang="scss">
.el-bg-color {
  background-color: var(--el-menu-bg-color);
}

.el-menu-vertical:not(.el-menu--collapse) {
  width: 150px;
}

.el-button {
  min-width: 100px;
}

/* 深色风格滚动条 */
::-webkit-scrollbar {
  width: 4px;
  height: 4px;
}

::-webkit-scrollbar-track {
  background: #efefef;
}

::-webkit-scrollbar-thumb {
  background: #555;
  border-radius: 2px;
}

::-webkit-scrollbar-thumb:hover {
  background: #888;
}
</style>
