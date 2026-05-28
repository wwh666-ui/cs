<template>
  <div class="page-container">
    <h2>K8s集群管理</h2>
    <el-card>
      <el-button type="primary">添加集群</el-button>
      <el-table :data="[]" style="margin-top:20px">
        <el-table-column prop="name" label="集群名称" />
        <el-table-column prop="version" label="版本" />
        <el-table-column prop="status" label="状态" />
        <el-table-column label="操作" width="200">
          <template #default>
            <el-button size="small">详情</el-button>
            <el-button size="small" type="danger">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
</script>
