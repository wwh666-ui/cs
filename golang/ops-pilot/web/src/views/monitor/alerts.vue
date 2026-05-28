<template>
  <div class="page-container">
    <h2>告警历史</h2>
    <el-card>
      <el-table :data="[]" style="margin-top:20px">
        <el-table-column prop="rule_name" label="规则名称" />
        <el-table-column prop="severity" label="级别" />
        <el-table-column prop="value" label="触发值" />
        <el-table-column prop="status" label="状态" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
</script>
