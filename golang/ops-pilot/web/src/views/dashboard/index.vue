<template>
  <div class="dashboard">
    <el-row :gutter="20" class="stats-row">
      <el-col :span="6" v-for="stat in stats" :key="stat.label">
        <el-card shadow="hover">
          <div class="stat-card">
            <el-icon :size="40" :color="stat.color"><component :is="stat.icon" /></el-icon>
            <div>
              <div class="stat-value">{{ stat.value }}</div>
              <div class="stat-label">{{ stat.label }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top:20px">
      <el-col :span="12">
        <el-card header="快捷操作">
          <el-space wrap>
            <el-button type="primary" @click="$router.push('/system/users')">用户管理</el-button>
            <el-button type="success" @click="$router.push('/server/list')">服务器</el-button>
            <el-button type="warning" @click="$router.push('/k8s/clusters')">K8s集群</el-button>
            <el-button type="danger" @click="$router.push('/jenkins/configs')">Jenkins</el-button>
          </el-space>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card header="系统信息">
          <el-descriptions :column="1" border>
            <el-descriptions-item label="平台名称">OpsPilot 运维平台</el-descriptions-item>
            <el-descriptions-item label="版本">v1.0.0</el-descriptions-item>
            <el-descriptions-item label="后端端口">8080</el-descriptions-item>
            <el-descriptions-item label="前端端口">5173</el-descriptions-item>
          </el-descriptions>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const stats = ref([
  { label: '用户数', value: 1, icon: 'User', color: '#409EFF' },
  { label: '服务器', value: 0, icon: 'Server', color: '#67C23A' },
  { label: 'K8s集群', value: 0, icon: 'Connection', color: '#E6A23C' },
  { label: '告警数', value: 0, icon: 'Warning', color: '#F56C6C' }
])
</script>

<style scoped>
.stat-card {
  display: flex;
  align-items: center;
  gap: 20px;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
}

.stat-label {
  color: #909399;
  margin-top: 4px;
}
</style>
