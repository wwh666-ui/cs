<template>
  <div class="page-container">
    <h2>服务器列表</h2>
    <el-card>
      <el-button type="primary">添加服务器</el-button>
      <el-table :data="[]" style="margin-top:20px">
        <el-table-column prop="name" label="服务器名称" />
        <el-table-column prop="ip" label="IP地址" />
        <el-table-column prop="status" label="状态" />
        <el-table-column label="操作" width="200">
          <template #default>
            <el-button size="small">连接测试</el-button>
            <el-button size="small">编辑</el-button>
            <el-button size="small" type="danger">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
</script>
