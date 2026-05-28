<template>
  <div class="page-container">
    <h2>日志查询</h2>
    <el-card>
      <el-form :inline="true">
        <el-form-item label="时间范围">
          <el-date-picker type="daterange" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary">查询</el-button>
        </el-form-item>
      </el-form>
      <el-input type="textarea" :rows="20" readonly placeholder="日志内容将显示在这里..." />
    </el-card>
  </div>
</template>

<script setup>
</script>
