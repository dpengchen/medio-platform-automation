<script setup lang="ts">
import { Icon } from '@iconify/vue'
import { ref, computed } from 'vue'
import { useDark, useToggle } from '@vueuse/core'
import { House, Operation, Setting, VideoPlay, Sunny, MoonNight } from '@element-plus/icons-vue'
import { ElButton, ElAside, ElMain, ElContainer, ElMenu, ElMenuItem, ElIcon } from 'element-plus'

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
    <el-aside class="h-full el-bg-color">
      <el-menu class="h-full relative el-menu-vertical" :collapse="isCollapse">
        <el-menu-item index="1">
          <el-icon>
            <House />
          </el-icon>
          <template #title>
            主页
          </template>
        </el-menu-item>
        <el-sub-menu index="2">
          <template #title>
            <el-icon>
              <VideoPlay />
            </el-icon>
            <span>视频平台</span>
          </template>
          <el-menu-item index="2-1">
            <template #title>抖音</template>
            <el-icon>
              <Icon icon="line-md:tiktok" />
            </el-icon>
          </el-menu-item>
          <el-menu-item index="2-1">
            <template #title>小红书</template>
            <el-icon>
              <Icon icon="arcticons:xhs" />
            </el-icon>
          </el-menu-item>
          <el-menu-item index="2-1">
            <template #title>快手</template>
            <el-icon>
              <Icon icon="simple-icons:kuaishou" />
            </el-icon>
          </el-menu-item>
        </el-sub-menu>
        <el-menu-item index="3">
          <el-icon>
            <Setting />
          </el-icon>
          <template #title>设置</template>
        </el-menu-item>

        <div class="w-full absolute bottom-0 right-0 flex flex-col items-center justify-center">
          <el-button style="margin-left:0px ;padding: 20px 0 " @click="toggleTheme()" type="text">
            <template #icon>
              <el-icon :size="22">
                <themeIcon />
              </el-icon>
            </template>
          </el-button>

          <el-button style="margin-left: 0px;padding:20px 0; margin-bottom: 10px;" @click="changeCollapse" type="text">
            <template #icon>
              <el-icon :size="22">
                <Operation />
              </el-icon>
            </template>
          </el-button>
        </div>
      </el-menu>
    </el-aside>
    <el-main class="h-full el-bg-color">
      hello world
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
</style>
