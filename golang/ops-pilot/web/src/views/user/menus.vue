<template>
  <div class="page-container">
    <h2>菜单管理</h2>
    <el-card>
      <el-table :data="menus" row-key="id" style="margin-top:20px">
        <el-table-column prop="name" label="菜单名称" />
        <el-table-column prop="path" label="路径" />
        <el-table-column prop="icon" label="图标" width="80" />
        <el-table-column prop="type" label="类型" width="80">
          <template #default="{row}">
            <el-tag>{{ ['','目录','菜单','按钮'][row.type] }}</el-tag>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import request from '@/api/request'

const menus = ref([])
const loadMenus = async () => {
  const { data } = await request.get('/menus')
  menus.value = data
}
onMounted(loadMenus)
</script>
