<script setup lang="ts">
import { ref } from 'vue'
import { useUserStore } from '@/stores/user'

const user = useUserStore()

const stats = ref([
  { label: '当前订单', value: 12, color: '#409eff' },
  { label: '待处理', value: 3, color: '#e6a23c' },
  { label: '今日新增', value: 5, color: '#67c23a' },
  { label: '总用户数', value: 128, color: '#909399' },
])
</script>

<template>
  <div class="dashboard">
    <h3 class="page-title">欢迎回来，{{ user.userInfo?.name }}</h3>

    <el-row :gutter="20" class="stat-cards">
      <el-col v-for="s in stats" :key="s.label" :span="6">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-value" :style="{ color: s.color }">{{ s.value }}</div>
          <div class="stat-label">{{ s.label }}</div>
        </el-card>
      </el-col>
    </el-row>

    <el-card class="section-card" shadow="hover">
      <template #header>
        <span>最近订单</span>
      </template>
      <el-empty description="暂无订单数据" />
    </el-card>
  </div>
</template>

<style scoped lang="scss">
.dashboard {
  .page-title {
    margin: 0 0 20px;
    font-size: 20px;
    color: #333;
  }

  .stat-cards {
    margin-bottom: 20px;
  }

  .stat-card {
    text-align: center;

    .stat-value {
      font-size: 32px;
      font-weight: 700;
    }

    .stat-label {
      font-size: 14px;
      color: #666;
      margin-top: 8px;
    }
  }

  .section-card {
    margin-top: 8px;
  }
}
</style>
