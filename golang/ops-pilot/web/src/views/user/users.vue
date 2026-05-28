<template>
  <div class="page-container">
    <h2>用户管理</h2>
    <el-card>
      <el-button type="primary" @click="dialogVisible = true">新增用户</el-button>
      <el-table :data="users" style="margin-top:20px">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="用户名" />
        <el-table-column prop="nickname" label="昵称" />
        <el-table-column prop="email" label="邮箱" />
        <el-table-column label="操作" width="150">
          <template #default>
            <el-button size="small">编辑</el-button>
            <el-button size="small" type="danger">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" title="新增用户">
      <el-form :model="form" label-width="80px">
        <el-form-item label="用户名"><el-input v-model="form.username" /></el-form-item>
        <el-form-item label="密码"><el-input v-model="form.password" type="password" /></el-form-item>
        <el-form-item label="昵称"><el-input v-model="form.nickname" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleCreate">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import request from '@/api/request'

const users = ref([])
const dialogVisible = ref(false)
const form = ref({ username: '', password: '', nickname: '' })

const loadUsers = async () => {
  const { data } = await request.get('/users')
  users.value = data
}

const handleCreate = async () => {
  await request.post('/users', form.value)
  dialogVisible.value = false
  loadUsers()
}

onMounted(loadUsers)
</script>
