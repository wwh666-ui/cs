<template>
  <div class="page-container">
    <h2>Jenkins管理</h2>
    <el-card>
      <el-button type="primary">添加配置</el-button>
      <el-table :data="[]" style="margin-top:20px">
        <el-table-column prop="name" label="配置名称" />
        <el-table-column prop="url" label="Jenkins地址" />
        <el-table-column label="操作" width="200">
          <template #default>
            <el-button size="small">查看Job</el-button>
            <el-button size="small" type="danger">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
</script>
