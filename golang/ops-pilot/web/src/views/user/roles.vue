<template>
  <div class="page-container">
    <h2>角色管理</h2>
    <el-card>
      <el-table :data="roles" style="margin-top:20px">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="角色标识" />
        <el-table-column prop="display_name" label="角色名称" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import request from '@/api/request'

const roles = ref([])
const loadRoles = async () => {
  const { data } = await request.get('/roles')
  roles.value = data
}
onMounted(loadRoles)
</script>
