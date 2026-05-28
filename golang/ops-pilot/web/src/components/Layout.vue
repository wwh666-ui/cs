<template>
  <el-container class="layout-container">
    <el-aside width="210px">
      <div class="logo">OpsPilot</div>
      <el-menu
        :default-active="$route.path"
        router
        background-color="#304156"
        text-color="#bfcbd9"
        active-text-color="#409EFF"
      >
        <el-menu-item index="/dashboard">
          <el-icon><HomeFilled /></el-icon>
          <span>控制台</span>
        </el-menu-item>
        <el-sub-menu index="/system">
          <template #title>
            <el-icon><Setting /></el-icon>
            <span>系统管理</span>
          </template>
          <el-menu-item index="/system/users">用户管理</el-menu-item>
          <el-menu-item index="/system/roles">角色管理</el-menu-item>
          <el-menu-item index="/system/menus">菜单管理</el-menu-item>
        </el-sub-menu>
        <el-sub-menu index="/server">
          <template #title>
            <el-icon><Monitor /></el-icon>
            <span>资产管理</span>
          </template>
          <el-menu-item index="/server/list">服务器列表</el-menu-item>
        </el-sub-menu>
        <el-sub-menu index="/k8s">
          <template #title>
            <el-icon><Box /></el-icon>
            <span>容器管理</span>
          </template>
          <el-menu-item index="/k8s/clusters">集群管理</el-menu-item>
        </el-sub-menu>
        <el-sub-menu index="/jenkins">
          <template #title>
            <el-icon><Cpu /></el-icon>
            <span>CI/CD</span>
          </template>
          <el-menu-item index="/jenkins/configs">Jenkins管理</el-menu-item>
        </el-sub-menu>
        <el-sub-menu index="/monitor">
          <template #title>
            <el-icon><DataLine /></el-icon>
            <span>监控告警</span>
          </template>
          <el-menu-item index="/monitor/rules">告警规则</el-menu-item>
          <el-menu-item index="/monitor/alerts">告警历史</el-menu-item>
        </el-sub-menu>
        <el-sub-menu index="/log">
          <template #title>
            <el-icon><Document /></el-icon>
            <span>日志管理</span>
          </template>
          <el-menu-item index="/log/query">日志查询</el-menu-item>
        </el-sub-menu>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header>
        <div class="header-right">
          <span>{{ authStore.userInfo?.nickname || authStore.userInfo?.username }}</span>
          <el-button type="text" @click="handleLogout">退出</el-button>
        </div>
      </el-header>
      <el-main>
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/store/auth'

const router = useRouter()
const authStore = useAuthStore()

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}
</script>

<style scoped>
.layout-container {
  height: 100vh;
}

.logo {
  height: 50px;
  line-height: 50px;
  text-align: center;
  color: #fff;
  font-size: 20px;
  font-weight: bold;
  background: #263445;
}

.el-aside {
  background: #304156;
}

.el-header {
  background: #fff;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  box-shadow: 0 1px 4px rgba(0,0,0,0.1);
}

.el-main {
  background: #f0f2f5;
}
</style>
