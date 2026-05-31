import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import Home from '../views/Home.vue'
import Douyin from '../views/Douyin.vue'
import Xiaohongshu from '../views/Xiaohongshu.vue'
import Kuaishou from '../views/Kuaishou.vue'
import Settings from '../views/Settings.vue'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'Home',
    component: Home
  },
  {
    path: '/spider/douyin',
    name: 'Douyin',
    component: Douyin,
    meta:{
      keepAlive: true
    }
  },
  {
    path: '/spider/xiaohongshu',
    name: 'Xiaohongshu',
    component: Xiaohongshu,
    meta:{
      keepAlive: true
    }
  },
  {
    path: '/spider/kuaishou',
    name: 'Kuaishou',
    component: Kuaishou,
    meta:{
      keepAlive: true
    }
  },
  {
    path: '/settings',
    name: 'Settings',
    component: Settings,
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router